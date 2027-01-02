package replication

import (
	"context"
	"testing"

	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/stretchr/testify/assert"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

func TestShouldWaitForPrimaryRole(t *testing.T) {
	replicationConfigured := metav1.Condition{
		Type:   mariadbv1alpha1.ConditionTypeReplicationConfigured,
		Status: metav1.ConditionTrue,
		Reason: mariadbv1alpha1.ConditionReasonReplicationConfigured,
	}
	tests := []struct {
		name            string
		configured      bool
		replication     *mariadbv1alpha1.ReplicationStatus
		primaryPodIndex int
		want            bool
	}{
		{
			name:            "never configured, no replication status",
			configured:      false,
			replication:     nil,
			primaryPodIndex: 0,
			want:            true,
		},
		{
			name:       "never configured, roles only for the replicas",
			configured: false,
			replication: &mariadbv1alpha1.ReplicationStatus{
				Roles: map[string]mariadbv1alpha1.ReplicationRole{
					"mariadb-repl-1": mariadbv1alpha1.ReplicationRoleReplica,
					"mariadb-repl-2": mariadbv1alpha1.ReplicationRoleReplica,
				},
			},
			primaryPodIndex: 0,
			want:            true,
		},
		{
			name:       "never configured, primary role unknown but assigned",
			configured: false,
			replication: &mariadbv1alpha1.ReplicationStatus{
				Roles: map[string]mariadbv1alpha1.ReplicationRole{
					"mariadb-repl-0": mariadbv1alpha1.ReplicationRoleUnknown,
				},
			},
			primaryPodIndex: 0,
			want:            false,
		},
		{
			name:       "never configured, role assigned to the primary of another index",
			configured: false,
			replication: &mariadbv1alpha1.ReplicationStatus{
				Roles: map[string]mariadbv1alpha1.ReplicationRole{
					"mariadb-repl-0": mariadbv1alpha1.ReplicationRoleReplica,
				},
			},
			primaryPodIndex: 1,
			want:            true,
		},
		{
			name:            "configured, no replication status",
			configured:      true,
			replication:     nil,
			primaryPodIndex: 0,
			want:            false,
		},
		{
			name:       "configured, roles only for the replicas",
			configured: true,
			replication: &mariadbv1alpha1.ReplicationStatus{
				Roles: map[string]mariadbv1alpha1.ReplicationRole{
					"mariadb-repl-1": mariadbv1alpha1.ReplicationRoleReplica,
				},
			},
			primaryPodIndex: 0,
			want:            false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mdb := &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "mariadb-repl",
					Namespace: "default",
				},
				Status: mariadbv1alpha1.MariaDBStatus{
					Replication: tt.replication,
				},
			}
			if tt.configured {
				meta.SetStatusCondition(&mdb.Status.Conditions, replicationConfigured)
			}
			assert.Equal(t, tt.want, shouldWaitForPrimaryRole(mdb, tt.primaryPodIndex))
		})
	}
}
func TestIsMaxScaleInTransientState(t *testing.T) {
	tests := []struct {
		name                  string
		maxScaleEnabled       bool
		replicationConfigured bool
		source                primarySource
		want                  bool
	}{
		{
			name:                  "MaxScale reports the primary",
			maxScaleEnabled:       true,
			replicationConfigured: true,
			source:                primarySourceMaxScale,
			want:                  false,
		},
		{
			name:                  "MaxScale does not report the primary",
			maxScaleEnabled:       true,
			replicationConfigured: true,
			source:                primarySourceMariaDB,
			want:                  true,
		},
		{
			name:                  "MaxScale does not report the primary before replication is configured",
			maxScaleEnabled:       true,
			replicationConfigured: false,
			source:                primarySourceMariaDB,
			want:                  false,
		},
		{
			name:                  "MaxScale disabled",
			maxScaleEnabled:       false,
			replicationConfigured: true,
			source:                primarySourceMariaDB,
			want:                  false,
		},
		{
			name:                  "empty current primary",
			maxScaleEnabled:       true,
			replicationConfigured: true,
			want:                  false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mdb := &mariadbv1alpha1.MariaDB{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "mariadb-repl",
					Namespace: "default",
				},
			}
			if tt.maxScaleEnabled {
				mdb.Spec.MaxScaleRef = &mariadbv1alpha1.ObjectReference{
					Name: "maxscale-repl",
				}
			}
			if tt.replicationConfigured {
				meta.SetStatusCondition(&mdb.Status.Conditions, metav1.Condition{
					Type:   mariadbv1alpha1.ConditionTypeReplicationConfigured,
					Status: metav1.ConditionTrue,
					Reason: mariadbv1alpha1.ConditionReasonReplicationConfigured,
				})
			}
			req := &ReconcileRequest{
				mariadb:        mdb,
				currentPrimary: CurrentPrimary{source: tt.source},
			}
			assert.Equal(t, tt.want, req.IsMaxScaleInTransientState())
		})
	}
}
func TestReconcileSkipsWhileBinlogReplayInProgress(t *testing.T) {
	r := &ReplicationReconciler{}
	mdb := &mariadbv1alpha1.MariaDB{
		Spec: mariadbv1alpha1.MariaDBSpec{
			Replication: &mariadbv1alpha1.Replication{Enabled: true},
		},
		Status: mariadbv1alpha1.MariaDBStatus{
			CurrentPrimaryPodIndex: ptr.To(0),
			Conditions: []metav1.Condition{{
				Type:   mariadbv1alpha1.ConditionTypeBinlogsReplayed,
				Status: metav1.ConditionFalse,
				Reason: mariadbv1alpha1.ConditionReasonReplayBinlogs,
			}},
		},
	}

	result, err := r.Reconcile(context.Background(), mdb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// A zero Result lets the MariaDB phase loop continue to the PITR phase, which owns
	// completing the replay; a requeue here would short-circuit the loop before PITR.
	if !result.IsZero() {
		t.Fatalf("expected zero result while binlog replay is in progress, got %+v", result)
	}
}

func TestReconcileSkipsWhileBinlogReplayInError(t *testing.T) {
	r := &ReplicationReconciler{}
	mdb := &mariadbv1alpha1.MariaDB{
		Spec: mariadbv1alpha1.MariaDBSpec{
			Replication: &mariadbv1alpha1.Replication{Enabled: true},
		},
		Status: mariadbv1alpha1.MariaDBStatus{
			CurrentPrimaryPodIndex: ptr.To(0),
			Conditions: []metav1.Condition{{
				Type:   mariadbv1alpha1.ConditionTypeBinlogsReplayed,
				Status: metav1.ConditionFalse,
				Reason: mariadbv1alpha1.ConditionReasonReplayBinlogsError,
			}},
		},
	}

	result, err := r.Reconcile(context.Background(), mdb)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// See TestReconcileSkipsWhileBinlogReplayInProgress: the PITR phase handles the error.
	if !result.IsZero() {
		t.Fatalf("expected zero result while binlog replay is in error, got %+v", result)
	}
}
