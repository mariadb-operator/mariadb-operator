package controller

import (
	"strings"
	"testing"
	"time"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	condition "github.com/mariadb-operator/mariadb-operator/v26/pkg/condition"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestReconcileAndWaitForPITRJob(t *testing.T) {
	failed := batchv1.JobCondition{
		Type:    batchv1.JobFailed,
		Status:  corev1.ConditionTrue,
		Reason:  "BackoffLimitExceeded",
		Message: "Job has reached the specified backoff limit",
	}
	complete := batchv1.JobCondition{Type: batchv1.JobComplete, Status: corev1.ConditionTrue}

	for _, tc := range []struct {
		name        string
		conditions  []batchv1.JobCondition
		wantRequeue time.Duration
		wantReason  string
		wantEvent   bool
	}{
		{
			name:        "running job",
			wantRequeue: 5 * time.Second,
			wantReason:  mariadbv1alpha1.ConditionReasonReplayBinlogs,
		},
		{
			name:       "complete job",
			conditions: []batchv1.JobCondition{complete},
			wantReason: mariadbv1alpha1.ConditionReasonReplayBinlogs,
		},
		{
			name:        "failed job",
			conditions:  []batchv1.JobCondition{failed},
			wantRequeue: 30 * time.Second,
			wantReason:  mariadbv1alpha1.ConditionReasonReplayBinlogsError,
			wantEvent:   true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mdb := &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{Name: "restored", Namespace: "test"},
			}
			condition.SetReplayingBinlogs(&mdb.Status)
			key := mdb.PITRJobKey()
			job := &batchv1.Job{
				ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
				Status:     batchv1.JobStatus{Conditions: tc.conditions},
			}
			r, c, recorder := fakePITRReconciler(t, mdb, job)

			result, err := r.reconcileAndWaitForPITRJob(testCtx, mdb, logr.Discard())
			if err != nil {
				t.Fatalf("reconciling PITR job: %v", err)
			}
			if result.RequeueAfter != tc.wantRequeue {
				t.Errorf("requeue after = %v, want %v", result.RequeueAfter, tc.wantRequeue)
			}

			var got mariadbv1alpha1.MariaDB
			if err := c.Get(testCtx, client.ObjectKeyFromObject(mdb), &got); err != nil {
				t.Fatal(err)
			}
			replayed := meta.FindStatusCondition(got.Status.Conditions, mariadbv1alpha1.ConditionTypeBinlogsReplayed)
			if replayed == nil || replayed.Status != metav1.ConditionFalse || replayed.Reason != tc.wantReason {
				t.Fatalf("BinlogsReplayed condition = %+v, want False with reason %s", replayed, tc.wantReason)
			}

			if tc.wantReason == mariadbv1alpha1.ConditionReasonReplayBinlogsError {
				for _, want := range []string{job.Name, failed.Message, failed.Reason} {
					if !strings.Contains(replayed.Message, want) {
						t.Errorf("BinlogsReplayed message %q does not contain %q", replayed.Message, want)
					}
				}
				condition.SetReadyWithMariaDB(&got.Status, nil, &got)
				ready := meta.FindStatusCondition(got.Status.Conditions, mariadbv1alpha1.ConditionTypeReady)
				if ready == nil || ready.Reason != mariadbv1alpha1.ConditionReasonReplayBinlogsError {
					t.Errorf("Ready condition = %+v, want reason %s", ready, mariadbv1alpha1.ConditionReasonReplayBinlogsError)
				}
			}

			var gotEvents []string
			for len(recorder.Events) > 0 {
				gotEvents = append(gotEvents, <-recorder.Events)
			}
			if !tc.wantEvent {
				if len(gotEvents) > 0 {
					t.Errorf("unexpected events: %v", gotEvents)
				}
				return
			}
			if len(gotEvents) != 1 {
				t.Fatalf("events = %v, want one %s Warning event", gotEvents, mariadbv1alpha1.ReasonBinlogReplayError)
			}
			wantPrefix := corev1.EventTypeWarning + " " + mariadbv1alpha1.ReasonBinlogReplayError + " "
			if !strings.HasPrefix(gotEvents[0], wantPrefix) || !strings.Contains(gotEvents[0], job.Name) {
				t.Errorf("event = %q, want prefix %q and Job name %s", gotEvents[0], wantPrefix, job.Name)
			}
		})
	}
}

func fakePITRReconciler(t *testing.T, objs ...client.Object) (*MariaDBReconciler, client.Client, *events.FakeRecorder) {
	t.Helper()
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
