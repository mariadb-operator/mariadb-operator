package controller

import (
	"fmt"
	"time"

	volumesnapshotv1 "github.com/kubernetes-csi/external-snapshotter/client/v8/apis/volumesnapshot/v1"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/metadata"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/sql"
	stsobj "github.com/mariadb-operator/mariadb-operator/v26/pkg/statefulset"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

var _ = Describe("MariaDB replication", Ordered, func() {
	var (
		key = types.NamespacedName{
			Name:      "mariadb-repl",
			Namespace: testNamespace,
		}
		mdb *mariadbv1alpha1.MariaDB
	)

	BeforeAll(func() {
		mdb = buildTestMariaDBWithRepl(key)
		applyMariadbTestConfig(mdb)

		By("Creating MariaDB with replication")
		Expect(k8sClient.Create(testCtx, mdb)).To(Succeed())
		DeferCleanup(func() {
			deleteMariadb(key, false)
		})
	})

	It("should reconcile", Label("basic"), func() {
		By("Expecting MariaDB to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, mdb); err != nil {
				return false
			}
			return mdb.IsReady()
		}, testHighTimeout, testInterval).Should(BeTrue())

		By("Expecting to create a Service")
		var svc corev1.Service
		Expect(k8sClient.Get(testCtx, key, &svc)).To(Succeed())

		By("Expecting to create a primary Service")
		Expect(k8sClient.Get(testCtx, mdb.PrimaryServiceKey(), &svc)).To(Succeed())
		Expect(svc.Spec.Selector["statefulset.kubernetes.io/pod-name"]).To(Equal(stsobj.PodName(mdb.ObjectMeta, 0)))

		By("Expecting to create a secondary Service")
		Expect(k8sClient.Get(testCtx, mdb.SecondaryServiceKey(), &svc)).To(Succeed())

		By("Expecting role label to be set to primary")
		Eventually(func() bool {
			currentPrimary := *mdb.Status.CurrentPrimary
			primaryPodKey := types.NamespacedName{
				Name:      currentPrimary,
				Namespace: mdb.Namespace,
			}
			var primaryPod corev1.Pod
			if err := k8sClient.Get(testCtx, primaryPodKey, &primaryPod); err != nil {
				return apierrors.IsNotFound(err)
			}
			return primaryPod.Labels["k8s.mariadb.com/role"] == "primary"
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting Connection to be ready eventually")
		Eventually(func() bool {
			var conn mariadbv1alpha1.Connection
			if err := k8sClient.Get(testCtx, key, &conn); err != nil {
				return false
			}
			return conn.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting primary Connection to be ready eventually")
		Eventually(func() bool {
			var conn mariadbv1alpha1.Connection
			if err := k8sClient.Get(testCtx, mdb.PrimaryConnectioneKey(), &conn); err != nil {
				return false
			}
			return conn.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting secondary Connection to be ready eventually")
		Eventually(func() bool {
			var conn mariadbv1alpha1.Connection
			if err := k8sClient.Get(testCtx, mdb.SecondaryConnectioneKey(), &conn); err != nil {
				return false
			}
			return conn.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting to create secondary Endpoints")
		var endpointSlice discoveryv1.EndpointSlice
		Expect(k8sClient.Get(testCtx, mdb.SecondaryServiceKey(), &endpointSlice)).To(Succeed())
		Expect(endpointSlice.Ports).To(HaveLen(1))
		Expect(endpointSlice.Ports[0].Port).ToNot(BeNil())
		Expect(*endpointSlice.Ports[0].Port).To(BeEquivalentTo(mdb.Spec.Port))
		Expect(endpointSlice.Endpoints).To(HaveLen(int(mdb.Spec.Replicas) - 1))
		Expect(endpointSlice.Endpoints[0].Addresses).To(HaveLen(int(1)))

		By("Expecting to create a PodDisruptionBudget")
		var pdb policyv1.PodDisruptionBudget
		Expect(k8sClient.Get(testCtx, key, &pdb)).To(Succeed())
	})

	// Consecutive switchovers promote nodes that may have retained binary logs from a previous primary.
	// This spec discovers the current primary, switches over to another node and then back to the original one.
	It("should switch over primary consecutively", func() {
		By("Expecting MariaDB to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, mdb); err != nil {
				return false
			}
			return mdb.IsReady() && mdb.Status.CurrentPrimaryPodIndex != nil
		}, testHighTimeout, testInterval).Should(BeTrue())

		originalPrimary := *mdb.Status.CurrentPrimaryPodIndex
		var newPrimary int
		for i := 0; i < int(mdb.Spec.Replicas); i++ {
			if i != originalPrimary {
				newPrimary = i
				break
			}
		}

		switchPrimaryTo(mdb, newPrimary)
		// The original primary was serving as primary until the switchover above, so it may have retained binary logs
		// from its own primary term: promoting it back exercises the Error 1948 path in 'ConfigurePrimary'.
		switchPrimaryTo(mdb, originalPrimary)
	})

	It("should fail and switch over primary", func() {
		failoverPrimary(mdb)

		By("Expecting Connection to be ready eventually")
		Eventually(func() bool {
			var conn mariadbv1alpha1.Connection
			if err := k8sClient.Get(testCtx, key, &conn); err != nil {
				return false
			}
			return conn.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting primary Connection to be ready eventually")
		Eventually(func() bool {
			var conn mariadbv1alpha1.Connection
			if err := k8sClient.Get(testCtx, mdb.PrimaryConnectioneKey(), &conn); err != nil {
				return false
			}
			return conn.IsReady()
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting MariaDB to eventually update primary")
		Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
		Expect(mdb.Status.CurrentPrimaryPodIndex).ToNot(BeNil())
		var podIndex int
		for i := 0; i < int(mdb.Spec.Replicas); i++ {
			if i != *mdb.Status.CurrentPrimaryPodIndex {
				podIndex = i
				break
			}
		}
		switchPrimaryTo(mdb, podIndex)

		By("Expecting primary Service to eventually change primary")
		Eventually(func() bool {
			var svc corev1.Service
			if err := k8sClient.Get(testCtx, mdb.PrimaryServiceKey(), &svc); err != nil {
				return false
			}
			return svc.Spec.Selector["statefulset.kubernetes.io/pod-name"] == stsobj.PodName(mdb.ObjectMeta, podIndex)
		}, testTimeout, testInterval).Should(BeTrue())
	})

	// Without log_slave_updates, the promoted primary's binary log starts at its promotion. The former primary must resume
	// from there instead of requesting its own last GTID, which the promoted primary rejects with error 1236.
	It("should rejoin the former primary as replica after a failover", func() {
		By("Expecting MariaDB to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, mdb); err != nil {
				return false
			}
			return mdb.IsReady() && mdb.Status.CurrentPrimaryPodIndex != nil
		}, testHighTimeout, testInterval).Should(BeTrue())

		By("Writing to the primary")
		withSemiSyncSqlClient(Default, mdb, *mdb.Status.CurrentPrimaryPodIndex, func(sqlClient *sql.Client) {
			Expect(sqlClient.Exec(testCtx, "CREATE DATABASE IF NOT EXISTS failover_rejoin")).To(Succeed())
			Expect(sqlClient.Exec(testCtx, "CREATE TABLE IF NOT EXISTS failover_rejoin.t (id INT AUTO_INCREMENT PRIMARY KEY)")).To(Succeed())
			for i := 0; i < 5; i++ {
				Expect(sqlClient.Exec(testCtx, "INSERT INTO failover_rejoin.t VALUES ()")).To(Succeed())
			}
		})

		formerPrimary := failoverPrimary(mdb)

		By("Expecting the failover position to be recorded")
		Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
		Expect(mdb.Status.Replication).ToNot(BeNil())
		Expect(mdb.Status.Replication.FailoverPosition).ToNot(BeNil())

		By("Expecting the former primary to replicate without errors")
		expectMariadbFn(testCtx, k8sClient, key, func(m *mariadbv1alpha1.MariaDB) bool {
			repl := ptr.Deref(m.Status.Replication, mariadbv1alpha1.ReplicationStatus{})
			replica, ok := repl.Replicas[formerPrimary]
			return ok && m.IsReady() && repl.ReplicaToRecover == nil &&
				ptr.Deref(replica.SlaveIORunning, false) && ptr.Deref(replica.LastIOErrno, 0) == 0
		})
	})

	// A former primary keeps the binary log of its own term. When a second failover promotes it again, the other replicas
	// must start at its promotion instead of replaying that binary log, where 'CREATE TABLE' would run as
	// 'CREATE OR REPLACE' and drop the rows written since.
	It("should keep replicas consistent after a failover back to a former primary", func() {
		By("Switching the primary to the first Pod")
		switchPrimaryTo(mdb, 0)

		rows := 0
		insertRows := func(podIndex int) {
			withSemiSyncSqlClient(Default, mdb, podIndex, func(sqlClient *sql.Client) {
				for i := 0; i < 5; i++ {
					Expect(sqlClient.Exec(testCtx, "INSERT INTO failover_back.t VALUES ()")).To(Succeed())
				}
			})
			rows += 5
		}

		By("Creating a table on the first Pod")
		withSemiSyncSqlClient(Default, mdb, 0, func(sqlClient *sql.Client) {
			Expect(sqlClient.Exec(testCtx, "CREATE DATABASE IF NOT EXISTS failover_back")).To(Succeed())
			Expect(sqlClient.Exec(testCtx, "CREATE TABLE failover_back.t (id INT AUTO_INCREMENT PRIMARY KEY)")).To(Succeed())
		})
		insertRows(0)

		Expect(failoverPrimary(mdb)).To(Equal(stsobj.PodName(mdb.ObjectMeta, 0)))
		Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
		Expect(ptr.Deref(mdb.Status.CurrentPrimaryPodIndex, -1)).To(Equal(1))
		insertRows(1)

		By("Expecting all Pods to hold the same rows before the second failover")
		expectSameRowsInAllPods(mdb, "failover_back.t", rows)

		// Candidates are sorted by name and the first one wins on equal positions, so the former primary is promoted.
		Expect(failoverPrimary(mdb)).To(Equal(stsobj.PodName(mdb.ObjectMeta, 1)))
		Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
		Expect(ptr.Deref(mdb.Status.CurrentPrimaryPodIndex, -1)).To(Equal(0))
		insertRows(0)

		By("Expecting all Pods to hold the same rows after the second failover")
		expectSameRowsInAllPods(mdb, "failover_back.t", rows)

		By("Expecting the third Pod to replicate without errors")
		thirdPod := stsobj.PodName(mdb.ObjectMeta, 2)
		expectMariadbFn(testCtx, k8sClient, key, func(m *mariadbv1alpha1.MariaDB) bool {
			repl := ptr.Deref(m.Status.Replication, mariadbv1alpha1.ReplicationStatus{})
			replica, ok := repl.Replicas[thirdPod]
			return ok && m.IsReady() && ptr.Deref(replica.SlaveSQLRunning, false) && ptr.Deref(replica.LastSQLErrno, 0) == 0
		})
	})

	// Consecutive failovers promote nodes that may have retained binary logs from a previous primary.
	// This spec tears down the current primary, waits for the failover, and then tears
	// down the new primary, waiting for the cluster to converge again.
	It("should fail and switch over primary consecutively", func() {
		By("Expecting MariaDB to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, mdb); err != nil {
				return false
			}
			return mdb.IsReady()
		}, testHighTimeout, testInterval).Should(BeTrue())

		failoverPrimary(mdb)
		// A previously demoted primary may be promoted again on the second failover, exercising the Error 1948
		// path in 'ConfigurePrimary' for nodes that retained binary logs from their own primary term.
		failoverPrimary(mdb)
	})

	It("should update", func() {
		By("Updating MariaDB")
		testMariadbUpdate(mdb)
	})

	It("should resize PVCs", func() {
		By("Resizing MariaDB PVCs")
		testMariadbVolumeResize(mdb, "400Mi")
	})

	It("should reconcile with MaxScale", Label("basic"), func() {
		By("Creating a dedicated 11.8.8 MariaDB for MaxScale")
		mxsMdbKey := types.NamespacedName{
			Name:      "mariadb-repl-maxscale",
			Namespace: testNamespace,
		}
		mxsMdb := buildTestMariaDBMaxscale(mxsMdbKey)
		// The shared 'mariadb-repl' instance is already running while this spec provisions a dedicated MariaDB and a
		// MaxScale, so both need the small resource profile to fit in the default GitHub runners.
		applyMariadbSmallTestConfig(mxsMdb)
		Expect(k8sClient.Create(testCtx, mxsMdb)).To(Succeed())
		DeferCleanup(func() {
			deleteMariadb(mxsMdbKey, false)
		})

		mxs := &mariadbv1alpha1.MaxScale{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "maxscale-repl",
				Namespace: testNamespace,
			},
			Spec: mariadbv1alpha1.MaxScaleSpec{
				Replicas: 2,
				KubernetesService: &mariadbv1alpha1.ServiceTemplate{
					Type: corev1.ServiceTypeLoadBalancer,
					Metadata: &mariadbv1alpha1.Metadata{
						Annotations: map[string]string{
							"metallb.io/loadBalancerIPs": testCidrPrefix + ".0.214",
						},
					},
				},
				GuiKubernetesService: &mariadbv1alpha1.ServiceTemplate{
					Type: corev1.ServiceTypeLoadBalancer,
					Metadata: &mariadbv1alpha1.Metadata{
						Annotations: map[string]string{
							"metallb.io/loadBalancerIPs": testCidrPrefix + ".0.230",
						},
					},
				},
				Connection: &mariadbv1alpha1.ConnectionTemplate{
					SecretName: ptr.To("mxs-repl-conn"),
					HealthCheck: &mariadbv1alpha1.HealthCheck{
						Interval: ptr.To(metav1.Duration{Duration: 1 * time.Second}),
					},
				},
				Auth: mariadbv1alpha1.MaxScaleAuth{
					Generate: ptr.To(true),
					AdminPasswordSecretKeyRef: mariadbv1alpha1.GeneratedSecretKeyRef{
						SecretKeySelector: mariadbv1alpha1.SecretKeySelector{
							LocalObjectReference: mariadbv1alpha1.LocalObjectReference{
								Name: testPwdKey.Name,
							},
							Key: testPwdSecretKey,
						},
						Generate: false,
					},
				},
				TLS: &mariadbv1alpha1.MaxScaleTLS{
					Enabled:               true,
					VerifyPeerCertificate: ptr.To(true),
					VerifyPeerHost:        ptr.To(false),
					ReplicationSSLEnabled: ptr.To(true),
					ServerCASecretRef: &mariadbv1alpha1.LocalObjectReference{
						Name: "mariadb-repl-maxscale-ca-bundle",
					},
					ServerCertSecretRef: &mariadbv1alpha1.LocalObjectReference{
						Name: "mariadb-repl-maxscale-client-cert",
					},
				},
				Metrics: &mariadbv1alpha1.MaxScaleMetrics{
					Enabled: true,
				},
			},
		}
		applyMaxscaleSmallTestConfig(mxs)

		By("Waiting for dedicated MariaDB to be ready")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, mxsMdbKey, mxsMdb); err != nil {
				return false
			}
			return mxsMdb.IsReady()
		}, testHighTimeout, testInterval).Should(BeTrue())

		By("Using MariaDB with MaxScale")
		testMaxscale(mxsMdb, mxs)
	})
})

var _ = Describe("MariaDB replication restore from backup", Ordered, func() {
	var (
		key = types.NamespacedName{
			Name:      "mariadb-repl",
			Namespace: testNamespace,
		}
		mdb *mariadbv1alpha1.MariaDB
	)

	BeforeEach(func() {
		mdb = buildTestMariaDBWithRepl(key)
		applyMariadbTestConfig(mdb)

		By("Creating MariaDB with replication")
		Expect(k8sClient.Create(testCtx, mdb)).To(Succeed())
		DeferCleanup(func() {
			deleteMariadb(key, false)
		})

		By("Expecting MariaDB to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, mdb); err != nil {
				return false
			}
			return mdb.IsReady()

		}, testHighTimeout, testInterval).Should(BeTrue())
	})

	DescribeTable(
		"should restore database",
		func(
			backupKey types.NamespacedName,
			builderFn physicalBackupBuilder,
			bootstrapFromBuilder func(backupKey types.NamespacedName) *mariadbv1alpha1.BootstrapFrom,
			cleanupFn func(backupKey types.NamespacedName) func(),
		) {
			backup := builderFn(backupKey)
			testPhysicalBackup(backup)
			// We delete the PhysicalBackup, because the job holds the pvc
			deletePhysicalBackup(backupKey, false)
			DeferCleanup(cleanupFn(backupKey))

			By("Deleting MariaDB")
			bootstrapFrom := mdb.DeepCopy()
			deleteMariadb(key, true)

			By("Creating MariaDB from PhysicalBackup")
			bootstrapFrom.ObjectMeta = metav1.ObjectMeta{
				Name:      key.Name,
				Namespace: key.Namespace,
			}
			bootstrapFrom.Spec.BootstrapFrom = bootstrapFromBuilder(backupKey)
			Expect(k8sClient.Create(testCtx, bootstrapFrom)).To(Succeed())

			By("Expecting MariaDB to be ready eventually")
			Eventually(func() bool {
				if err := k8sClient.Get(testCtx, key, mdb); err != nil {
					return false
				}
				return mdb.IsReady() && mdb.IsInitialized() && mdb.HasRestoredBackup()
			}, testHighTimeout, testInterval).Should(BeTrue())
		},
		Entry(
			"from physical backup",
			types.NamespacedName{Name: "replication-s3-backup-test", Namespace: key.Namespace},
			applyDecoratorChain(
				buildPhysicalBackupWithS3Storage(key, "test-replication-restore-from-backup", ""),
				decoratePhysicalBackupWithSSEC,
			),
			func(backupKey types.NamespacedName) *mariadbv1alpha1.BootstrapFrom {
				return &mariadbv1alpha1.BootstrapFrom{
					BackupContentType:  mariadbv1alpha1.BackupContentTypePhysical,
					S3:                 getS3Storage("test-replication-restore-from-backup", "", withSSEC()),
					TargetRecoveryTime: testTargetRecoveryTime,
				}
			},
			func(backupKey types.NamespacedName) func() {
				return func() {
					// No cleanup for S3
				}
			},
		),
		Entry(
			"from volume snapshot",
			types.NamespacedName{Name: "replication-volume-snapshot-backup-test", Namespace: key.Namespace},
			buildPhysicalBackupWithVolumeSnapshotStorage(key),
			func(backupKey types.NamespacedName) *mariadbv1alpha1.BootstrapFrom {
				selector := labels.SelectorFromSet(labels.Set{metadata.PhysicalBackupNameLabel: backupKey.Name})

				snapshotList := &volumesnapshotv1.VolumeSnapshotList{}
				listOpts := []client.ListOption{client.InNamespace(backupKey.Namespace), client.MatchingLabelsSelector{Selector: selector}}

				Expect(k8sClient.List(testCtx, snapshotList, listOpts...)).To(Succeed())
				Expect(snapshotList.Items).To(HaveLen(1))

				return &mariadbv1alpha1.BootstrapFrom{
					VolumeSnapshotRef: &mariadbv1alpha1.LocalObjectReference{
						Name: snapshotList.Items[0].Name,
					},
					TargetRecoveryTime: testTargetRecoveryTime,
				}
			},
			func(backupKey types.NamespacedName) func() {
				return func() {
					By("Deleting Backup Resources")
					opts := []client.DeleteAllOfOption{
						client.MatchingLabels{
							metadata.PhysicalBackupNameLabel: backupKey.Name,
						},
						client.InNamespace(backupKey.Namespace),
					}
					Expect(k8sClient.DeleteAllOf(testCtx, &volumesnapshotv1.VolumeSnapshot{}, opts...)).To(Succeed())
				}
			},
		),
	)
})

