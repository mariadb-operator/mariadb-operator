package binlog

import (
	"context"
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/environment"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
)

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
