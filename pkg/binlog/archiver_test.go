package binlog

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v27/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/environment"
	"github.com/mariadb-operator/mariadb-operator/v27/pkg/refresolver"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

func TestShouldArchiveBinlogsPodSelection(t *testing.T) {
	tests := []struct {
		name        string
		podName     string
		mariadb     *mariadbv1alpha1.MariaDB
		wantArchive bool
	}{
		{
			name:    "standalone archives in its single Pod",
			podName: "mariadb-0",
			mariadb: &mariadbv1alpha1.MariaDB{
				Spec: mariadbv1alpha1.MariaDBSpec{
					Replicas: 1,
				},
			},
			wantArchive: true,
		},
		{
			name:    "replication archives in the current primary",
			podName: "mariadb-repl-1",
			mariadb: &mariadbv1alpha1.MariaDB{
				Spec: mariadbv1alpha1.MariaDBSpec{
					Replicas: 3,
					Replication: &mariadbv1alpha1.Replication{
						Enabled: true,
					},
				},
				Status: mariadbv1alpha1.MariaDBStatus{
					CurrentPrimary: ptr.To("mariadb-repl-1"),
					Conditions: []metav1.Condition{
						{
							Type:   mariadbv1alpha1.ConditionTypeReplicationConfigured,
							Status: metav1.ConditionTrue,
						},
					},
				},
			},
			wantArchive: true,
		},
		{
			name:    "replication does not archive in a replica",
			podName: "mariadb-repl-0",
			mariadb: &mariadbv1alpha1.MariaDB{
				Spec: mariadbv1alpha1.MariaDBSpec{
					Replicas: 3,
					Replication: &mariadbv1alpha1.Replication{
						Enabled: true,
					},
				},
				Status: mariadbv1alpha1.MariaDBStatus{
					CurrentPrimary: ptr.To("mariadb-repl-1"),
				},
			},
			wantArchive: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			archiver := &Archiver{
				env: &environment.PodEnvironment{
					PodName: tt.podName,
				},
				logger: logr.Discard(),
			}
			assert.Equal(t, tt.wantArchive, archiver.shouldArchiveBinlogs(tt.mariadb))
		})
	}
}

func TestArchiveTickReportsMissingPointInTimeRecovery(t *testing.T) {
	mdb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{Name: "mariadb", Namespace: "default"},
		Spec: mariadbv1alpha1.MariaDBSpec{
			Replicas:               1,
			PointInTimeRecoveryRef: &mariadbv1alpha1.LocalObjectReference{Name: "pitr"},
		},
	}
	scheme := runtime.NewScheme()
	require.NoError(t, mariadbv1alpha1.AddToScheme(scheme))
	k8sClient := fake.NewClientBuilder().
		WithScheme(scheme).
		WithObjects(mdb).
		WithStatusSubresource(&mariadbv1alpha1.MariaDB{}).
		Build()
	recorder := events.NewFakeRecorder(10)
	archiver := &Archiver{
		env: &environment.PodEnvironment{
			PodName:      "mariadb-0",
			PodNamespace: "default",
			MariadbName:  "mariadb",
		},
		client:      k8sClient,
		refResolver: refresolver.New(k8sClient),
		recorder:    recorder,
		logger:      logr.Discard(),
	}

	require.NoError(t, archiver.archiveTick(context.Background()))

	var got mariadbv1alpha1.MariaDB
	require.NoError(t, k8sClient.Get(context.Background(), client.ObjectKeyFromObject(mdb), &got))
	cond := meta.FindStatusCondition(got.Status.Conditions, mariadbv1alpha1.ConditionTypeBinlogsArchived)
	require.NotNil(t, cond)
	assert.Equal(t, metav1.ConditionFalse, cond.Status)
	assert.Contains(t, cond.Message, "error getting PointInTimeRecovery")

	select {
	case event := <-recorder.Events:
		assert.Contains(t, event, mariadbv1alpha1.ReasonBinlogArchivalError)
	default:
		t.Fatal("expected a BinlogArchivalError event")
	}
}

// writeBinlog writes a binary log holding a single STOP_EVENT from serverId.
func writeBinlog(t *testing.T, path string, serverId uint32) {
	t.Helper()
	const headerSize = 19
	event := make([]byte, headerSize)
	binary.LittleEndian.PutUint32(event[0:], 1765670400) // timestamp
	event[4] = 3                                         // STOP_EVENT
	binary.LittleEndian.PutUint32(event[5:], serverId)
	binary.LittleEndian.PutUint32(event[9:], headerSize)    // event size
	binary.LittleEndian.PutUint32(event[13:], 4+headerSize) // next position
	require.NoError(t, os.WriteFile(path, append([]byte("\xfebin"), event...), 0o600))
}

func TestResetArchivedBinlogKeepsNewServerId(t *testing.T) {
	ctx := context.Background()
	dataDir := t.TempDir()
	binlogs := []string{"mariadb-bin.000001"}
	writeBinlog(t, filepath.Join(dataDir, binlogs[0]), 20)

	scheme := runtime.NewScheme()
	require.NoError(t, mariadbv1alpha1.AddToScheme(scheme))
	mdb := &mariadbv1alpha1.MariaDB{
		ObjectMeta: metav1.ObjectMeta{Name: "mariadb", Namespace: "default"},
		Status: mariadbv1alpha1.MariaDBStatus{
			PointInTimeRecovery: &mariadbv1alpha1.MariaDBPointInTimeRecoveryStatus{
				ServerId:              10,
				LastArchivedBinaryLog: "mariadb-bin.000005",
			},
		},
	}
	c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(mdb).WithStatusSubresource(mdb).Build()
	archiver := NewArchiver(dataDir, &environment.PodEnvironment{}, c, nil, logr.Discard())

	get := func() *mariadbv1alpha1.MariaDB {
		var got mariadbv1alpha1.MariaDB
		require.NoError(t, c.Get(ctx, types.NamespacedName{Name: "mariadb", Namespace: "default"}, &got))
		return &got
	}

	// server_id changed from 10 to 20: the archival status is reset, and records the new server_id.
	require.NoError(t, archiver.resetArchivedBinlog(ctx, binlogs, get()))
	status := get().Status.PointInTimeRecovery
	require.NotNil(t, status)
	assert.Equal(t, uint32(20), status.ServerId)
	assert.Empty(t, status.LastArchivedBinaryLog)

	// A later pass (after the previous one failed before updating the status) must not reset again.
	mdb = get()
	require.NoError(t, archiver.patchMariadbStatus(ctx, mdb, func(s *mariadbv1alpha1.MariaDBStatus) {
		s.PointInTimeRecovery.LastArchivedBinaryLog = "mariadb-bin.000001"
	}))
	require.NoError(t, archiver.resetArchivedBinlog(ctx, binlogs, get()))
	assert.Equal(t, "mariadb-bin.000001", get().Status.PointInTimeRecovery.LastArchivedBinaryLog)
}
