package binlog

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-logr/logr"
	mariadbv1alpha1 "github.com/mariadb-operator/mariadb-operator/v26/api/v1alpha1"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/compression"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/interfaces"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const stagingTestBinlog = "sample-bin.000001"

type stagingTestStorage struct {
	interfaces.BlobStorage
	exists bool
	put    func(io.Reader, int64) error
}

func (s stagingTestStorage) Exists(context.Context, string) (bool, error) {
	return s.exists, nil
}

func (s stagingTestStorage) PutObjectWithOptions(_ context.Context, _ string, r io.Reader, size int64) error {
	return s.put(r, size)
}

func writeStagingTestBinlog(t *testing.T, path string) []byte {
	t.Helper()
	// MariaDB binlog magic followed by a minimal STOP_EVENT from server 7.
	data := []byte{0xfe, 'b', 'i', 'n', 1, 0, 0, 0, 3, 7, 0, 0, 0, 19, 0, 0, 0, 23, 0, 0, 0, 0, 0}
	require.NoError(t, os.WriteFile(path, data, 0600))
	return data
}

func TestUploadBinlogStaging(t *testing.T) {
	for _, tt := range []struct {
		name      string
		algorithm mariadbv1alpha1.CompressAlgorithm
		retry     bool
	}{
		{name: "unset"},
		{name: "none with retry", algorithm: mariadbv1alpha1.CompressNone, retry: true},
		{name: "gzip", algorithm: mariadbv1alpha1.CompressGzip},
	} {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, stagingTestBinlog)
			original := writeStagingTestBinlog(t, path)
			algorithm := tt.algorithm
			if algorithm == "" {
				algorithm = mariadbv1alpha1.CompressNone
			}
			compressor, err := compression.NewCompressor(algorithm, 1)
			require.NoError(t, err)

			attempts := 0
			storage := stagingTestStorage{put: func(r io.Reader, size int64) error {
				attempts++
				file, ok := r.(*os.File)
				require.True(t, ok, "expected an open file, got %T", r)
				entries, err := os.ReadDir(dir)
				require.NoError(t, err)
				if algorithm == mariadbv1alpha1.CompressGzip {
					assert.NotEqual(t, path, file.Name())
					assert.Len(t, entries, 2)
				} else {
					assert.Equal(t, path, file.Name())
					assert.Len(t, entries, 1)
				}
				if tt.retry && attempts == 1 {
					prefix := make([]byte, 4)
					_, err := io.ReadFull(r, prefix)
					require.NoError(t, err)
					assert.Equal(t, original[:len(prefix)], prefix)
					assert.Equal(t, int64(len(original)), size)
					return errors.New("temporary upload failure")
				}
				contents, err := io.ReadAll(r)
				require.NoError(t, err)
				assert.Equal(t, int64(len(contents)), size)
				if algorithm == mariadbv1alpha1.CompressGzip {
					gz, err := gzip.NewReader(bytes.NewReader(contents))
					require.NoError(t, err)
					defer gz.Close()
					contents, err = io.ReadAll(gz)
					require.NoError(t, err)
				}
				assert.Equal(t, original, contents)
				return nil
			}}
			pitr := &mariadbv1alpha1.PointInTimeRecovery{}
			pitr.Spec.Compression = tt.algorithm
			uploader := NewUploader(dir, storage, compressor, logr.Discard())
			require.NoError(t, uploader.Upload(t.Context(), stagingTestBinlog, &mariadbv1alpha1.MariaDB{}, pitr))
			if tt.retry {
				assert.Equal(t, 2, attempts)
			} else {
				assert.Equal(t, 1, attempts)
			}
			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			require.Len(t, entries, 1)
			contents, err := os.ReadFile(path)
			require.NoError(t, err)
			assert.Equal(t, original, contents)
		})
	}
}

func TestUploadBinlogSkipsExistingObject(t *testing.T) {
	dir := t.TempDir()
	writeStagingTestBinlog(t, filepath.Join(dir, stagingTestBinlog))
	storage := stagingTestStorage{exists: true, put: func(io.Reader, int64) error {
		t.Fatal("existing object should not be uploaded again")
		return nil
	}}
	pitr := &mariadbv1alpha1.PointInTimeRecovery{}
	pitr.Spec.Compression = mariadbv1alpha1.CompressGzip
	uploader := NewUploader(dir, storage, nil, logr.Discard())
	require.NoError(t, uploader.Upload(t.Context(), stagingTestBinlog, &mariadbv1alpha1.MariaDB{}, pitr))
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	require.Len(t, entries, 1)
}
