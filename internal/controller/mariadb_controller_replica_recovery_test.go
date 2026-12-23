package controller

import (
	"context"
	"errors"
	"time"

	"github.com/go-logr/logr"
	volumesnapshotv1 "github.com/kubernetes-csi/external-snapshotter/client/v8/apis/volumesnapshot/v1"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	condition "github.com/mariadb-operator/mariadb-operator/v26/pkg/condition"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/controller/replication"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/metadata"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/refresolver"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
)

var _ = Describe("isRecoverableError", func() {
	logger := logr.Discard()

	DescribeTable("should evaluate recoverability",
		func(buildReplicaStatus func() mariadbv1alpha1.ReplicaStatus, mdb *mariadbv1alpha1.MariaDB, expected bool) {
			res := isRecoverableError(mdb, buildReplicaStatus(), recoverableIOErrorCodes, logger)
			Expect(res).To(Equal(expected))
		},
		Entry("recoverable IO code matches",
			func() mariadbv1alpha1.ReplicaStatus {
				return mariadbv1alpha1.ReplicaStatus{
					ReplicaStatusVars: mariadbv1alpha1.ReplicaStatusVars{
						LastIOErrno:  ptr.To(1236),
						LastSQLErrno: nil,
					},
					LastErrorTransitionTime: metav1.Time{},
				}
			},
			&mariadbv1alpha1.MariaDB{},
			true,
		),
		Entry("no errors -> not recoverable",
			func() mariadbv1alpha1.ReplicaStatus {
				return mariadbv1alpha1.ReplicaStatus{
					ReplicaStatusVars: mariadbv1alpha1.ReplicaStatusVars{
						LastIOErrno:  nil,
						LastSQLErrno: nil,
					},
					LastErrorTransitionTime: metav1.Time{},
				}
			},
			&mariadbv1alpha1.MariaDB{},
			false,
		),
		Entry("recent error within threshold -> not recoverable",
			func() mariadbv1alpha1.ReplicaStatus {
				return mariadbv1alpha1.ReplicaStatus{
					ReplicaStatusVars: mariadbv1alpha1.ReplicaStatusVars{
						LastIOErrno:  ptr.To(1),
						LastSQLErrno: ptr.To(0),
					},
					LastErrorTransitionTime: metav1.Now(),
				}
			},
			&mariadbv1alpha1.MariaDB{},
			false,
		),
		Entry("old error older than threshold -> recoverable",
			func() mariadbv1alpha1.ReplicaStatus {
				return mariadbv1alpha1.ReplicaStatus{
					ReplicaStatusVars: mariadbv1alpha1.ReplicaStatusVars{
						LastIOErrno:  ptr.To(1),
						LastSQLErrno: ptr.To(0),
					},
					LastErrorTransitionTime: metav1.NewTime(time.Now().Add(-10 * time.Minute)),
				}
			},
			&mariadbv1alpha1.MariaDB{},
			true,
		),
		Entry("old SQL error older than threshold -> recoverable",
			func() mariadbv1alpha1.ReplicaStatus {
				return mariadbv1alpha1.ReplicaStatus{
					ReplicaStatusVars: mariadbv1alpha1.ReplicaStatusVars{
						LastIOErrno:  ptr.To(1),
						LastSQLErrno: ptr.To(1062),
					},
					LastErrorTransitionTime: metav1.NewTime(time.Now().Add(-10 * time.Minute)),
				}
			},
			&mariadbv1alpha1.MariaDB{},
			true,
		),
		Entry("old SQL error older than custom threshold -> recoverable",
			func() mariadbv1alpha1.ReplicaStatus {
				return mariadbv1alpha1.ReplicaStatus{
					ReplicaStatusVars: mariadbv1alpha1.ReplicaStatusVars{
						LastIOErrno:  ptr.To(1),
						LastSQLErrno: ptr.To(1062),
					},
					LastErrorTransitionTime: metav1.NewTime(time.Now().Add(-1 * time.Minute)),
				}
			},
			&mariadbv1alpha1.MariaDB{
				Spec: mariadbv1alpha1.MariaDBSpec{
					Replication: &mariadbv1alpha1.Replication{
						Enabled: true,
						ReplicationSpec: mariadbv1alpha1.ReplicationSpec{
							Replica: mariadbv1alpha1.ReplicaReplication{
								ReplicaRecovery: &mariadbv1alpha1.ReplicaRecovery{
									Enabled:                true,
									ErrorDurationThreshold: &metav1.Duration{Duration: 30 * time.Second},
								},
							},
						},
					},
				},
			},
			true,
		),
	)
})

