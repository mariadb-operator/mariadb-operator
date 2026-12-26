package controller

import (
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/builder"
	labels "github.com/mariadb-operator/mariadb-operator/v26/pkg/builder/labels"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/controller/service"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/discovery"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/environment"
	stsobj "github.com/mariadb-operator/mariadb-operator/v26/pkg/statefulset"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

// After a switchover, the primary Service must select the new primary even if a replica is not ready and the update is waiting for it.
func TestReconcileUpdatesPrimaryServiceWithNotReadyReplica(t *testing.T) {
	scheme := runtime.NewScheme()
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(mariadbv1alpha1.AddToScheme(scheme))

	const updateRevision = "new"
	mdb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{Name: "mariadb", Namespace: "default"},
		Spec: mariadbv1alpha1.MariaDBSpec{
			Port:           3306,
			Replicas:       3,
			Replication:    &mariadbv1alpha1.Replication{Enabled: true},
			UpdateStrategy: mariadbv1alpha1.UpdateStrategy{Type: mariadbv1alpha1.ReplicasFirstPrimaryLastUpdateType},
		},
	}
	oldPrimary, newPrimary := 1, 0
	mdb.Status.UpdateCurrentPrimary(mdb, newPrimary)

	selectorFor := func(podIndex int) map[string]string {
		return labels.NewLabelsBuilder().
			WithMariaDBSelectorLabels(mdb).
			WithStatefulSetPod(mdb.ObjectMeta, podIndex).
			Build()
	}
	primaryServiceKey := mdb.PrimaryServiceKey()
	objs := []client.Object{
		mdb,
		&appsv1.StatefulSet{
			ObjectMeta: metav1.ObjectMeta{Name: mdb.Name, Namespace: mdb.Namespace},
			Status:     appsv1.StatefulSetStatus{UpdateRevision: updateRevision, ReadyReplicas: mdb.Spec.Replicas - 1},
		},
		&corev1.Service{
			ObjectMeta: metav1.ObjectMeta{Name: primaryServiceKey.Name, Namespace: primaryServiceKey.Namespace},
			Spec:       corev1.ServiceSpec{Selector: selectorFor(oldPrimary)},
		},
	}
	for i := range int(mdb.Spec.Replicas) {
		podLabels := labels.NewLabelsBuilder().WithMariaDBSelectorLabels(mdb).Build()
		podLabels["controller-revision-hash"] = updateRevision
		if i == oldPrimary {
			podLabels["controller-revision-hash"] = "old"
		}
		objs = append(objs, &corev1.Pod{
			ObjectMeta: metav1.ObjectMeta{Name: stsobj.PodName(mdb.ObjectMeta, i), Namespace: mdb.Namespace, Labels: podLabels},
		})
	}
	fakeClient := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objs...).Build()
	r := &MariaDBReconciler{
		Client:            fakeClient,
		Builder:           builder.NewBuilder(scheme, &environment.OperatorEnv{}, &discovery.Discovery{}),
		ServiceReconciler: service.NewServiceReconciler(fakeClient),
	}

	result, err := r.reconcileUpdates(testCtx, mdb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.IsZero() {
		t.Error("expected the update to wait for the replica to be ready")
	}

	var svc corev1.Service
	if err := r.Get(testCtx, primaryServiceKey, &svc); err != nil {
		t.Fatalf("error getting primary Service: %v", err)
	}
	const podNameLabel = "statefulset.kubernetes.io/pod-name"
	if got, want := svc.Spec.Selector[podNameLabel], selectorFor(newPrimary)[podNameLabel]; got != want {
		t.Errorf("primary Service selects %q, want %q", got, want)
	}
	var pods corev1.PodList
	if err := r.List(testCtx, &pods); err != nil {
		t.Fatal(err)
	}
	if len(pods.Items) != int(mdb.Spec.Replicas) {
		t.Errorf("expected no Pod to be restarted, got %d Pods", len(pods.Items))
	}
}
