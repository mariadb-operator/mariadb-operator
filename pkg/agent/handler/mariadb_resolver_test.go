package handler

import (
	"context"
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestMariaDBResolverGet(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := mariadbv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	key := types.NamespacedName{Name: "mdb", Namespace: "default"}
	mdb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
		Spec: mariadbv1alpha1.MariaDBSpec{
			BootstrapFrom: &mariadbv1alpha1.BootstrapFrom{
				PointInTimeRecoveryRef: &mariadbv1alpha1.LocalObjectReference{Name: "pitr"},
			},
		},
	}
	resolver := NewMariaDBResolver(
		fake.NewClientBuilder().WithScheme(scheme).WithObjects(mdb).Build(), key,
	)

	got, err := resolver.Get(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.HasPendingBinlogReplay() {
		t.Fatal("expected pending binlog replay")
	}
}

func TestMariaDBResolverFallsBackToLastKnownOnError(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := mariadbv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	key := types.NamespacedName{Name: "mdb", Namespace: "default"}
	mdb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{Name: key.Name, Namespace: key.Namespace},
	}
	resolver := NewMariaDBResolver(
		fake.NewClientBuilder().WithScheme(scheme).WithObjects(mdb).Build(), key,
	)
	if _, err := resolver.Get(context.Background()); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Simulate an unreachable Kubernetes API: the last known copy must be returned.
	resolver.k8sClient = ctrlclient.NewNamespacedClient(
		fake.NewClientBuilder().WithScheme(scheme).Build(), "default",
	)
	got, err := resolver.Get(context.Background())
	if err != nil {
		t.Fatalf("expected cached MariaDB on API error, got error: %v", err)
	}
	if got.Name != key.Name {
		t.Fatalf("expected cached MariaDB %q, got %q", key.Name, got.Name)
	}
}

func TestMariaDBResolverErrorsBeforeAnySuccessfulRead(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := mariadbv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	key := types.NamespacedName{Name: "mdb", Namespace: "default"}
	resolver := NewMariaDBResolver(
		ctrlclient.NewNamespacedClient(fake.NewClientBuilder().WithScheme(scheme).Build(), "default"), key,
	)

	if _, err := resolver.Get(context.Background()); err == nil {
		t.Fatal("expected error before any successful read, got nil")
	}
}