var _ = Describe("reconcileReplicaRecovery", func() {
	healthy := mariadbv1alpha1.ReplicaStatusVars{
		LastIOErrno:     ptr.To(0),
		LastSQLErrno:    ptr.To(0),
		SlaveIORunning:  ptr.To(true),
		SlaveSQLRunning: ptr.To(true),
	}
	broken := mariadbv1alpha1.ReplicaStatusVars{
		LastIOErrno:     ptr.To(1236),
		LastSQLErrno:    ptr.To(0),
		SlaveIORunning:  ptr.To(false),
		SlaveSQLRunning: ptr.To(true),
	}
	stopped := mariadbv1alpha1.ReplicaStatusVars{
		LastIOErrno:     ptr.To(0),
		LastSQLErrno:    ptr.To(0),
		SlaveIORunning:  ptr.To(false),
		SlaveSQLRunning: ptr.To(true),
	}

	DescribeTable("should remember the replicas being recovered until there is evidence of their health",
		func(remembered string, status map[string]mariadbv1alpha1.ReplicaStatus, podReady corev1.ConditionStatus, expected string) {
			mdb := buildRecoveringMariaDB(3, status)
			mdb.Annotations = map[string]string{metadata.RecoveringReplicasAnnotation: remembered}
			fakeClient := buildRecoveryFakeClient(mdb,
				buildRecoveryPhysicalBackup(mdb),
				buildRecoveryPod("mariadb-repl-1", podReady),
			)
			reconciler := &MariaDBReconciler{Client: fakeClient}

			result, err := reconciler.reconcileReplicaRecovery(testCtx, mdb)
			Expect(err).ToNot(HaveOccurred())
			Expect(result.IsZero()).To(Equal(expected == ""))

			var current mariadbv1alpha1.MariaDB
			Expect(fakeClient.Get(testCtx, client.ObjectKeyFromObject(mdb), &current)).To(Succeed())
			Expect(current.IsRecoveringReplicas()).To(Equal(expected != ""))
			Expect(current.Annotations[metadata.RecoveringReplicasAnnotation]).To(Equal(expected))
			err = fakeClient.Get(testCtx, mdb.PhysicalBackupReplicaRecoveryKey(), &mariadbv1alpha1.PhysicalBackup{})
			Expect(apierrors.IsNotFound(err)).To(Equal(expected == ""))
		},
		Entry("missing replica status", "mariadb-repl-1", nil, corev1.ConditionTrue, "mariadb-repl-1"),
		Entry("replica status without error codes", "mariadb-repl-1", map[string]mariadbv1alpha1.ReplicaStatus{
			"mariadb-repl-1": {},
		}, corev1.ConditionTrue, "mariadb-repl-1"),
		Entry("zero error codes with stopped IO thread", "mariadb-repl-1", map[string]mariadbv1alpha1.ReplicaStatus{
			"mariadb-repl-1": {ReplicaStatusVars: stopped},
		}, corev1.ConditionTrue, "mariadb-repl-1"),
		Entry("healthy status kept for a Pod that is not ready", "mariadb-repl-1", map[string]mariadbv1alpha1.ReplicaStatus{
			"mariadb-repl-1": {ReplicaStatusVars: healthy},
		}, corev1.ConditionFalse, "mariadb-repl-1"),
		Entry("replica without Pod", "mariadb-repl-2", map[string]mariadbv1alpha1.ReplicaStatus{
			"mariadb-repl-2": {ReplicaStatusVars: healthy},
		}, corev1.ConditionTrue, "mariadb-repl-2"),
		Entry("one healthy and one unknown replica", "mariadb-repl-1,mariadb-repl-2", map[string]mariadbv1alpha1.ReplicaStatus{
			"mariadb-repl-1": {ReplicaStatusVars: healthy},
		}, corev1.ConditionTrue, "mariadb-repl-2"),
		Entry("healthy replica", "mariadb-repl-1", map[string]mariadbv1alpha1.ReplicaStatus{
			"mariadb-repl-1": {ReplicaStatusVars: healthy},
		}, corev1.ConditionTrue, ""),
		Entry("healthy replica next to an unrelated unhealthy one", "mariadb-repl-1", map[string]mariadbv1alpha1.ReplicaStatus{
			"mariadb-repl-1": {ReplicaStatusVars: healthy},
			"mariadb-repl-2": {ReplicaStatusVars: stopped},
		}, corev1.ConditionTrue, ""),
		Entry("scaled away replica", "mariadb-repl-3", nil, corev1.ConditionTrue, ""),
		Entry("replica promoted to primary", "mariadb-repl-0", nil, corev1.ConditionTrue, ""),
	)

	It("should restore a replica whose errors disappear while the backup is running", func() {
		mdb := buildRecoveringMariaDB(2, map[string]mariadbv1alpha1.ReplicaStatus{
			"mariadb-repl-1": {ReplicaStatusVars: broken},
		})
		meta.RemoveStatusCondition(&mdb.Status.Conditions, mariadbv1alpha1.ConditionTypeReplicaRecovered)
		physicalBackup := buildRecoveryPhysicalBackup(mdb)
		pod := buildRecoveryPod("mariadb-repl-1", corev1.ConditionFalse)
		pod.Spec.NodeName = "node"
		pod.Status.Phase = corev1.PodPending
		pod.Status.InitContainerStatuses = []corev1.ContainerStatus{
			{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}},
		}
		initJobKey := mdb.PhysicalBackupInitJobKey(1)
		initJob := &batchv1.Job{
			ObjectMeta: metav1.ObjectMeta{Name: initJobKey.Name, Namespace: initJobKey.Namespace},
		}
		fakeClient := buildRecoveryFakeClient(mdb, physicalBackup, pod, initJob)
		reconciler := &MariaDBReconciler{Client: fakeClient}

		result, err := reconciler.reconcileReplicaRecovery(testCtx, mdb)
		Expect(err).ToNot(HaveOccurred())
		Expect(result.IsZero()).To(BeFalse())

		var restarted mariadbv1alpha1.MariaDB
		Expect(fakeClient.Get(testCtx, client.ObjectKeyFromObject(mdb), &restarted)).To(Succeed())
		restarted.Status.Replication.Replicas = nil
		Expect(fakeClient.Status().Update(testCtx, &restarted)).To(Succeed())
		meta.SetStatusCondition(&physicalBackup.Status.Conditions, metav1.Condition{
			Type:   mariadbv1alpha1.ConditionTypeComplete,
			Status: metav1.ConditionTrue,
			Reason: mariadbv1alpha1.ConditionReasonJobComplete,
		})
		Expect(fakeClient.Status().Update(testCtx, physicalBackup)).To(Succeed())

		result, err = reconciler.reconcileReplicaRecovery(testCtx, &restarted)
		Expect(err).ToNot(HaveOccurred())
		Expect(result.IsZero()).To(BeFalse())
		Expect(restarted.IsReplicaBeingRecovered("mariadb-repl-1")).To(BeTrue())
	})

	DescribeTable("should keep recovering the replica being restored",
		func(replicaToRecover string, expected []string) {
			mdb := buildRecoveringMariaDB(2, nil)
			mdb.SetReplicaToRecover(&replicaToRecover)

			Expect(getReplicasToRecover(mdb, logr.Discard())).To(Equal(expected))
		},
		Entry("replica without status", "mariadb-repl-1", []string{"mariadb-repl-1"}),
		Entry("primary", "mariadb-repl-0", nil),
		Entry("scaled away replica", "mariadb-repl-2", nil),
	)

	DescribeTable("should not restore again a replica that is configured but not yet verified",
		func(recording string, expected string) {
			mdb := buildRecoveringMariaDB(3, nil)
			mdb.Annotations = map[string]string{metadata.RecoveringReplicasAnnotation: recording}
			mdb.Spec.RootPasswordSecretKeyRef = mariadbv1alpha1.GeneratedSecretKeyRef{
				SecretKeySelector: mariadbv1alpha1.SecretKeySelector{
					LocalObjectReference: mariadbv1alpha1.LocalObjectReference{Name: "root"},
					Key:                  "password",
				},
			}
			mdb.Spec.Replication.Enabled = false
			physicalBackup := buildRecoveryPhysicalBackup(mdb)
			initJobKey := mdb.PhysicalBackupInitJobKey(1)
			initJob := &batchv1.Job{
				ObjectMeta: metav1.ObjectMeta{Name: initJobKey.Name, Namespace: initJobKey.Namespace},
				Status: batchv1.JobStatus{
					Conditions: []batchv1.JobCondition{{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}},
				},
			}
			ctx, cancel := context.WithCancel(testCtx)
			defer cancel()
			fakeClient := interceptor.NewClient(
				buildRecoveryFakeClient(
					mdb,
					physicalBackup,
					initJob,
					buildInitializingRecoveryPod("mariadb-repl-1"),
					buildInitializingRecoveryPod("mariadb-repl-2"),
				).(client.WithWatch),
				interceptor.Funcs{
					Get: func(ctx context.Context, c client.WithWatch, key client.ObjectKey, obj client.Object,
						opts ...client.GetOption) error {
						if _, ok := obj.(*corev1.Secret); ok {
							cancel()
							return errors.New("replica unreachable")
						}
						return c.Get(ctx, key, obj, opts...)
					},
				},
			)
			reconciler := &MariaDBReconciler{Client: fakeClient, RefResolver: refresolver.New(fakeClient)}

			_, err := reconciler.reconcileReplicasToRecover(ctx, []string{"mariadb-repl-1"}, mdb, physicalBackup, nil, logr.Discard())
			Expect(err).To(MatchError(ContainSubstring("error ensuring replica mariadb-repl-1 recovered")))

			var current mariadbv1alpha1.MariaDB
			Expect(fakeClient.Get(testCtx, client.ObjectKeyFromObject(mdb), &current)).To(Succeed())
			Expect(current.Annotations[metadata.RecoveringReplicasAnnotation]).To(Equal(expected))
			Expect(current.Status.Replication.ReplicaToRecover).To(BeNil())

			podKey := types.NamespacedName{Name: "mariadb-repl-1", Namespace: testNamespace}
			var pod corev1.Pod
			Expect(fakeClient.Get(testCtx, podKey, &pod)).To(Succeed())
			pod.Status.Phase = corev1.PodRunning
			pod.Status.InitContainerStatuses = nil
			Expect(fakeClient.Status().Update(testCtx, &pod)).To(Succeed())

			current.Spec.Replication.Enabled = true
			_, err = reconciler.reconcileReplicaRecovery(testCtx, &current)
			Expect(err).ToNot(HaveOccurred())
			Expect(fakeClient.Get(testCtx, podKey, &pod)).To(Succeed())
			err = fakeClient.Get(testCtx, mdb.PhysicalBackupReplicaRecoveryKey(), &mariadbv1alpha1.PhysicalBackup{})
			Expect(apierrors.IsNotFound(err)).To(Equal(expected == ""))
		},
		Entry("only replica", "mariadb-repl-1", ""),
		Entry("another replica still pending", "mariadb-repl-1,mariadb-repl-2", "mariadb-repl-2"),
	)

	It("should keep the replica recorded when configuring replication fails", func() {
		mdb := buildRecoveringMariaDB(2, nil)
		mdb.Annotations = map[string]string{metadata.RecoveringReplicasAnnotation: "mariadb-repl-1"}
		physicalBackup := buildRecoveryPhysicalBackup(mdb)
		initJobKey := mdb.PhysicalBackupInitJobKey(1)
		initJob := &batchv1.Job{
			ObjectMeta: metav1.ObjectMeta{Name: initJobKey.Name, Namespace: initJobKey.Namespace},
			Status: batchv1.JobStatus{
				Conditions: []batchv1.JobCondition{{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}},
			},
		}
		fakeClient := buildRecoveryFakeClient(mdb, physicalBackup, initJob, buildInitializingRecoveryPod("mariadb-repl-1"))
		replicationReconciler, err := replication.NewReplicationReconciler(fakeClient, nil, nil, nil,
			replication.NewTopologyManager(fakeClient))
		Expect(err).ToNot(HaveOccurred())
		reconciler := &MariaDBReconciler{Client: fakeClient, ReplicationReconciler: replicationReconciler}
		ctx, cancel := context.WithCancel(testCtx)
		cancel()

		_, err = reconciler.reconcileReplicasToRecover(ctx, []string{"mariadb-repl-1"}, mdb, physicalBackup, nil, logr.Discard())
		Expect(err).To(MatchError(ContainSubstring("error ensuring replica mariadb-repl-1 configured")))
		Expect(mdb.Annotations[metadata.RecoveringReplicasAnnotation]).To(Equal("mariadb-repl-1"))
	})

	It("should retry the backup cleanup when patching the recovering replicas fails", func() {
		mdb := buildRecoveringMariaDB(2, map[string]mariadbv1alpha1.ReplicaStatus{
			"mariadb-repl-1": {ReplicaStatusVars: healthy},
		})
		mdb.Annotations = map[string]string{metadata.RecoveringReplicasAnnotation: "mariadb-repl-1"}
		failPatch := true
		fakeClient := interceptor.NewClient(
			buildRecoveryFakeClient(
				mdb,
				buildRecoveryPhysicalBackup(mdb),
				buildRecoveryPod("mariadb-repl-1", corev1.ConditionTrue),
			).(client.WithWatch),
			interceptor.Funcs{
				Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch,
					opts ...client.PatchOption) error {
					if _, ok := obj.(*mariadbv1alpha1.MariaDB); ok && failPatch {
						failPatch = false
						return errors.New("patch failed")
					}
					return c.Patch(ctx, obj, patch, opts...)
				},
			},
		)
		reconciler := &MariaDBReconciler{Client: fakeClient}

		_, err := reconciler.reconcileReplicaRecovery(testCtx, mdb)
		Expect(err).To(HaveOccurred())

		var current mariadbv1alpha1.MariaDB
		Expect(fakeClient.Get(testCtx, client.ObjectKeyFromObject(mdb), &current)).To(Succeed())
		_, err = reconciler.reconcileReplicaRecovery(testCtx, &current)
		Expect(err).ToNot(HaveOccurred())

		err = fakeClient.Get(testCtx, mdb.PhysicalBackupReplicaRecoveryKey(), &mariadbv1alpha1.PhysicalBackup{})
		Expect(apierrors.IsNotFound(err)).To(BeTrue())
		Expect(current.IsRecoveringReplicas()).To(BeFalse())
		Expect(current.Annotations).ToNot(HaveKey(metadata.RecoveringReplicasAnnotation))
	})
})

