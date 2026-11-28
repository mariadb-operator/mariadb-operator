package controller

import (
	"fmt"
	"time"

	volumesnapshotv1 "github.com/kubernetes-csi/external-snapshotter/client/v8/apis/volumesnapshot/v1"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/job"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/metadata"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/sql"
	stsobj "github.com/mariadb-operator/mariadb-operator/v26/pkg/statefulset"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	discoveryv1 "k8s.io/api/discovery/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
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

	It("should reconcile PodDisruptionBudget changes", func() {
		updatePDBSpec := func(pdbSpec *mariadbv1alpha1.PodDisruptionBudget) {
			Eventually(func(g Gomega) bool {
				g.Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
				mdb.Spec.PodDisruptionBudget = pdbSpec
				g.Expect(k8sClient.Update(testCtx, mdb)).To(Succeed())
				return true
			}, testTimeout, testInterval).Should(BeTrue())
		}
		expectPDB := func(minAvailable, maxUnavailable *intstr.IntOrString) {
			Eventually(func(g Gomega) bool {
				var pdb policyv1.PodDisruptionBudget
				g.Expect(k8sClient.Get(testCtx, key, &pdb)).To(Succeed())
				g.Expect(pdb.Spec.MinAvailable).To(Equal(minAvailable))
				g.Expect(pdb.Spec.MaxUnavailable).To(Equal(maxUnavailable))
				return true
			}, testTimeout, testInterval).Should(BeTrue())
		}
		minAvailable := intstr.FromInt32(1)
		maxUnavailable := intstr.FromInt32(1)
		defaultMinAvailable := intstr.FromString("50%")

		By("Setting minAvailable")
		updatePDBSpec(&mariadbv1alpha1.PodDisruptionBudget{MinAvailable: &minAvailable})
		expectPDB(&minAvailable, nil)

		By("Switching to maxUnavailable")
		updatePDBSpec(&mariadbv1alpha1.PodDisruptionBudget{MaxUnavailable: &maxUnavailable})
		expectPDB(nil, &maxUnavailable)

		By("Removing the PodDisruptionBudget from the spec")
		updatePDBSpec(nil)
		expectPDB(&defaultMinAvailable, nil)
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

	It("should start replica SQL thread after PhysicalBackup", func() {
		backupKey := types.NamespacedName{
			Name:      "physicalbackup-repl-sql-thread",
			Namespace: key.Namespace,
		}
		backup := buildPhysicalBackupWithS3Storage(key, "test-physicalbackup", "")(backupKey)
		testPhysicalBackup(backup)

		getJob := func(g Gomega) *batchv1.Job {
			jobList, err := job.ListJobs(testCtx, k8sClient, backup)
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(jobList.Items).To(HaveLen(1))
			return &jobList.Items[0]
		}
		By("Expecting Job to have SQL thread ensured annotation eventually")
		Eventually(func(g Gomega) {
			g.Expect(getJob(g).Annotations).To(HaveKey(metadata.PhysicalBackupSQLThreadStartedAnnotation))
		}, testTimeout, testInterval).Should(Succeed())

		Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
		replicaPodIndex := (*mdb.Status.CurrentPrimaryPodIndex + 1) % int(mdb.Spec.Replicas)
		replicaClient, err := sql.NewInternalClientWithPodIndex(testCtx, mdb, testRefResolver, replicaPodIndex)
		Expect(err).ToNot(HaveOccurred())
		defer replicaClient.Close()

		By("Stopping replica SQL thread")
		Expect(replicaClient.Exec(testCtx, "STOP SLAVE SQL_THREAD;")).To(Succeed())

		By("Removing annotation from Job to simulate a Job that left the SQL thread stopped")
		Eventually(func(g Gomega) {
			backupJob := getJob(g)
			patch := client.MergeFrom(backupJob.DeepCopy())
			delete(backupJob.Annotations, metadata.PhysicalBackupSQLThreadStartedAnnotation)
			g.Expect(k8sClient.Patch(testCtx, backupJob, patch)).To(Succeed())
		}, testTimeout, testInterval).Should(Succeed())

		By("Expecting replica SQL thread to be running eventually")
		Eventually(func(g Gomega) {
			status, err := replicaClient.ReplicaStatus(testCtx, GinkgoLogr)
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(ptr.Deref(status.SlaveSQLRunning, false)).To(BeTrue())
		}, testTimeout, testInterval).Should(Succeed())

		By("Expecting Job to have SQL thread ensured annotation eventually")
		Eventually(func(g Gomega) {
			g.Expect(getJob(g).Annotations).To(HaveKey(metadata.PhysicalBackupSQLThreadStartedAnnotation))
		}, testTimeout, testInterval).Should(Succeed())

		By("Deleting PhysicalBackup")
		deletePhysicalBackup(backupKey, false)
	})

	It("should start replica SQL thread after a killed PhysicalBackup attempt", func() {
		backupKey := types.NamespacedName{
			Name:      "physicalbackup-repl-sql-thread-killed",
			Namespace: key.Namespace,
		}
		backup := buildPhysicalBackupWithS3Storage(key, "test-physicalbackup", "")(backupKey)
		backup.Spec.Target = ptr.To(mariadbv1alpha1.PhysicalBackupTargetReplica)
		// Slow the backup down to be able to kill the attempt while the replica SQL thread is stopped.
		backup.Spec.Args = []string{"--throttle=2"}

		By("Creating PhysicalBackup")
		Expect(k8sClient.Create(testCtx, backup)).To(Succeed())
		DeferCleanup(func() {
			deletePhysicalBackup(backupKey, false)
		})

		var backupPod corev1.Pod
		By("Expecting to create a backup Pod eventually")
		Eventually(func(g Gomega) {
			jobList, err := job.ListJobs(testCtx, k8sClient, backup)
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(jobList.Items).To(HaveLen(1))

			var podList corev1.PodList
			g.Expect(k8sClient.List(testCtx, &podList, client.InNamespace(key.Namespace),
				client.MatchingLabels{"batch.kubernetes.io/job-name": jobList.Items[0].Name})).To(Succeed())
			g.Expect(podList.Items).To(HaveLen(1))
			backupPod = podList.Items[0]
		}, testTimeout, testInterval).Should(Succeed())

		Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
		var replicaClient *sql.Client
		By("Expecting mariadb-backup to stop a replica SQL thread eventually")
		Eventually(func(g Gomega) {
			for i := 0; i < int(mdb.Spec.Replicas); i++ {
				if i == *mdb.Status.CurrentPrimaryPodIndex {
					continue
				}
				sqlClient, err := sql.NewInternalClientWithPodIndex(testCtx, mdb, testRefResolver, i)
				g.Expect(err).ToNot(HaveOccurred())
				status, err := sqlClient.ReplicaStatus(testCtx, GinkgoLogr)
				if err == nil && !ptr.Deref(status.SlaveSQLRunning, true) {
					replicaClient = sqlClient
					return
				}
				sqlClient.Close()
			}
			g.Expect(replicaClient).ToNot(BeNil())
		}, testTimeout, testInterval).Should(Succeed())
		defer replicaClient.Close()

		// The Job retries the attempt in a new Pod, which finds the SQL thread already stopped and does not start it at the end.
		By("Killing the backup Pod while the replica SQL thread is stopped")
		Expect(k8sClient.Delete(testCtx, &backupPod, client.GracePeriodSeconds(0))).To(Succeed())

		By("Expecting PhysicalBackup to complete eventually")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(testCtx, backupKey, backup)).To(Succeed())
			g.Expect(backup.IsComplete()).To(BeTrue())
		}, testHighTimeout, testInterval).Should(Succeed())

		By("Expecting replica SQL thread to be running eventually")
		Eventually(func(g Gomega) {
			status, err := replicaClient.ReplicaStatus(testCtx, GinkgoLogr)
			g.Expect(err).ToNot(HaveOccurred())
			g.Expect(ptr.Deref(status.SlaveSQLRunning, false)).To(BeTrue())
		}, testTimeout, testInterval).Should(Succeed())

		By("Expecting MariaDB to be ready eventually")
		Eventually(func(g Gomega) {
			g.Expect(k8sClient.Get(testCtx, key, mdb)).To(Succeed())
			g.Expect(mdb.IsReady()).To(BeTrue())
		}, testHighTimeout, testInterval).Should(Succeed())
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
