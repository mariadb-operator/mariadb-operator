package backup

import (
	"strings"
	"testing"
)

func TestGetFilePath(t *testing.T) {
	tests := []struct {
		name         string
		path         string
		fileName     string
		wantFilePath string
	}{
		{
			name:         "empty path",
			path:         "",
			fileName:     "backup.2023-12-22T13:00:00Z.foo.sql",
			wantFilePath: "backup.2023-12-22T13:00:00Z.foo.sql",
		},
		{
			name:         "add path",
			path:         "/backup",
			fileName:     "backup.2023-12-22T13:00:00Z.foo.sql",
			wantFilePath: "/backup/backup.2023-12-22T13:00:00Z.foo.sql",
		},
		{
			name:         "already has relative path",
			path:         "/backup",
			fileName:     "mariadb/backup.2023-12-22T13:00:00Z.foo.sql",
			wantFilePath: "/backup/mariadb/backup.2023-12-22T13:00:00Z.foo.sql",
		},
		{
			name:         "already has absolute path",
			path:         "/backup",
			fileName:     "/backup/backup.2023-12-22T13:00:00Z.foo.sql",
			wantFilePath: "/backup/backup.2023-12-22T13:00:00Z.foo.sql",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filePath := GetFilePath(tt.path, tt.fileName)
			if tt.wantFilePath != filePath {
				t.Fatalf("unexpected file path, expected: %v got: %v", tt.wantFilePath, filePath)
			}
		})
	}
}

func TestParseBackupDate(t *testing.T) {
	if _, err := ParseBackupDate("2024-02-29T23:59:59Z"); err != nil {
		t.Errorf("RFC3339 backup date should parse: %v", err)
	}
	if _, err := ParseBackupDate("2024-02-29T23-59-59Z"); err != nil {
		t.Errorf("hyphenated backup date should parse: %v", err)
	}
	// The hyphenated layout is parse-only with a literal Z: numeric offsets are not accepted.
	if _, err := ParseBackupDate("2024-02-29T23-59-59+02:00"); err == nil {
		t.Errorf("hyphenated backup date with numeric offset should be rejected")
	}
	_, err := ParseBackupDate("2024-02-29T23:59:59")
	if err == nil {
		t.Fatalf("corrupt backup date should not parse")
	}
	if !strings.Contains(err.Error(), "RFC3339 layout") || !strings.Contains(err.Error(), "hyphenated layout") {
		t.Errorf("error should mention both layouts, got: %v", err)
	}
}
