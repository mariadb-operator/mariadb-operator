package backup

import (
	"fmt"
	"path/filepath"
	"time"
)

const timeLayout = time.RFC3339

// hyphenTimeLayout is timeLayout with '-' instead of ':' in the time part:
// Windows filesystems refuse ':' in file names, so new backup files use it,
// while ParseBackupDate still accepts the RFC3339 form of older files.
// Parse-only: the trailing Z is a literal, so numeric offsets such as +02:00
// are rejected on parse, and formatting with this layout would only ever
// produce the Z form. Do not use it to format new backup names.
const hyphenTimeLayout = "2006-01-02T15-04-05Z"

// time.Now cannot be mocked globally, this is to allow overriding the now func from tests
var now = time.Now

// FormatBackupDate formats a time with the layout compatible with this module.
func FormatBackupDate(t time.Time) string {
	return t.Format(timeLayout)
}

// ParseBackupDate parses a time string with the layout compatible with this module.
// Both the RFC3339 form of existing files and the hyphenated form are accepted.
func ParseBackupDate(timeRaw string) (time.Time, error) {
	t, errRFC3339 := time.Parse(timeLayout, timeRaw)
	if errRFC3339 == nil {
		return t, nil
	}
	t, errHyphenated := time.Parse(hyphenTimeLayout, timeRaw)
	if errHyphenated == nil {
		return t, nil
	}
	return time.Time{}, fmt.Errorf("error parsing backup date %q: RFC3339 layout: %w; hyphenated layout: %v",
		timeRaw, errRFC3339, errHyphenated)
}

// GetFilePath returns the path to a backup file.
func GetFilePath(path, fileName string) string {
	if filepath.IsAbs(fileName) {
		return fileName
	}
	return filepath.Join(path, fileName)
}
