package controller

import (
	"testing"
	"time"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	mdbtime "github.com/mariadb-operator/mariadb-operator/v26/pkg/time"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// Covers https://github.com/mariadb-operator/mariadb-operator/issues/1887:
// the Complete condition must follow the latest run, not the whole set of retained Jobs.
func TestReconcileJobStatusLatestRunWinsOverRetainedFailedJob_Issue1887(t *testing.T) {
	// A running Job has no Complete/Failed condition.
	const running batchv1.JobConditionType = ""

	tests := []struct {
		name       string
		runs       []batchv1.JobConditionType // oldest first
		wantStatus metav1.ConditionStatus
		wantReason string
	}{
		{
			name: "latest run succeeded after a retained failure",
			runs: []batchv1.JobConditionType{
				batchv1.JobFailed, batchv1.JobComplete, batchv1.JobComplete, batchv1.JobComplete, batchv1.JobComplete,
			},
			wantStatus: metav1.ConditionTrue,
			wantReason: mariadbv1alpha1.ConditionReasonJobComplete,
		},
		{
			name:       "latest run is running after a retained failure",
			runs:       []batchv1.JobConditionType{batchv1.JobFailed, batchv1.JobComplete, running},
			wantStatus: metav1.ConditionFalse,
			wantReason: mariadbv1alpha1.ConditionReasonJobRunning,
		},
		{
			name:       "latest run failed after earlier successes",
			runs:       []batchv1.JobConditionType{batchv1.JobComplete, batchv1.JobComplete, batchv1.JobFailed},
			wantStatus: metav1.ConditionTrue,
			wantReason: mariadbv1alpha1.ConditionReasonJobFailed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheme := runtime.NewScheme()
			if err := mariadbv1alpha1.AddToScheme(scheme); err != nil {
				t.Fatal(err)
			}
			backup := &mariadbv1alpha1.PhysicalBackup{
				ObjectMeta: metav1.ObjectMeta{Name: "physicalbackup", Namespace: "default"},
				Spec: mariadbv1alpha1.PhysicalBackupSpec{
					Schedule: &mariadbv1alpha1.PhysicalBackupSchedule{Cron: "*/2 * * * *"},
				},
			}
			fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(backup).WithStatusSubresource(backup).Build()
			r := &PhysicalBackupReconciler{Client: fakeClient}

			start := time.Now().Add(-time.Hour)
			jobList := &batchv1.JobList{}
			for i, run := range tt.runs {
				created := start.Add(time.Duration(i) * 2 * time.Minute)
				job := batchv1.Job{
					ObjectMeta: metav1.ObjectMeta{
						Name:              backup.Name + "-" + mdbtime.Format(created),
						Namespace:         backup.Namespace,
						CreationTimestamp: metav1.NewTime(created),
					},
				}
				if run != running {
					job.Status.Conditions = []batchv1.JobCondition{{Type: run, Status: corev1.ConditionTrue}}
				}
				jobList.Items = append(jobList.Items, job)
			}
			// Jobs are listed in no particular order.
			jobList.Items[0], jobList.Items[len(jobList.Items)-1] = jobList.Items[len(jobList.Items)-1], jobList.Items[0]

			if err := r.reconcileJobStatus(testCtx, backup, jobList, logr.Discard()); err != nil {
				t.Fatalf("unexpected error reconciling status: %v", err)
			}
			// Failed Jobs are kept: they are not above the default failed history limit (5).
			if err := r.cleanupJobs(testCtx, backup, jobList, logr.Discard()); err != nil {
				t.Fatalf("unexpected error cleaning up Jobs: %v", err)
			}

			var got mariadbv1alpha1.PhysicalBackup
			if err := fakeClient.Get(testCtx, client.ObjectKeyFromObject(backup), &got); err != nil {
				t.Fatalf("unexpected error getting PhysicalBackup: %v", err)
			}
			cond := meta.FindStatusCondition(got.Status.Conditions, mariadbv1alpha1.ConditionTypeComplete)
			if cond == nil {
				t.Fatal("expected Complete condition to be set")
			}
			if cond.Status != tt.wantStatus || cond.Reason != tt.wantReason {
				t.Errorf("expected Complete=%s/%s, got Complete=%s/%s (message %q)",
					tt.wantStatus, tt.wantReason, cond.Status, cond.Reason, cond.Message)
			}
		})
	}
}
