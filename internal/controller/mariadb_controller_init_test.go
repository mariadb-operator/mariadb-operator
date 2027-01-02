package controller

import (
	"slices"
	"testing"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/builder"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/discovery"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/environment"
	stsobj "github.com/mariadb-operator/mariadb-operator/v26/pkg/statefulset"
	appsv1 "k8s.io/api/apps/v1"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestInitJobsAreNotCreatedAgainForRunningPods(t *testing.T) {
	emptyDir := &mariadbv1alpha1.StorageVolumeSource{EmptyDir: &mariadbv1alpha1.EmptyDirVolumeSource{}}
	shared := &mariadbv1alpha1.StorageVolumeSource{
		PersistentVolumeClaim: &mariadbv1alpha1.PersistentVolumeClaimVolumeSource{ClaimName: "staging"},
	}
	for _, tc := range []struct {
		name     string
		running  int32
		volume   *mariadbv1alpha1.StorageVolumeSource
		wantJobs []int
		wantDone bool
	}{
		{name: "no Pod running yet", running: 0, volume: emptyDir, wantJobs: []int{0, 1, 2}},
		{name: "one Pod running", running: 1, volume: emptyDir, wantJobs: []int{1, 2}},
		{name: "two Pod running", running: 2, volume: emptyDir, wantJobs: []int{2}},
		{name: "every Pod running", running: 3, volume: emptyDir, wantJobs: nil, wantDone: true},
		{name: "no Pod running yet, shared staging volume", running: 0, volume: shared, wantJobs: []int{0}},
		{name: "one Pod running, shared staging volume", running: 1, volume: shared, wantJobs: []int{1}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			mdb, objs := fakeRestoredMariaDB(tc.running)
			r, c := fakeInitReconciler(t, append(objs, mdb)...)
			physicalBootstrap := &mariadbv1alpha1.BootstrapFrom{
				BackupContentType: mariadbv1alpha1.BackupContentTypePhysical,
				S3:                &mariadbv1alpha1.S3{Bucket: "backups", Endpoint: "s3.example.net", Prefix: "source"},
				Volume:            tc.volume,
			}

			result, err := r.reconcileRollingInitJobs(testCtx, mdb, 0, logr.Discard(), builder.WithBootstrapFrom(physicalBootstrap))
			if err != nil {
				t.Fatalf("reconciling init jobs: %v", err)
			}
			if done := result.IsZero(); done != tc.wantDone {
				t.Errorf("init done = %v, want %v", done, tc.wantDone)
			}

			var jobs batchv1.JobList
			if err := c.List(testCtx, &jobs); err != nil {
				t.Fatal(err)
			}
			want := make(map[string]bool)
			for _, i := range tc.wantJobs {
				want[mdb.PhysicalBackupInitJobKey(i).Name] = true
			}
			got := make(map[string]bool)
			for _, job := range jobs.Items {
				got[job.Name] = true
				if !want[job.Name] {
					t.Errorf("init job %s created, but its Pod is already running or an earlier job holds the staging volume", job.Name)
				}
			}
			for name := range want {
				if !got[name] {
					t.Errorf("init job %s not created", name)
				}
			}
			for _, i := range tc.wantJobs {
				var job batchv1.Job
				if err := c.Get(testCtx, mdb.PhysicalBackupInitJobKey(i), &job); err != nil {
					t.Fatal(err)
				}
				claim := mdb.PVCKey(builder.StorageVolume, i).Name
				if !slices.ContainsFunc(job.Spec.Template.Spec.Volumes, func(v corev1.Volume) bool {
					return v.PersistentVolumeClaim != nil && v.PersistentVolumeClaim.ClaimName == claim
				}) {
					t.Errorf("init job %s does not restore into the volume of its Pod", job.Name)
				}
			}
		})
	}
}

func fakeRestoredMariaDB(running int32) (*mariadbv1alpha1.MariaDB, []client.Object) {
	mdb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{Name: "restored", Namespace: "test"},
		Spec: mariadbv1alpha1.MariaDBSpec{
			Replicas: 3,
			Image:    "mariadb:test",
			Storage:  mariadbv1alpha1.Storage{Size: ptr.To(resource.MustParse("1Gi"))},
		},
	}
	if running == 0 {
		return mdb, nil
	}
	objs := []client.Object{&appsv1.StatefulSet{
		ObjectMeta: metav1.ObjectMeta{Name: mdb.Name, Namespace: mdb.Namespace},
		Spec:       appsv1.StatefulSetSpec{Replicas: ptr.To(running)},
		Status:     appsv1.StatefulSetStatus{Replicas: running},
	}}
	for i := range int(running) {
		objs = append(objs, &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: stsobj.PodName(mdb.ObjectMeta, i), Namespace: mdb.Namespace},
			Spec:       corev1.PodSpec{NodeName: "node"},
		})
	}
	return mdb, objs
}

func fakeInitReconciler(t *testing.T, objs ...client.Object) (*MariaDBReconciler, client.Client) {
	t.Helper()
	scheme := runtime.NewScheme()
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(mariadbv1alpha1.AddToScheme(scheme))
	disc, err := discovery.NewFakeDiscovery()
	if err != nil {
		t.Fatal(err)
	}
	env := &environment.OperatorEnv{MariadbOperatorImage: "mariadb-operator:test", RelatedMariadbImage: "mariadb:test"}
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).WithStatusSubresource(&appsv1.StatefulSet{}).Build()
	return &MariaDBReconciler{Client: c, Scheme: scheme, Builder: builder.NewBuilder(scheme, env, disc)}, c
}
