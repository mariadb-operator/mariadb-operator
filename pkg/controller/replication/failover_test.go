package replication

import (
	"testing"

	"github.com/go-logr/logr"
	"github.com/mariadb-operator/mariadb-operator/v26/pkg/replication"
)

func TestFurthestAdvancedCandidate(t *testing.T) {
	gtid := func(rawGtid string) *replication.Gtid {
		g, err := replication.ParseGtid(rawGtid)
		if err != nil {
			t.Fatalf("unexpected error parsing GTID %q: %v", rawGtid, err)
		}
		return g
	}

	tests := []struct {
		name       string
		candidates []promotionCandidate
		want       string
	}{
		{
			name: "furthest advanced first",
			candidates: []promotionCandidate{
				{name: "mariadb-repl-1", gtidCurrentPos: gtid("0-10-120")},
				{name: "mariadb-repl-2", gtidCurrentPos: gtid("0-10-80")},
			},
			want: "mariadb-repl-1",
		},
		{
			name: "furthest advanced last",
			candidates: []promotionCandidate{
				{name: "mariadb-repl-1", gtidCurrentPos: gtid("0-10-80")},
				{name: "mariadb-repl-2", gtidCurrentPos: gtid("0-10-120")},
			},
			want: "mariadb-repl-2",
		},
		{
			name: "furthest advanced in the middle",
			candidates: []promotionCandidate{
				{name: "mariadb-repl-1", gtidCurrentPos: gtid("0-10-95")},
				{name: "mariadb-repl-2", gtidCurrentPos: gtid("0-10-120")},
				{name: "mariadb-repl-3", gtidCurrentPos: gtid("0-10-80")},
			},
			want: "mariadb-repl-2",
		},
		{
			name: "candidate without GTID is skipped",
			candidates: []promotionCandidate{
				{name: "mariadb-repl-1", gtidCurrentPos: nil},
				{name: "mariadb-repl-2", gtidCurrentPos: gtid("0-10-80")},
				{name: "mariadb-repl-3", gtidCurrentPos: gtid("0-10-120")},
			},
			want: "mariadb-repl-3",
		},
	}

	handler := &FailoverHandler{logger: logr.Discard()}
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			got := handler.furthestAdvancedCandidate(tt.candidates)
			if got == nil {
				t.Fatalf("expected candidate %q, got none", tt.want)
			}
			if got.name != tt.want {
				t.Errorf("expected candidate %q, got %q", tt.want, got.name)
			}
		})
	}
}