var _ = Describe("MariaDB replication scale out", Ordered, func() {
	var (
		key = types.NamespacedName{
			Name:      "mariadb-repl",
			Namespace: testNamespace,
		}
		mdb *mariadbv1alpha1.MariaDB
	)

	BeforeEach(func() {
		mdb = buildTestMariaDBWithRepl(key)
		applyMariadbTestConfig(mdb)

		By("Deleting leftover scale out VolumeSnapshots")
		deleteVolumeSnapshots(mdb.PhysicalBackupScaleOutKey())

		By("Creating MariaDB with replication")
		Expect(k8sClient.Create(testCtx, mdb)).To(Succeed())
		DeferCleanup(func() {
			deleteMariadb(key, false)
		})

		By("Expecting MariaDB to be ready eventually")
		Eventually(func() bool {
			if err := k8sClient.Get(testCtx, key, mdb); err != nil {
				return false
			}
			return mdb.IsReady()

		}, testHighTimeout, testInterval).Should(BeTrue())
	})

	DescribeTable(
		"should scale out",
		func(
			backupKey types.NamespacedName,
			builderFn physicalBackupBuilder,
			cleanupFn func(backupKey types.NamespacedName) func(),
		) {
			backup := builderFn(backupKey)
			testPhysicalBackup(backup)

			DeferCleanup(func() {
				deletePhysicalBackup(backupKey, false)
				cleanupFn(backupKey)()
			})

			By("Scale Out")
			Eventually(func() bool {
				if err := k8sClient.Get(testCtx, key, mdb); err != nil {
					return false
				}

				mdb.Spec.Replicas = mdb.Spec.Replicas + 1
				mdb.Spec.Replication.Replica.ReplicaBootstrapFrom = &mariadbv1alpha1.ReplicaBootstrapFrom{
					PhysicalBackupTemplateRef: mariadbv1alpha1.LocalObjectReference{
						Name: backupKey.Name,
					},
				}

				return k8sClient.Update(testCtx, mdb) == nil
			}, testTimeout, testInterval).Should(BeTrue())

			By("Expecting MariaDB to be ready eventually")
			Eventually(func() bool {
				if err := k8sClient.Get(testCtx, key, mdb); err != nil {
					return false
				}
				return mdb.IsReady() &&
					meta.IsStatusConditionTrue(mdb.Status.Conditions, mariadbv1alpha1.ConditionTypeScaledOut) &&
					mdb.Status.Replicas == int32(4)

			}, testHighTimeout, testInterval).Should(BeTrue())
		},
		Entry(
			"with physical backup",
			types.NamespacedName{Name: "replication-s3-scaleout-test", Namespace: key.Namespace},
			buildPhysicalBackupWithS3Storage(key, "test-replication-scale-out", ""),
			func(backupKey types.NamespacedName) func() {
				return func() {
					// No cleanup for s3
				}
			},
		),
		Entry(
			"from volume snapshot",
			types.NamespacedName{Name: "replication-volume-snapshot-scaleout-test", Namespace: key.Namespace},
			buildPhysicalBackupWithVolumeSnapshotStorage(key),
			func(backupKey types.NamespacedName) func() {
				return func() {
					By("Deleting Backup Resources")
					opts := []client.DeleteAllOfOption{
						client.MatchingLabels{
							metadata.PhysicalBackupNameLabel: backupKey.Name,
						},
						client.InNamespace(backupKey.Namespace),
					}
					Expect(k8sClient.DeleteAllOf(testCtx, &volumesnapshotv1.VolumeSnapshot{}, opts...)).To(Succeed())
				}
			},
		),
	)
})

