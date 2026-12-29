package replication

import (
	"context"
	"testing"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
)

func TestReconcileReplUserSqlSkippedWhileBinlogReplayIsPending(t *testing.T) {
	mdb := &mariadbv1alpha1.MariaDB{
		Spec: mariadbv1alpha1.MariaDBSpec{
			BootstrapFrom: &mariadbv1alpha1.BootstrapFrom{
				PointInTimeRecoveryRef: &mariadbv1alpha1.LocalObjectReference{Name: "pitr"},
			},
		},
	}
	if !mdb.HasPendingBinlogReplay() {
		t.Fatal("expected the binlog replay to be pending")
	}

	// A nil SQL client would panic if any statement was attempted.
	if err := newUserSqlReconciler(mdb, nil, logr.Discard()).reconcileReplUserSql(context.Background(), nil); err != nil {
		t.Fatalf("expected the repl user reconciliation to be skipped, got: %v", err)
	}
}
