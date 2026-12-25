package replication

import (
	"strings"
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	conditions "github.com/mariadb-operator/mariadb-operator/v26/pkg/condition"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/sql"
)

func TestPrimaryClientOpts(t *testing.T) {
	pitr := func(setCondition func(conditions.Conditioner)) *mariadbv1alpha1.MariaDB {
		mdb := &mariadbv1alpha1.MariaDB{
			Spec: mariadbv1alpha1.MariaDBSpec{
				BootstrapFrom: &mariadbv1alpha1.BootstrapFrom{
					PointInTimeRecoveryRef: &mariadbv1alpha1.LocalObjectReference{Name: "pitr"},
				},
				Replication: &mariadbv1alpha1.Replication{Enabled: true},
			},
		}
		if setCondition != nil {
			setCondition(&mdb.Status)
		}
		return mdb
	}
	tests := []struct {
		name     string
		mariadb  *mariadbv1alpha1.MariaDB
		unlogged bool
	}{
		{
			name: "no bootstrap",
			mariadb: &mariadbv1alpha1.MariaDB{
				Spec: mariadbv1alpha1.MariaDBSpec{Replication: &mariadbv1alpha1.Replication{Enabled: true}},
			},
		},
		{
			name: "physical backup bootstrap without point-in-time recovery",
			mariadb: &mariadbv1alpha1.MariaDB{
				Spec: mariadbv1alpha1.MariaDBSpec{
					BootstrapFrom: &mariadbv1alpha1.BootstrapFrom{BackupContentType: mariadbv1alpha1.BackupContentTypePhysical},
					Replication:   &mariadbv1alpha1.Replication{Enabled: true},
				},
			},
		},
		{
			name:     "replay not started",
			mariadb:  pitr(nil),
			unlogged: true,
		},
		{
			name:     "replay in progress",
			mariadb:  pitr(conditions.SetReplayingBinlogs),
			unlogged: true,
		},
		{
			name:     "replay failed",
			mariadb:  pitr(func(c conditions.Conditioner) { conditions.SetReplayBinlogsError(c, "invalid timeline") }),
			unlogged: true,
		},
		{
			name:    "replayed",
			mariadb: pitr(conditions.SetReplayedBinlogs),
		},
		{
			name:    "replay skipped",
			mariadb: pitr(conditions.SetReplayBinlogsSkipped),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opts := primaryClientOpts(tt.mariadb)
			if !tt.unlogged {
				if len(opts) != 0 {
					t.Fatalf("expected the shared primary client, got %d options", len(opts))
				}
				return
			}
			o := sql.Opts{Host: "mariadb-0.mariadb-internal", Port: 3306}
			for _, setOpt := range opts {
				setOpt(&o)
			}
			if got := o.Params["sql_log_bin"]; got != "0" {
				t.Fatalf("expected sql_log_bin=0 in the client params, got %q", got)
			}
			dsn, err := sql.BuildDSN(o)
			if err != nil {
				t.Fatalf("building DSN: %v", err)
			}
			if !strings.Contains(dsn, "sql_log_bin=0") {
				t.Fatalf("expected sql_log_bin=0 in the DSN, got %q", dsn)
			}
		})
	}
}
