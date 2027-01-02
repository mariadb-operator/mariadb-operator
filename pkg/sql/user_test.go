package sql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// recordingConnector is a database/sql connector that records the statements executed by the Client.
type recordingConnector struct {
	queries []string
}

func (c *recordingConnector) Connect(context.Context) (driver.Conn, error) {
	return &recordingConn{connector: c}, nil
}

func (c *recordingConnector) Driver() driver.Driver {
	return nil
}

type recordingConn struct {
	connector *recordingConnector
}

func (c *recordingConn) ExecContext(_ context.Context, query string, _ []driver.NamedValue) (driver.Result, error) {
	c.connector.queries = append(c.connector.queries, query)
	return driver.ResultNoRows, nil
}

func (c *recordingConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepared statements are not supported")
}

func (c *recordingConn) Begin() (driver.Tx, error) {
	return nil, errors.New("transactions are not supported")
}

func (c *recordingConn) Close() error {
	return nil
}

func TestUserMaxUserConnections(t *testing.T) {
	tests := []struct {
		name            string
		opts            []CreateUserOpt
		wantCreateQuery string
		wantAlterQuery  string
	}{
		{
			name:            "unset relies on server default",
			opts:            []CreateUserOpt{WithIdentifiedBy("secret")},
			wantCreateQuery: "CREATE USER IF NOT EXISTS 'bob'@'%' IDENTIFIED BY 'secret' ;",
			wantAlterQuery:  "ALTER USER 'bob'@'%' IDENTIFIED BY 'secret' ;",
		},
		{
			name:            "explicit zero",
			opts:            []CreateUserOpt{WithIdentifiedBy("secret"), WithMaxUserConnections(0)},
			wantCreateQuery: "CREATE USER IF NOT EXISTS 'bob'@'%' IDENTIFIED BY 'secret' WITH MAX_USER_CONNECTIONS 0 ;",
			wantAlterQuery:  "ALTER USER 'bob'@'%' IDENTIFIED BY 'secret' WITH MAX_USER_CONNECTIONS 0 ;",
		},
		{
			name:            "explicit limit",
			opts:            []CreateUserOpt{WithIdentifiedBy("secret"), WithMaxUserConnections(20)},
			wantCreateQuery: "CREATE USER IF NOT EXISTS 'bob'@'%' IDENTIFIED BY 'secret' WITH MAX_USER_CONNECTIONS 20 ;",
			wantAlterQuery:  "ALTER USER 'bob'@'%' IDENTIFIED BY 'secret' WITH MAX_USER_CONNECTIONS 20 ;",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Run("create", func(t *testing.T) {
				assertExecutedQuery(t, tt.wantCreateQuery, func(c *Client) error {
					return c.CreateUser(t.Context(), "'bob'@'%'", tt.opts...)
				})
			})
			t.Run("alter", func(t *testing.T) {
				assertExecutedQuery(t, tt.wantAlterQuery, func(c *Client) error {
					return c.AlterUser(t.Context(), "'bob'@'%'", tt.opts...)
				})
			})
		})
	}

	t.Run("unset in locked account", func(t *testing.T) {
		wantQuery := "CREATE USER IF NOT EXISTS 'bob'@'%' ACCOUNT LOCK PASSWORD EXPIRE ;"
		assertExecutedQuery(t, wantQuery, func(c *Client) error {
			return c.CreateUser(t.Context(), "'bob'@'%'")
		})
	})
}

func assertExecutedQuery(t *testing.T, wantQuery string, execFn func(*Client) error) {
	t.Helper()
	connector := &recordingConnector{}
	db := sql.OpenDB(connector)
	defer db.Close()

	if err := execFn(&Client{db: db}); err != nil {
		t.Fatalf("unexpected error executing query: %v", err)
	}
	if diff := cmp.Diff([]string{wantQuery}, connector.queries); diff != "" {
		t.Errorf("unexpected queries (-want +got):\n%s", diff)
	}
}
