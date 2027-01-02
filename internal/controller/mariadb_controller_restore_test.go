package controller

import (
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	condition "github.com/mariadb-operator/mariadb-operator/v27/pkg/condition"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("reconcileRestore", Label("basic"), func() {
	type test struct {
		jobs         []batchv1.JobStatus
		wantRestored bool
		wantReason   string
	}

	DescribeTable("reconciles restore Job state",
		func(tc test) {
			scheme := runtime.NewScheme()
			utilruntime.Must(mariadbv1alpha1.AddToScheme(scheme))

			mdb := &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{Name: "db", Namespace: "test"},
				Spec: mariadbv1alpha1.MariaDBSpec{
					BootstrapFrom: &mariadbv1alpha1.BootstrapFrom{BackupContentType: mariadbv1alpha1.BackupContentTypeLogical},
				},
			}
			condition.SetRestoringBackup(&mdb.Status)
			key := mdb.RestoreKey()
			restore := &mariadbv1alpha1.Restore{ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace}}
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(mdb, restore).WithStatusSubresource(mdb, restore).Build()
			r := &MariaDBReconciler{Client: c}

			for _, status := range tc.jobs {
				Expect(c.Get(testCtx, key, restore)).To(Succeed())
				condition.SetCompleteWithJob(&restore.Status, &batchv1.Job{Status: status})
				Expect(c.Status().Update(testCtx, restore)).To(Succeed())
				result, err := r.reconcileRestore(testCtx, mdb)
				Expect(err).NotTo(HaveOccurred())
				Expect(result.Requeue).To(Equal(restore.IsFailed())) //nolint:staticcheck // Requeue gives exponential backoff.
			}

			Expect(c.Get(testCtx, client.ObjectKeyFromObject(mdb), mdb)).To(Succeed())
			err := c.Get(testCtx, key, restore)
			if tc.wantRestored {
				Expect(apierrors.IsNotFound(err)).To(BeTrue())
				Expect(mdb.HasRestoredBackup()).To(BeTrue())
				return
			}
			Expect(err).NotTo(HaveOccurred())
			for _, typ := range []string{mariadbv1alpha1.ConditionTypeBackupRestored, mariadbv1alpha1.ConditionTypeReady} {
				got := meta.FindStatusCondition(mdb.Status.Conditions, typ)
				Expect(got).NotTo(BeNil())
				Expect(got.Status).To(Equal(metav1.ConditionFalse))
				Expect(got.Reason).To(Equal(tc.wantReason))
			}
		},
		Entry("running", test{
			jobs:       []batchv1.JobStatus{{Active: 1}},
			wantReason: mariadbv1alpha1.ConditionReasonRestoreBackup,
		}),
		Entry("completed", test{
			jobs:         []batchv1.JobStatus{{Conditions: []batchv1.JobCondition{{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}}}},
			wantRestored: true,
		}),
		Entry("failed", test{
			jobs:       []batchv1.JobStatus{{Conditions: []batchv1.JobCondition{{Type: batchv1.JobFailed, Status: corev1.ConditionTrue}}}},
			wantReason: mariadbv1alpha1.ConditionReasonJobFailed,
		}),
		Entry("running again after failure", test{
			jobs: []batchv1.JobStatus{
				{Conditions: []batchv1.JobCondition{{Type: batchv1.JobFailed, Status: corev1.ConditionTrue}}},
				{Active: 1},
			},
			wantReason: mariadbv1alpha1.ConditionReasonRestoreBackup,
		}),
	)
})
