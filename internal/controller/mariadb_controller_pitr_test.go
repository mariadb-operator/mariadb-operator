package controller

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/builder"
	condition "github.com/mariadb-operator/mariadb-operator/v27/pkg/condition"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

var _ = Describe("MariaDB PITR with Replication", Ordered, Label("basic"), func() {
	var (
		// Used for MariaDB, PITR, PhysicalBackup
		key = types.NamespacedName{
			Name:      "mariadb-repl",
			Namespace: testNamespace,
		}
		mdb *mariadbv1alpha1.MariaDB
	)

	Context("With S3 Storage", func() {
		var (
			bucket               = "test-pitr"
			physicalBackupPrefix = "mariadb"
			pitrPrefix           = fmt.Sprintf("mariadb-%d", rand.Int())

			pitr           = buildTestPitr(key, key, withTestPitrS3Storage(bucket, pitrPrefix))
			physicalBackup = buildPhysicalBackupWithS3Storage(key, bucket, physicalBackupPrefix)(key)
		)

		BeforeAll(func() {
			mdb = buildTestMariaDBWithRepl(key)
			applyMariadbTestConfig(mdb)
			mdb.Spec.PointInTimeRecoveryRef = &mariadbv1alpha1.LocalObjectReference{
				Name: pitr.Name,
			}

			By("Creating MariaDB with replication")
			Expect(k8sClient.Create(testCtx, mdb)).To(Succeed())

			By("Creating Physical Backup")
			Expect(k8sClient.Create(testCtx, physicalBackup)).To(Succeed())

			By("Creating PointInTimeRecovery")
			Expect(k8sClient.Create(testCtx, pitr)).To(Succeed())

			DeferCleanup(func() {
				deleteMariadb(key, false)
				deletePhysicalBackup(key, false)
				deletePitr(key)
				expectMariadbDeleted(key)
			})
		})

		It("should reconcile MariaDB", func() {
			By("Expecting MariaDB to be ready eventually")
			expectMariadbReady(testCtx, k8sClient, key)

			By("Expecting PhysicalBackup to be ready")
			expectPhysicalBackupReady(physicalBackup)
		})
	})

	Context("With ABS Storage", func() {
		var (
			bucket               = "test-pitr"
			physicalBackupPrefix = "mariadb"
			pitrPrefix           = fmt.Sprintf("mariadb-%d", rand.Int())

			pitr           = buildTestPitr(key, key, withTestPitrABSStorage(bucket, pitrPrefix))
			physicalBackup = buildPhysicalBackupWithABSStorage(key, bucket, physicalBackupPrefix)(key)
		)

		BeforeAll(func() {
			mdb = buildTestMariaDBWithRepl(key)
			applyMariadbTestConfig(mdb)
			mdb.Spec.PointInTimeRecoveryRef = &mariadbv1alpha1.LocalObjectReference{
				Name: pitr.Name,
			}

			By("Creating MariaDB with replication")
			Expect(k8sClient.Create(testCtx, mdb)).To(Succeed())

			By("Creating Physical Backup")
			Expect(k8sClient.Create(testCtx, physicalBackup)).To(Succeed())

			By("Creating PointInTimeRecovery")
			Expect(k8sClient.Create(testCtx, pitr)).To(Succeed())

			DeferCleanup(func() {
				deleteMariadb(key, false)
				deletePhysicalBackup(key, false)
				deletePitr(key)
				expectMariadbDeleted(key)
			})
		})

		It("should reconcile MariaDB", func() {
			By("Expecting MariaDB to be ready eventually")
			expectMariadbReady(testCtx, k8sClient, key)

			By("Expecting PhysicalBackup to be ready")
			expectPhysicalBackupReady(physicalBackup)
		})
	})
})

