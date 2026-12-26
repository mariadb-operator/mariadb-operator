package controller

import (
	"context"
	"strings"
	"testing"
	"time"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	condition "github.com/mariadb-operator/mariadb-operator/v26/pkg/condition"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/metadata"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/refresolver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

func TestPhysicalBackupWaitForMariaDB(t *testing.T) {
	type state struct {
		jobCondition batchv1.JobConditionType
		reason       string
		status       metav1.ConditionStatus
	}
	waiting := state{reason: mariadbv1alpha1.ConditionReasonJobNotComplete, status: metav1.ConditionFalse}
	complete := state{batchv1.JobComplete, mariadbv1alpha1.ConditionReasonJobComplete, metav1.ConditionTrue}
	for _, tt := range []struct {
		name      string
		hasJob    bool
		unrelated bool
		snapshot  bool
		states    []state
	}{
		{
			name: "existing Job runs then succeeds", hasJob: true,
			states: []state{{reason: mariadbv1alpha1.ConditionReasonJobRunning, status: metav1.ConditionFalse}, complete},
		},
		{
			name: "failed Job remains visible", hasJob: true,
			states: []state{{batchv1.JobFailed, mariadbv1alpha1.ConditionReasonJobFailed, metav1.ConditionTrue}},
		},
		{name: "without a Job", states: []state{waiting}},
		{
			name: "ignores an unrelated Job", hasJob: true, unrelated: true,
			states: []state{{batchv1.JobComplete, waiting.reason, waiting.status}},
		},
		{
			name: "snapshot readiness behavior", snapshot: true,
			states: []state{{reason: mariadbv1alpha1.ConditionReasonFailed, status: metav1.ConditionFalse}},
		},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx := t.Context()
			scheme := runtime.NewScheme()
			for _, add := range []func(*runtime.Scheme) error{mariadbv1alpha1.AddToScheme, batchv1.AddToScheme} {
				require.NoError(t, add(scheme))
			}
			mdb := &mariadbv1alpha1.MariaDB{ObjectMeta: metav1.ObjectMeta{Name: "source", Namespace: "test"}}
			mdb.Status.SetCondition(metav1.Condition{
				Type: mariadbv1alpha1.ConditionTypeReady, Status: metav1.ConditionFalse,
				Reason: mariadbv1alpha1.ConditionReasonStatefulSetNotReady,
			})
			backup := &mariadbv1alpha1.PhysicalBackup{
				ObjectMeta: metav1.ObjectMeta{Name: "physical-backup", Namespace: mdb.Namespace, UID: "backup"},
				Spec: mariadbv1alpha1.PhysicalBackupSpec{
					MariaDBRef: mariadbv1alpha1.MariaDBRef{
						ObjectReference: mariadbv1alpha1.ObjectReference{Name: mdb.Name},
						WaitForIt:       true,
					},
					Schedule: &mariadbv1alpha1.PhysicalBackupSchedule{},
					Storage:  mariadbv1alpha1.PhysicalBackupStorage{S3: &mariadbv1alpha1.S3{}},
				},
			}
			if tt.snapshot {
				backup.Spec.Storage = mariadbv1alpha1.PhysicalBackupStorage{VolumeSnapshot: &mariadbv1alpha1.PhysicalBackupVolumeSnapshot{}}
			}
			key := client.ObjectKeyFromObject(backup)
			var creates, jobLists int
			c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(mdb, backup).WithStatusSubresource(backup, &batchv1.Job{}).
				WithIndex(&batchv1.Job{}, metadata.MetaCtrlFieldPath, func(obj client.Object) []string {
					owner := metav1.GetControllerOf(obj)
					if owner == nil || owner.Kind != mariadbv1alpha1.PhysicalBackupKind || owner.APIVersion != mariadbv1alpha1.GroupVersion.String() {
						return nil
					}
					return []string{owner.Name}
				}).
				WithInterceptorFuncs(interceptor.Funcs{
					Create: func(ctx context.Context, c client.WithWatch, obj client.Object, opts ...client.CreateOption) error {
						creates++
						return c.Create(ctx, obj, opts...)
					},
					List: func(ctx context.Context, c client.WithWatch, list client.ObjectList, opts ...client.ListOption) error {
						if _, ok := list.(*batchv1.JobList); ok {
							jobLists++
						}
						return c.List(ctx, list, opts...)
					},
				}).Build()
			recorder := events.NewFakeRecorder(len(tt.states))
			reconciler := &PhysicalBackupReconciler{
				Client: c, Scheme: scheme, RefResolver: refresolver.New(c), ConditionComplete: condition.NewComplete(c), Recorder: recorder,
			}
			job := &batchv1.Job{ObjectMeta: metav1.ObjectMeta{Name: "backup-job", Namespace: mdb.Namespace}}
			if tt.hasJob {
				owner := backup.DeepCopy()
				if tt.unrelated {
					owner.Name = "other-backup"
				}
				require.NoError(t, controllerutil.SetControllerReference(owner, job, scheme))
				require.NoError(t, c.Create(ctx, job))
			}
			creates = 0
			for _, want := range tt.states {
				if tt.hasJob {
					job.Status = batchv1.JobStatus{Active: 1}
					if want.jobCondition != "" {
						job.Status = batchv1.JobStatus{
							Conditions: []batchv1.JobCondition{{Type: want.jobCondition, Status: corev1.ConditionTrue}},
						}
					}
					require.NoError(t, c.Status().Update(ctx, job))
				}
				result, err := reconciler.Reconcile(ctx, ctrl.Request{NamespacedName: key})
				require.NoError(t, err)
				assert.Equal(t, 5*time.Second, result.RequeueAfter)
				var current mariadbv1alpha1.PhysicalBackup
				require.NoError(t, c.Get(ctx, key, &current))
				got := meta.FindStatusCondition(current.Status.Conditions, mariadbv1alpha1.ConditionTypeComplete)
				require.NotNil(t, got)
				assert.Equal(t, want.status, got.Status)
				assert.Equal(t, want.reason, got.Reason)
				select {
				case event := <-recorder.Events:
					assert.True(t, strings.HasPrefix(event, "Warning "+mariadbv1alpha1.ReasonMariaDBNotReady+" "), "%q", event)
				default:
					t.Error("missing MariaDBNotReady warning")
				}
			}
			assert.Zero(t, creates, "created resources while waiting")
			if tt.snapshot {
				assert.Zero(t, jobLists, "listed Jobs for a snapshot backup")
			}
		})
	}
}