var _ = Describe("MariaDB replication with password", Ordered, func() {
	var (
		key = types.NamespacedName{
			Name:      "mariadb-repl",
			Namespace: testNamespace,
		}
		passwordSecretKey = types.NamespacedName{
			Name:      "mariadb-repl-password",
			Namespace: testNamespace,
		}
		mdb *mariadbv1alpha1.MariaDB
	)

	BeforeAll(func() {
		passwordSecret := corev1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Name:      passwordSecretKey.Name,
				Namespace: passwordSecretKey.Namespace,
				Labels: map[string]string{
					metadata.WatchLabel: "",
				},
			},
			Data: map[string][]byte{
				"password": []byte("MariaDB11!"),
			},
		}
		Expect(k8sClient.Create(testCtx, &passwordSecret)).To(Succeed())
		DeferCleanup(func() {
			Expect(k8sClient.Delete(testCtx, &passwordSecret)).To(Succeed())
		})

		mdb = buildTestMariaDBWithRepl(key)
		applyMariadbTestConfig(mdb)

		probe := &mariadbv1alpha1.Probe{
			InitialDelaySeconds: 10,
			TimeoutSeconds:      1,
			PeriodSeconds:       1,
			FailureThreshold:    5,
		}
		mdb.Spec.LivenessProbe = probe
		mdb.Spec.ReadinessProbe = probe

		mdb.Spec.RootPasswordSecretKeyRef = mariadbv1alpha1.GeneratedSecretKeyRef{
			SecretKeySelector: mariadbv1alpha1.SecretKeySelector{
				LocalObjectReference: mariadbv1alpha1.LocalObjectReference{
					Name: passwordSecretKey.Name,
				},
				Key: "password",
			},
		}

		By("Creating MariaDB with replication")
		Expect(k8sClient.Create(testCtx, mdb)).To(Succeed())
		DeferCleanup(func() {
			deleteMariadb(key, false)
		})
	})

	It("should update root password", func() {
		var mdb mariadbv1alpha1.MariaDB
		By("Expecting MariaDB to be ready for 10 seconds to ensure it's stable")
		Eventually(func(g Gomega) bool {
			g.Expect(k8sClient.Get(testCtx, key, &mdb)).To(Succeed())
			return mdb.IsReady()
		}, testTimeout, testInterval).MustPassRepeatedly(10).Should(BeTrue())

		By("Verifying initial password")
		executeSqlInPodByIndex(&mdb, 0, "SELECT 1")

		oldPassword := "MariaDB11!"
		newPassword := "MariaDB12!"

		By("Updating password Secret")
		Eventually(func(g Gomega) bool {
			var secret corev1.Secret
			g.Expect(k8sClient.Get(testCtx, passwordSecretKey, &secret)).To(Succeed())
			secret.Data["password"] = []byte(newPassword)
			g.Expect(k8sClient.Update(testCtx, &secret)).To(Succeed())
			return true
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting MariaDB to be ready for 10 seconds")
		Eventually(func(g Gomega) bool {
			g.Expect(k8sClient.Get(testCtx, key, &mdb)).To(Succeed())
			return mdb.IsReady()
		}, testTimeout, testInterval).MustPassRepeatedly(10).Should(BeTrue())

		By("Verifying new password")
		executeSqlInPodByIndex(&mdb, 0, "SELECT 1")

		By("Updating password Secret back to old")
		Eventually(func(g Gomega) bool {
			var secret corev1.Secret
			g.Expect(k8sClient.Get(testCtx, passwordSecretKey, &secret)).To(Succeed())
			secret.Data["password"] = []byte(oldPassword)
			g.Expect(k8sClient.Update(testCtx, &secret)).To(Succeed())
			return true
		}, testTimeout, testInterval).Should(BeTrue())

		By("Expecting MariaDB to be ready for 10 seconds")
		Eventually(func(g Gomega) bool {
			g.Expect(k8sClient.Get(testCtx, key, &mdb)).To(Succeed())
			return mdb.IsReady()
		}, testTimeout, testInterval).MustPassRepeatedly(10).Should(BeTrue())

		By("Verifying old password")
		executeSqlInPodByIndex(&mdb, 0, "SELECT 1")
	})
})

