package replication

import (
	"context"
	"testing"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/agent/handler"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestGetMaxLagSeconds(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := mariadbv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	key := types.NamespacedName{Name: "mdb", Namespace: "default"}
	mdb := &mariadbv1alpha1.MariaDB{}
	mdb.Name, mdb.Namespace = key.Name, key.Namespace
	mdb.Spec.Replication = &mariadbv1alpha1.Replication{
		ReplicationSpec: mariadbv1alpha1.ReplicationSpec{
			Replica: mariadbv1alpha1.ReplicaReplication{MaxLagSeconds: ptr.To(10)},
		},
	}
	p := &ReplicationProbe{
		mariadbResolver: handler.NewMariaDBResolver(
			fake.NewClientBuilder().WithScheme(scheme).WithObjects(mdb).Build(), key,
		),
		readinessLogger: logr.Discard(),
	}

	if got := p.getMaxLagSeconds(context.Background()); got != 10 {
		t.Fatalf("expected 10, got %d", got)
	}
}

func TestPendingBinlogReplay(t *testing.T) {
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
	p := &ReplicationProbe{
		mariadbResolver: handler.NewMariaDBResolver(
			fake.NewClientBuilder().WithScheme(scheme).WithObjects(mdb).Build(), key,
		),
		readinessLogger: logr.Discard(),
	}

	if !p.pendingBinlogReplay(context.Background()) {
		t.Fatal("expected pending binlog replay")
	}
}