var _ = Describe("MariaDB PITR standalone", Ordered, Label("basic"), func() {
	var (
		key = types.NamespacedName{
			Name:      "mdb-pitr",
			Namespace: testNamespace,
		}
		mdb *mariadbv1alpha1.MariaDB
	)

	Context("With S3 Storage", func() {
		var (
			bucket               = "test-pitr"
			physicalBackupPrefix = "mdb-pitr"
			pitrPrefix           = fmt.Sprintf("mdb-pitr-%d", rand.Int())

			pitr           = buildTestPitr(key, key, withTestPitrS3Storage(bucket, pitrPrefix))
			physicalBackup = buildPhysicalBackupWithS3Storage(key, bucket, physicalBackupPrefix)(key)
		)

		BeforeAll(func() {
			mdb = buildTestMariaDBStandalone(key)
			applyMariadbTestConfig(mdb)
			mdb.Spec.PointInTimeRecoveryRef = &mariadbv1alpha1.LocalObjectReference{
				Name: pitr.Name,
			}

			By("Creating standalone MariaDB")
			Expect(k8sClient.Create(testCtx, mdb)).To(Succeed())

			By("Creating Physical Backup")
			Expect(k8sClient.Create(testCtx, physicalBackup)).To(Succeed())

			By("Creating PointInTimeRecovery")
			Expect(k8sClient.Create(testCtx, pitr)).To(Succeed())

			DeferCleanup(func() {
				deleteMariadb(key, false)
				deletePhysicalBackup(key, true)
				deletePitr(key)
				expectMariadbDeleted(key)
			})
		})

		It("should reconcile MariaDB", func() {
			By("Expecting MariaDB to be ready eventually")
			expectMariadbReady(testCtx, k8sClient, key)

			By("Expecting the data-plane agent to be provisioned")
			var sts appsv1.StatefulSet
			Expect(k8sClient.Get(testCtx, key, &sts)).To(Succeed())
			Expect(sts.Spec.Template.Spec.Containers).To(ContainElement(MatchFields(IgnoreExtras,
				Fields{
					"Name": Equal(builder.AgentContainerName),
				})))

			By("Expecting PhysicalBackup to be ready")
			expectPhysicalBackupReady(physicalBackup)
		})
	})

	Context("With ABS Storage", func() {
		var (
			bucket               = "test-pitr"
			physicalBackupPrefix = "mdb-pitr"
			pitrPrefix           = fmt.Sprintf("mdb-pitr-%d", rand.Int())

			pitr           = buildTestPitr(key, key, withTestPitrABSStorage(bucket, pitrPrefix))
			physicalBackup = buildPhysicalBackupWithABSStorage(key, bucket, physicalBackupPrefix)(key)
		)

		BeforeAll(func() {
			mdb = buildTestMariaDBStandalone(key)
			applyMariadbTestConfig(mdb)
			mdb.Spec.PointInTimeRecoveryRef = &mariadbv1alpha1.LocalObjectReference{
				Name: pitr.Name,
			}

			By("Creating standalone MariaDB")
			Expect(k8sClient.Create(testCtx, mdb)).To(Succeed())

			By("Creating Physical Backup")
			Expect(k8sClient.Create(testCtx, physicalBackup)).To(Succeed())

			By("Creating PointInTimeRecovery")
			Expect(k8sClient.Create(testCtx, pitr)).To(Succeed())

			DeferCleanup(func() {
				deleteMariadb(key, false)
				deletePhysicalBackup(key, true)
				deletePitr(key)
				expectMariadbDeleted(key)
			})
		})

		It("should reconcile MariaDB", func() {
			By("Expecting MariaDB to be ready eventually")
			expectMariadbReady(testCtx, k8sClient, key)

			By("Expecting PhysicalBackup to be ready")
			expectPhysicalBackupReady(physicalBackup)
		})
	})
})

