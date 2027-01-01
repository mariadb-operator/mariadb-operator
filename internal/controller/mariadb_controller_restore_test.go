package controller

import (
	"testing"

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
)

func TestReconcileRestore(t *testing.T) {
	scheme := runtime.NewScheme()
	utilruntime.Must(mariadbv1alpha1.AddToScheme(scheme))
	running := batchv1.JobStatus{Active: 1}
	completed := batchv1.JobStatus{
		Conditions: []batchv1.JobCondition{{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}},
	}
	failed := batchv1.JobStatus{
		Conditions: []batchv1.JobCondition{{Type: batchv1.JobFailed, Status: corev1.ConditionTrue}},
	}

	for _, tc := range []struct {
		name         string
		jobs         []batchv1.JobStatus
		wantRestored bool
		wantReason   string
	}{
		{name: "running", jobs: []batchv1.JobStatus{running}, wantReason: mariadbv1alpha1.ConditionReasonRestoreBackup},
		{name: "completed", jobs: []batchv1.JobStatus{completed}, wantRestored: true},
		{name: "failed", jobs: []batchv1.JobStatus{failed}, wantReason: mariadbv1alpha1.ConditionReasonJobFailed},
		{
			name:       "running again after failure",
			jobs:       []batchv1.JobStatus{failed, running},
			wantReason: mariadbv1alpha1.ConditionReasonRestoreBackup,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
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
				if err := c.Get(testCtx, key, restore); err != nil {
					t.Fatal(err)
				}
				condition.SetCompleteWithJob(&restore.Status, &batchv1.Job{Status: status})
				if err := c.Status().Update(testCtx, restore); err != nil {
					t.Fatal(err)
				}
				result, err := r.reconcileRestore(testCtx, mdb)
				if err != nil {
					t.Fatalf("reconciling restore: %v", err)
				}
				if result.Requeue != restore.IsFailed() { //nolint:staticcheck // Requeue gives exponential backoff.
					t.Errorf("expected Requeue=%t, got %+v", restore.IsFailed(), result)
				}
			}

			if err := c.Get(testCtx, client.ObjectKeyFromObject(mdb), mdb); err != nil {
				t.Fatal(err)
			}
			err := c.Get(testCtx, key, restore)
			if tc.wantRestored {
				if !apierrors.IsNotFound(err) {
					t.Errorf("expected Restore to be deleted, got error %v", err)
				}
				if !mdb.HasRestoredBackup() {
					t.Error("expected BackupRestored=True")
				}
				return
			}
			if err != nil {
				t.Fatalf("expected Restore to be kept: %v", err)
			}
			for _, typ := range []string{mariadbv1alpha1.ConditionTypeBackupRestored, mariadbv1alpha1.ConditionTypeReady} {
				got := meta.FindStatusCondition(mdb.Status.Conditions, typ)
				if got == nil || got.Status != metav1.ConditionFalse || got.Reason != tc.wantReason {
					t.Errorf("expected %s=False with reason %s, got %+v", typ, tc.wantReason, got)
				}
			}
		})
	}
}

// A Restore whose Complete condition is False with reason JobFailed is not a
// failed restore: IsFailed must require Status=True, otherwise reconcileRestore
// would report JobFailed and requeue forever.
func TestReconcileRestore_FalseJobFailedCondition(t *testing.T) {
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
	restore := &mariadbv1alpha1.Restore{
		ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
		Status: mariadbv1alpha1.RestoreStatus{
			Conditions: []metav1.Condition{{
				Type:   mariadbv1alpha1.ConditionTypeComplete,
				Status: metav1.ConditionFalse,
				Reason: mariadbv1alpha1.ConditionReasonJobFailed,
			}},
		},
	}
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(mdb, restore).WithStatusSubresource(mdb, restore).Build()
	r := &MariaDBReconciler{Client: c}

	result, err := r.reconcileRestore(testCtx, mdb)
	if err != nil {
		t.Fatalf("reconciling restore: %v", err)
	}
	if result.Requeue { //nolint:staticcheck // Requeue gives exponential backoff.
		t.Errorf("expected no requeue for Complete=False with reason JobFailed, got %+v", result)
	}
	if err := c.Get(testCtx, client.ObjectKeyFromObject(mdb), mdb); err != nil {
		t.Fatal(err)
	}
	for _, typ := range []string{mariadbv1alpha1.ConditionTypeBackupRestored, mariadbv1alpha1.ConditionTypeReady} {
		got := meta.FindStatusCondition(mdb.Status.Conditions, typ)
		if got == nil || got.Status != metav1.ConditionFalse || got.Reason != mariadbv1alpha1.ConditionReasonRestoreBackup {
			t.Errorf("expected %s=False with reason %s, got %+v", typ, mariadbv1alpha1.ConditionReasonRestoreBackup, got)
		}
	}
	if err := c.Get(testCtx, key, restore); err != nil {
		t.Fatalf("expected Restore to be kept: %v", err)
	}
}
