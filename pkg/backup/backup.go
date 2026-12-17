package backup

import (
	"fmt"
	"path/filepath"
	"time"
)

const timeLayout = time.RFC3339

// fileNameTimeLayout is the layout used for the date in backup file names.
// It avoids colons, which are not supported by some filesystems (e.g. Windows-based NFS servers).
const fileNameTimeLayout = "2006-01-02T15-04-05Z"

// time.Now cannot be mocked globally, this is to allow overriding the now func from tests
var now = time.Now

// FormatBackupDate formats a time with the layout compatible with this module.
func FormatBackupDate(t time.Time) string {
	return t.Format(timeLayout)
}

// ParseBackupDate parses a time string with the layout compatible with this module.
func ParseBackupDate(timeRaw string) (time.Time, error) {
	t, err := time.Parse(timeLayout, timeRaw)
	if err != nil {
		return time.Time{}, fmt.Errorf("error parsing backup date: %v", err)
	}
	return t, nil
}

// parseBackupFileNameDate parses the date contained in a backup file name.
// It supports the current colon-free layout (e.g. 2023-12-22T13-00-00Z) as well as
// the legacy RFC3339 layout (e.g. 2023-12-22T13:00:00Z) for backwards compatibility.
func parseBackupFileNameDate(timeRaw string) (time.Time, error) {
	if t, err := time.Parse(fileNameTimeLayout, timeRaw); err == nil {
		return t, nil
	}
	return ParseBackupDate(timeRaw)
}

// GetFilePath returns the path to a backup file.
func GetFilePath(path, fileName string) string {
	if filepath.IsAbs(fileName) {
		return fileName
	}
	return filepath.Join(path, fileName)
}
