package sql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"
)

// userExistsDriver is a fake driver that records the query and returns a canned count or error.
type userExistsDriver struct {
	count int64
	err   error
	query *string
}

func (d *userExistsDriver) Open(string) (driver.Conn, error) { return d, nil }
func (d *userExistsDriver) Close() error                     { return nil }
func (d *userExistsDriver) Begin() (driver.Tx, error)        { return nil, errors.New("not supported") }
func (d *userExistsDriver) Prepare(query string) (driver.Stmt, error) {
	*d.query = query
	return d, d.err
}
func (d *userExistsDriver) NumInput() int { return -1 }
func (d *userExistsDriver) Exec([]driver.Value) (driver.Result, error) {
	return nil, errors.New("not supported")
}
func (d *userExistsDriver) Query([]driver.Value) (driver.Rows, error) {
	return &countRows{count: d.count}, nil
}

type countRows struct {
	count int64
	done  bool
}

func (r *countRows) Columns() []string { return []string{"COUNT(*)"} }
func (r *countRows) Close() error      { return nil }
func (r *countRows) Next(dest []driver.Value) error {
	if r.done {
		return io.EOF
	}
	r.done = true
	dest[0] = r.count
	return nil
}

func TestUserExists(t *testing.T) {
	tests := []struct {
		name       string
		count      int64
		queryErr   error
		wantExists bool
		wantErr    bool
	}{
		{name: "exists", count: 1, wantExists: true},
		{name: "does not exist", count: 0, wantExists: false},
		{name: "query error", queryErr: errors.New("boom"), wantExists: false, wantErr: true},
	}
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var query string
			driverName := fmt.Sprintf("user-exists-test-%d", i)
			sql.Register(driverName, &userExistsDriver{count: tt.count, err: tt.queryErr, query: &query})
			db, err := sql.Open(driverName, "")
			if err != nil {
				t.Fatalf("unexpected error opening DB: %v", err)
			}
			defer db.Close()

			exists, err := (&Client{db: db}).UserExists(context.Background(), "app", "%")
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v, wantErr: %v", err, tt.wantErr)
			}
			if exists != tt.wantExists {
				t.Errorf("expected exists %v, got %v", tt.wantExists, exists)
			}
			if !strings.Contains(query, "mysql.global_priv") {
				t.Errorf("expected query to use mysql.global_priv, got %q", query)
			}
		})
	}
}