func buildInitializingRecoveryPod(name string) *corev1.Pod {
	pod := buildRecoveryPod(name, corev1.ConditionFalse)
	pod.Spec.NodeName = "node"
	pod.Status.Phase = corev1.PodPending
	pod.Status.InitContainerStatuses = []corev1.ContainerStatus{
		{State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}}},
	}
	return pod
}

func buildRecoveryFakeClient(objects ...client.Object) client.Client {
	scheme := runtime.NewScheme()
	Expect(clientgoscheme.AddToScheme(scheme)).To(Succeed())
	Expect(mariadbv1alpha1.AddToScheme(scheme)).To(Succeed())

	return fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objects...).
		WithStatusSubresource(&mariadbv1alpha1.MariaDB{}, &mariadbv1alpha1.PhysicalBackup{}).
		Build()
}

func buildRecoveryPhysicalBackup(mdb *mariadbv1alpha1.MariaDB) *mariadbv1alpha1.PhysicalBackup {
	key := mdb.PhysicalBackupReplicaRecoveryKey()
	return &mariadbv1alpha1.PhysicalBackup{
		ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
	}
}

func buildRecoveryPod(name string, ready corev1.ConditionStatus) *corev1.Pod {
	return &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Namespace: testNamespace},
		Status: corev1.PodStatus{
			Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: ready}},
		},
	}
}