// expectSameRowsInAllPods waits until every Pod holds the given number of rows in a table, with the same checksum.
func expectSameRowsInAllPods(mdb *mariadbv1alpha1.MariaDB, table string, rows int) {
	Eventually(func(g Gomega) {
		var checksums []int64
		for i := 0; i < int(mdb.Spec.Replicas); i++ {
			withSemiSyncSqlClient(g, mdb, i, func(sqlClient *sql.Client) {
				var count int
				g.Expect(sqlClient.QueryRow(testCtx, "SELECT COUNT(*) FROM "+table).Scan(&count)).To(Succeed())
				g.Expect(count).To(Equal(rows), fmt.Sprintf("Pod '%d' holds %d rows.", i, count))

				var name string
				var checksum int64
				g.Expect(sqlClient.QueryRow(testCtx, "CHECKSUM TABLE "+table).Scan(&name, &checksum)).To(Succeed())
				checksums = append(checksums, checksum)
			})
		}
		for _, checksum := range checksums {
			g.Expect(checksum).To(Equal(checksums[0]))
		}
	}, testTimeout, testInterval).Should(Succeed())
}

// switchPrimaryTo switches the primary to the given Pod index and waits for the switchover to complete.
func switchPrimaryTo(mdb *mariadbv1alpha1.MariaDB, podIndex int) {
	key := client.ObjectKeyFromObject(mdb)

	By(fmt.Sprintf("Expecting MariaDB to eventually update primary to index '%d'", podIndex))
	Eventually(func(g Gomega) bool {
		g.Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
		mdb.Spec.Replication.Primary.PodIndex = ptr.To(podIndex)
		g.Expect(k8sClient.Update(testCtx, mdb)).To(Succeed())
		return true
	}, testTimeout, testInterval).Should(BeTrue())

	By(fmt.Sprintf("Expecting MariaDB to eventually change primary to index '%d'", podIndex))
	expectMariadbFn(testCtx, k8sClient, key, func(m *mariadbv1alpha1.MariaDB) bool {
		return m.IsReady() && m.Status.CurrentPrimaryPodIndex != nil && *m.Status.CurrentPrimaryPodIndex == podIndex
	})
}

