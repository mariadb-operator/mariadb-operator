package standalone

import (
	"context"
	"testing"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/agent/handler"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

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
	p := &StandaloneProbe{
		mariadbResolver: handler.NewMariaDBResolver(
			fake.NewClientBuilder().WithScheme(scheme).WithObjects(mdb).Build(), key,
		),
		readinessLogger: logr.Discard(),
	}

	if !p.pendingBinlogReplay(context.Background()) {
		t.Fatal("expected pending binlog replay")
	}
}

func TestPendingBinlogReplayDefaultsToFalseOnAPIError(t *testing.T) {
	scheme := runtime.NewScheme()
	if err := mariadbv1alpha1.AddToScheme(scheme); err != nil {
		t.Fatal(err)
	}
	key := types.NamespacedName{Name: "mdb", Namespace: "default"}
	p := &StandaloneProbe{
		mariadbResolver: handler.NewMariaDBResolver(
			ctrlclient.NewNamespacedClient(fake.NewClientBuilder().WithScheme(scheme).Build(), "default"), key,
		),
		readinessLogger: logr.Discard(),
	}

	if p.pendingBinlogReplay(context.Background()) {
		t.Fatal("expected no pending binlog replay before any successful read")
	}
}