func buildRecoveringMariaDB(replicas int, status map[string]mariadbv1alpha1.ReplicaStatus) *mariadbv1alpha1.MariaDB {
	mdb := buildTestMariaDBRecovery(types.NamespacedName{Name: "mariadb-repl", Namespace: testNamespace})
	mdb.Spec.Replicas = int32(replicas)
	mdb.Spec.Replication.Replica.ReplicaBootstrapFrom = &mariadbv1alpha1.ReplicaBootstrapFrom{}
	mdb.Spec.Replication.Replica.ReplicaRecovery = &mariadbv1alpha1.ReplicaRecovery{Enabled: true}
	mdb.Spec.TLS = nil
	mdb.Status.CurrentPrimaryPodIndex = ptr.To(0)
	mdb.Status.Replication = &mariadbv1alpha1.ReplicationStatus{Replicas: status}
	condition.SetReplicationConfigured(&mdb.Status)
	condition.SetReplicaRecovering(&mdb.Status)
	return mdb
}

var _ = Describe("MariaDB Replica Recovery", Ordered, func() {
	var (
		key = types.NamespacedName{
			Name:      "mariadb-repl",
			Namespace: testNamespace,
		}
		mdb *mariadbv1alpha1.MariaDB
	)

	var primaryPodIndex int

	BeforeEach(func() {
		mdb = buildTestMariaDBRecovery(key)
		applyMariadbTestConfig(mdb)

		By("Deleting leftover replica recovery VolumeSnapshots")
		deleteVolumeSnapshots(mdb.PhysicalBackupReplicaRecoveryKey())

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

		primaryPodIndex = ptr.Deref(mdb.Status.CurrentPrimaryPodIndex, 0)
	})

	DescribeTable(
		"should recover",
		func(
			backupKey types.NamespacedName,
			builderFn physicalBackupBuilder,
			cleanupFn func(backupKey types.NamespacedName) func(),
		) {
			podIndexToDelete := 2
			backup := builderFn(backupKey)
			backup.Spec.Schedule = &mariadbv1alpha1.PhysicalBackupSchedule{
				Suspend: true,
			}
			Expect(k8sClient.Create(testCtx, backup)).To(Succeed())
			DeferCleanup(func() {
				Expect(client.IgnoreNotFound(k8sClient.Delete(testCtx, backup))).To(Succeed())
			})

			DeferCleanup(func() {
				deletePhysicalBackup(backupKey, false)
				cleanupFn(backupKey)()
			})

			By("Bootstrapping Recovery")
			Eventually(func() bool {
				if err := k8sClient.Get(testCtx, key, mdb); err != nil {
					return false
				}

				mdb.Spec.Replication.Replica = mariadbv1alpha1.ReplicaReplication{
					ReplicaBootstrapFrom: &mariadbv1alpha1.ReplicaBootstrapFrom{
						PhysicalBackupTemplateRef: mariadbv1alpha1.LocalObjectReference{
							Name: backupKey.Name,
						},
					},
					ReplicaRecovery: &mariadbv1alpha1.ReplicaRecovery{
						Enabled:                true,
						ErrorDurationThreshold: ptr.To(metav1.Duration{Duration: time.Second * 15}),
					},
				}

				return k8sClient.Update(testCtx, mdb) == nil
			}, testTimeout, testInterval).Should(BeTrue())

			By("Deleting the First Replica PVC")
			deletePVCByPodIndex(mdb, podIndexToDelete)

			By("Deleting the First Replica Pod")
			deletePodByIndex(mdb, podIndexToDelete)

			By("Flushing Binary Logs Continuously Until Replica Recovery is needed")
			Eventually(func() bool {
				query := `FLUSH LOGS;`
				executeSqlInPodByIndex(mdb, primaryPodIndex, query)
				query = `PURGE BINARY LOGS BEFORE NOW();`
				executeSqlInPodByIndex(mdb, primaryPodIndex, query)

				if err := k8sClient.Get(testCtx, key, mdb); err != nil {
					return false
				}

				// Adding mariadbv1alpha1.ConditionTypeReplicaRecovered just in case, should never be true, but we don't want to get stuck
				return meta.IsStatusConditionTrue(mdb.Status.Conditions, mariadbv1alpha1.ConditionTypeReplicaRecovered) ||
					meta.IsStatusConditionFalse(mdb.Status.Conditions, mariadbv1alpha1.ConditionTypeReplicaRecovered)
			}, testTimeout, time.Second*2).Should(BeTrue())

			By("Expecting MariaDB to have recovered eventually")
			Eventually(func() bool {
				if err := k8sClient.Get(testCtx, key, mdb); err != nil {
					return false
				}
				return mdb.IsReady() &&
					meta.IsStatusConditionTrue(mdb.Status.Conditions, mariadbv1alpha1.ConditionTypeReplicaRecovered) &&
					mdb.Status.Replicas == int32(3)
			}, testHighTimeout, testInterval).Should(BeTrue())
		},
		Entry(
			"from physical backup",
			types.NamespacedName{Name: "replication-pvc-recovery-test", Namespace: key.Namespace},
			buildPhysicalBackupWithPVCStorage(key),
			func(backupKey types.NamespacedName) func() {
				return func() {
					recoveryKey := mdb.PhysicalBackupReplicaRecoveryKey()

					By("Expecting replica recovery PhysicalBackup to be deleted eventually")
					Eventually(func() bool {
						return apierrors.IsNotFound(k8sClient.Get(testCtx, recoveryKey, &mariadbv1alpha1.PhysicalBackup{}))
					}, testTimeout, testInterval).Should(BeTrue())

					By("Expecting replica recovery PhysicalBackup storage PVC to be deleted eventually")
					Eventually(func() bool {
						return apierrors.IsNotFound(k8sClient.Get(testCtx, recoveryKey, &corev1.PersistentVolumeClaim{}))
					}, testTimeout, testInterval).Should(BeTrue())
				}
			},
		),
		Entry(
			"from volume snapshot",
			types.NamespacedName{Name: "replication-volume-snapshot-recovery-test", Namespace: key.Namespace},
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

func buildTestMariaDBRecovery(key types.NamespacedName) *mariadbv1alpha1.MariaDB {
	return &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{
			Name:      key.Name,
			Namespace: key.Namespace,
		},
		Spec: mariadbv1alpha1.MariaDBSpec{
			Username: &testUser,
			PasswordSecretKeyRef: &mariadbv1alpha1.GeneratedSecretKeyRef{
				SecretKeySelector: mariadbv1alpha1.SecretKeySelector{
					LocalObjectReference: mariadbv1alpha1.LocalObjectReference{
						Name: testPwdKey.Name,
					},
					Key: testPwdSecretKey,
				},
			},
			Database: &testDatabase,
			MyCnf: ptr.To(`[mariadb]
				bind-address=*
				default_storage_engine=InnoDB
				binlog_format=row
				innodb_autoinc_lock_mode=2
				max_allowed_packet=256M
				general_log`,
			),
			Replication: &mariadbv1alpha1.Replication{
				ReplicationSpec: mariadbv1alpha1.ReplicationSpec{
					Primary: mariadbv1alpha1.PrimaryReplication{
						PodIndex:     ptr.To(0),
						AutoFailover: ptr.To(true),
					},
					Replica: mariadbv1alpha1.ReplicaReplication{},
				},
				Enabled: true,
			},
			Replicas: 3,
			Storage: mariadbv1alpha1.Storage{
				Size:                ptr.To(resource.MustParse("300Mi")),
				StorageClassName:    "csi-hostpath-sc",
				ResizeInUseVolumes:  ptr.To(true),
				WaitForVolumeResize: ptr.To(true),
			},
			TLS: &mariadbv1alpha1.TLS{
				Enabled:  true,
				Required: ptr.To(true),
			},
			Service: &mariadbv1alpha1.ServiceTemplate{
				Type: corev1.ServiceTypeLoadBalancer,
				Metadata: &mariadbv1alpha1.Metadata{
					Annotations: map[string]string{
						"metallb.io/loadBalancerIPs": testCidrPrefix + ".0.120",
					},
				},
			},
			PrimaryService: &mariadbv1alpha1.ServiceTemplate{
				Type: corev1.ServiceTypeLoadBalancer,
				Metadata: &mariadbv1alpha1.Metadata{
					Annotations: map[string]string{
						"metallb.io/loadBalancerIPs": testCidrPrefix + ".0.130",
					},
				},
			},
			SecondaryService: &mariadbv1alpha1.ServiceTemplate{
				Type: corev1.ServiceTypeLoadBalancer,
				Metadata: &mariadbv1alpha1.Metadata{
					Annotations: map[string]string{
						"metallb.io/loadBalancerIPs": testCidrPrefix + ".0.131",
					},
				},
			},
			SecondaryConnection: &mariadbv1alpha1.ConnectionTemplate{
				SecretName: func() *string {
					s := "mdb-repl-conn-secondary"
					return &s
				}(),
				SecretTemplate: &mariadbv1alpha1.SecretTemplate{
					Key: &testConnSecretKey,
				},
			},
			UpdateStrategy: mariadbv1alpha1.UpdateStrategy{
				Type: mariadbv1alpha1.ReplicasFirstPrimaryLastUpdateType,
			},
		},
	}
}