// failoverPrimary tears down the current primary Pod and waits for the cluster to fail over to a new primary.
// It returns the name of the primary Pod that was torn down.
func failoverPrimary(mdb *mariadbv1alpha1.MariaDB) string {
	key := client.ObjectKeyFromObject(mdb)

	By("Expecting MariaDB primary to be set")
	expectMariadbFn(testCtx, k8sClient, key, func(m *mariadbv1alpha1.MariaDB) bool {
		return m.Status.CurrentPrimary != nil
	})

	// A force-deleted Pod's server keeps accepting connections for a moment. If the operator can still connect to it,
	// it performs a switchover instead of a failover, so the server is shut down first.
	By("Shutting down the primary server")
	Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
	withSemiSyncSqlClient(Default, mdb, *mdb.Status.CurrentPrimaryPodIndex, func(sqlClient *sql.Client) {
		_ = sqlClient.Exec(testCtx, "SHUTDOWN")
	})

	var currentPrimary string
	By("Tearing down primary Pod")
	Eventually(func() bool {
		if err := k8sClient.Get(testCtx, key, mdb); err != nil {
			return false
		}
		currentPrimary = *mdb.Status.CurrentPrimary
		primaryPodKey := types.NamespacedName{
			Name:      *mdb.Status.CurrentPrimary,
			Namespace: mdb.Namespace,
		}
		var primaryPod corev1.Pod
		if err := k8sClient.Get(testCtx, primaryPodKey, &primaryPod); err != nil {
			return apierrors.IsNotFound(err)
		}
		return k8sClient.Delete(testCtx, &primaryPod, &client.DeleteOptions{
			GracePeriodSeconds: ptr.To(int64(0)),
			PropagationPolicy:  ptr.To(metav1.DeletePropagationForeground),
		}) == nil
	}, testTimeout, testInterval).Should(BeTrue())

	By("Expecting MariaDB to be ready eventually")
	expectMariadbReady(testCtx, k8sClient, key)

	By("Expecting MariaDB to eventually change primary")
	expectMariadbFn(testCtx, k8sClient, key, func(m *mariadbv1alpha1.MariaDB) bool {
		return m.IsReady() && m.Status.CurrentPrimary != nil && *m.Status.CurrentPrimary != currentPrimary
	})

	return currentPrimary
}