var _ = Describe("reconcileAndWaitForPITRJob", func() {
	failed := batchv1.JobCondition{
		Type:    batchv1.JobFailed,
		Status:  corev1.ConditionTrue,
		Reason:  "BackoffLimitExceeded",
		Message: "Job has reached the specified backoff limit",
	}
	complete := batchv1.JobCondition{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}

	DescribeTable("should report the PITR Job state",
		func(jobConditions []batchv1.JobCondition, wantRequeue time.Duration, wantReason string, wantEvent bool) {
			mdb := &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{Name: "restored", Namespace: "test"},
			}
			condition.SetReplayingBinlogs(&mdb.Status)
			key := mdb.PITRJobKey()
			job := &batchv1.Job{
				ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
				Status:     batchv1.JobStatus{Conditions: jobConditions},
			}
			r, c, recorder := fakePITRReconciler(mdb, job)

			result, err := r.reconcileAndWaitForPITRJob(testCtx, mdb, logr.Discard())
			Expect(err).NotTo(HaveOccurred())
			Expect(result.RequeueAfter).To(Equal(wantRequeue))

			var got mariadbv1alpha1.MariaDB
			Expect(c.Get(testCtx, client.ObjectKeyFromObject(mdb), &got)).To(Succeed())
			replayed := meta.FindStatusCondition(got.Status.Conditions, mariadbv1alpha1.ConditionTypeBinlogsReplayed)
			Expect(replayed).NotTo(BeNil())
			Expect(replayed.Status).To(Equal(metav1.ConditionFalse))
			Expect(replayed.Reason).To(Equal(wantReason))

			if wantReason == mariadbv1alpha1.ConditionReasonReplayBinlogsError {
				for _, want := range []string{job.Name, failed.Message, failed.Reason} {
					Expect(replayed.Message).To(ContainSubstring(want))
				}
				condition.SetReadyWithMariaDB(&got.Status, nil, &got)
				ready := meta.FindStatusCondition(got.Status.Conditions, mariadbv1alpha1.ConditionTypeReady)
				Expect(ready).NotTo(BeNil())
				Expect(ready.Reason).To(Equal(mariadbv1alpha1.ConditionReasonReplayBinlogsError))
			}

			var gotEvents []string
			for len(recorder.Events) > 0 {
				gotEvents = append(gotEvents, <-recorder.Events)
			}
			if !wantEvent {
				Expect(gotEvents).To(BeEmpty())
				return
			}
			Expect(gotEvents).To(HaveLen(1))
			wantPrefix := corev1.EventTypeWarning + " " + mariadbv1alpha1.ReasonBinlogReplayError + " "
			Expect(gotEvents[0]).To(HavePrefix(wantPrefix))
			Expect(gotEvents[0]).To(ContainSubstring(job.Name))
		},
		Entry("running job", nil, 5*time.Second, mariadbv1alpha1.ConditionReasonReplayBinlogs, false),
		Entry("complete job", []batchv1.JobCondition{complete}, 0, mariadbv1alpha1.ConditionReasonReplayBinlogs, false),
		Entry("failed job", []batchv1.JobCondition{failed}, 30*time.Second, mariadbv1alpha1.ConditionReasonReplayBinlogsError, true),
	)
})

func fakePITRReconciler(objs ...client.Object) (*MariaDBReconciler, client.Client, *events.FakeRecorder) {
	scheme := runtime.NewScheme()
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(mariadbv1alpha1.AddToScheme(scheme))
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objs...).
		WithStatusSubresource(&mariadbv1alpha1.MariaDB{}).
		Build()
	recorder := events.NewFakeRecorder(10)
	return &MariaDBReconciler{Client: c, Scheme: scheme, Recorder: recorder}, c, recorder
}

// =========================

type testPitrOption func(*mariadbv1alpha1.PointInTimeRecovery)

func withTestPitrS3Storage(bucket, prefix string) testPitrOption {
	return func(p *mariadbv1alpha1.PointInTimeRecovery) {
		p.Spec.PointInTimeRecoveryStorage = mariadbv1alpha1.PointInTimeRecoveryStorage{
			S3: getS3Storage(bucket, prefix),
		}
	}
}

func withTestPitrABSStorage(containerName, prefix string) testPitrOption {
	return func(p *mariadbv1alpha1.PointInTimeRecovery) {
		p.Spec.PointInTimeRecoveryStorage = mariadbv1alpha1.PointInTimeRecoveryStorage{
			AzureBlob: getABSStorage(containerName, prefix),
		}
	}
}

func buildTestPitr(pitrKey, physicalBackupKey types.NamespacedName, opts ...testPitrOption) *mariadbv1alpha1.PointInTimeRecovery {
	p := &mariadbv1alpha1.PointInTimeRecovery{
		ObjectMeta: metav1.ObjectMeta{
			Name:      pitrKey.Name,
			Namespace: pitrKey.Namespace,
		},
		Spec: mariadbv1alpha1.PointInTimeRecoverySpec{
			PhysicalBackupRef: mariadbv1alpha1.LocalObjectReference{
				Name: physicalBackupKey.Name,
			},
		},
	}

	for _, opt := range opts {
		opt(p)
	}

	return p
}
