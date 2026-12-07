package batch

import (
	"context"
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
)

var testKey = types.NamespacedName{Name: "foo", Namespace: "default"}

func newTestBatchReconciler(t *testing.T, objs ...client.Object) (*BatchReconciler, *int) {
	t.Helper()

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, mariadbv1alpha1.AddToScheme(scheme))

	patches := 0
	c := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(objs...).
		WithInterceptorFuncs(interceptor.Funcs{
			Patch: func(ctx context.Context, c client.WithWatch, obj client.Object, patch client.Patch, opts ...client.PatchOption) error {
				patches++
				return c.Patch(ctx, obj, patch, opts...)
			},
		}).
		Build()
	return &BatchReconciler{Client: c}, &patches
}

func testBackup() *mariadbv1alpha1.Backup {
	return &mariadbv1alpha1.Backup{
		ObjectMeta: metav1.ObjectMeta{Name: testKey.Name, Namespace: testKey.Namespace, UID: "backup-uid"},
	}
}

func testRestore() *mariadbv1alpha1.Restore {
	return &mariadbv1alpha1.Restore{
		ObjectMeta: metav1.ObjectMeta{Name: testKey.Name, Namespace: testKey.Namespace, UID: "restore-uid"},
	}
}

func jobOwnedBy(t *testing.T, scheme *runtime.Scheme, owner client.Object, backoffLimit int32) *batchv1.Job {
	t.Helper()

	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: testKey.Name, Namespace: testKey.Namespace},
		Spec:       batchv1.JobSpec{BackoffLimit: ptr.To(backoffLimit)},
	}
	require.NoError(t, controllerutil.SetControllerReference(owner, job, scheme))
	return job
}

func cronJobOwnedBy(t *testing.T, scheme *runtime.Scheme, owner client.Object, schedule string) *batchv1.CronJob {
	t.Helper()

	cronJob := &batchv1.CronJob{
		ObjectMeta: metav1.ObjectMeta{Name: testKey.Name, Namespace: testKey.Namespace},
		Spec:       batchv1.CronJobSpec{Schedule: schedule},
	}
	require.NoError(t, controllerutil.SetControllerReference(owner, cronJob, scheme))
	return cronJob
}

func TestReconcileJob(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, mariadbv1alpha1.AddToScheme(scheme))

	backupJob := jobOwnedBy(t, scheme, testBackup(), 1)

	tests := []struct {
		name        string
		existing    []client.Object
		wantErr     string
		wantPatches int
		wantBackoff int32
	}{
		{
			name:        "creates the Job when it does not exist",
			wantBackoff: 5,
		},
		{
			name:        "patches the Job owned by the same resource",
			existing:    []client.Object{jobOwnedBy(t, scheme, testRestore(), 1)},
			wantPatches: 1,
			wantBackoff: 5,
		},
		{
			name:        "does not adopt a Job controlled by another resource",
			existing:    []client.Object{backupJob.DeepCopy()},
			wantErr:     `Job "foo" already exists and is controlled by Backup "foo", not by Restore "foo"`,
			wantBackoff: 1,
		},
		{
			name: "does not adopt a Job without a controller",
			existing: []client.Object{&batchv1.Job{
				ObjectMeta: metav1.ObjectMeta{Name: testKey.Name, Namespace: testKey.Namespace},
				Spec:       batchv1.JobSpec{BackoffLimit: ptr.To[int32](1)},
			}},
			wantErr:     `Job "foo" already exists and is controlled by no controller, not by Restore "foo"`,
			wantBackoff: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, patches := newTestBatchReconciler(t, tt.existing...)

			err := r.reconcileJob(context.Background(), testKey, jobOwnedBy(t, scheme, testRestore(), 5))
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.wantPatches, *patches)
			var job batchv1.Job
			require.NoError(t, r.Get(context.Background(), testKey, &job))
			assert.Equal(t, tt.wantBackoff, *job.Spec.BackoffLimit)
		})
	}
}

func TestReconcileCronJob(t *testing.T) {
	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, mariadbv1alpha1.AddToScheme(scheme))

	tests := []struct {
		name         string
		existing     []client.Object
		wantErr      string
		wantPatches  int
		wantSchedule string
	}{
		{
			name:         "creates the CronJob when it does not exist",
			wantSchedule: "*/5 * * * *",
		},
		{
			name:         "patches the CronJob owned by the same resource",
			existing:     []client.Object{cronJobOwnedBy(t, scheme, testBackup(), "0 0 * * *")},
			wantPatches:  1,
			wantSchedule: "*/5 * * * *",
		},
		{
			name:         "does not adopt a CronJob controlled by another resource",
			existing:     []client.Object{cronJobOwnedBy(t, scheme, testRestore(), "0 0 * * *")},
			wantErr:      `CronJob "foo" already exists and is controlled by Restore "foo", not by Backup "foo"`,
			wantSchedule: "0 0 * * *",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, patches := newTestBatchReconciler(t, tt.existing...)

			err := r.reconcileCronJob(context.Background(), testKey, cronJobOwnedBy(t, scheme, testBackup(), "*/5 * * * *"))
			if tt.wantErr != "" {
				require.EqualError(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}

			assert.Equal(t, tt.wantPatches, *patches)
			var cronJob batchv1.CronJob
			require.NoError(t, r.Get(context.Background(), testKey, &cronJob))
			assert.Equal(t, tt.wantSchedule, cronJob.Spec.Schedule)
		})
	}
}
