package replication

import (
	"reflect"
	"testing"

	"github.com/go-logr/logr"
)

func TestParseGtid(t *testing.T) {
	logger := logr.Discard()

	tests := []struct {
		name         string
		input        string
		gtidDomainId uint32
		wantGtid     *Gtid
		wantErr      bool
	}{
		{
			name:         "empty",
			input:        "",
			gtidDomainId: 0,
			wantGtid:     nil,
			wantErr:      true,
		},
		{
			name:         "invalid",
			input:        "foo",
			gtidDomainId: 0,
			wantGtid:     nil,
			wantErr:      true,
		},
		{
			name:     "too few parts",
			input:    "1-2",
			wantGtid: nil,
			wantErr:  true,
		},
		{
			name:     "too many parts",
			input:    "1-2-3-4",
			wantGtid: nil,
			wantErr:  true,
		},
		{
			name:     "non-numeric domain",
			input:    "a-2-3",
			wantGtid: nil,
			wantErr:  true,
		},
		{
			name:     "non-numeric server",
			input:    "1-b-3",
			wantGtid: nil,
			wantErr:  true,
		},
		{
			name:     "non-numeric sequence",
			input:    "1-2-c",
			wantGtid: nil,
			wantErr:  true,
		},
		{
			name:         "all zero",
			input:        "0-0-0",
			gtidDomainId: 0,
			wantGtid: &Gtid{
				DomainID:   0,
				ServerID:   0,
				SequenceID: 0,
			},
			wantErr: false,
		},
		{
			name:         "valid",
			input:        "0-2001-48431",
			gtidDomainId: 0,
			wantGtid: &Gtid{
				DomainID:   0,
				ServerID:   2001,
				SequenceID: 48431,
			},
			wantErr: false,
		},
		{
			name:         "max values",
			input:        "0-4294967295-18446744073709551615",
			gtidDomainId: 0,
			wantGtid: &Gtid{
				DomainID:   0,
				ServerID:   4294967295,
				SequenceID: 18446744073709551615,
			},
			wantErr: false,
		},
		{
			name:         "multiple GTID, some invalid",
			input:        "2-a-48438,0-2001-48431,1-2101-48436",
			gtidDomainId: 0,
			wantGtid: &Gtid{
				DomainID:   0,
				ServerID:   2001,
				SequenceID: 48431,
			},
			wantErr: false,
		},
		{
			name:         "multiple GTID, some empty",
			input:        ",0-2002-48432",
			gtidDomainId: 0,
			wantGtid: &Gtid{
				DomainID:   0,
				ServerID:   2002,
				SequenceID: 48432,
			},
			wantErr: false,
		},
		{
			name:         "multiple GTID from same domain",
			input:        "0-2001-48431,0-2002-48432",
			gtidDomainId: 0,
			wantGtid: &Gtid{
				DomainID:   0,
				ServerID:   2001,
				SequenceID: 48431,
			},
			wantErr: false,
		},
		{
			name:         "1. multiple GTID from different domains",
			input:        "2-2201-48438,1-2101-48436,0-2001-48431",
			gtidDomainId: 0,
			wantGtid: &Gtid{
				DomainID:   0,
				ServerID:   2001,
				SequenceID: 48431,
			},
			wantErr: false,
		},
		{
			name:         "2. multiple GTID from different domains",
			input:        "0-2001-48431,2-2201-48438,1-2101-48436",
			gtidDomainId: 0,
			wantGtid: &Gtid{
				DomainID:   0,
				ServerID:   2001,
				SequenceID: 48431,
			},
			wantErr: false,
		},
		{
			name:         "3. multiple GTID from different domains",
			input:        "2-2201-48438,0-2001-48431,1-2101-48436",
			gtidDomainId: 0,
			wantGtid: &Gtid{
				DomainID:   0,
				ServerID:   2001,
				SequenceID: 48431,
			},
			wantErr: false,
		},
		{
			name:         "multiple GTID from different domains using non default domain",
			input:        "2-2201-48438,1-2101-48436,0-2001-48431",
			gtidDomainId: 1,
			wantGtid: &Gtid{
				DomainID:   1,
				ServerID:   2101,
				SequenceID: 48436,
			},
			wantErr: false,
		},
		{
			name:         "domain not found",
			input:        "2-2201-48438,1-2101-48436,0-2001-48431",
			gtidDomainId: 5,
			wantGtid:     nil,
			wantErr:      true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseGtidWithDomainId(tc.input, tc.gtidDomainId, logger)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error for input %q, got nil and result %#v", tc.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for input %q: %v", tc.input, err)
			}
			//nolint:staticcheck
			if got == nil {
				t.Fatalf("expected non-nil result for input %q", tc.input)
			}
			//nolint:staticcheck
			if got.DomainID != tc.wantGtid.DomainID || got.ServerID != tc.wantGtid.ServerID || got.SequenceID != tc.wantGtid.SequenceID {
				t.Fatalf("parse mismatch for input %q: got %+v, want %+v", tc.input, got, tc.wantGtid)
			}
		})
	}
}

func TestParseRawGtidInMetaFile(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		wantGtid string
		wantErr  bool
	}{
		{
			name:    "empty file",
			input:   "",
			wantErr: true,
		},
		{
			name:    "one field only",
			input:   "mariadb-repl-bin.000003",
			wantErr: true,
		},
		{
			name:    "two fields only",
			input:   "mariadb-repl-bin.000004 456",
			wantErr: true,
		},
		{
			name:     "valid format",
			input:    "mariadb-repl-bin.000001 335 0-10-9",
			wantGtid: "0-10-9",
			wantErr:  false,
		},
		{
			name:     "extra spaces and newline",
			input:    "  mariadb-repl-bin.000002   123    1-2-3  \n",
			wantGtid: "1-2-3",
			wantErr:  false,
		},
		{
			name:     "tabs between fields",
			input:    "bin\t12\t2-3-4",
			wantGtid: "2-3-4",
			wantErr:  false,
		},
	}

	for _, tc := range tests {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseRawGtidInMetaFile([]byte(tc.input))
			if tc.wantErr && err == nil {
				t.Fatal("error expected, got nil")
			}
			if !tc.wantErr && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.wantGtid {
				t.Fatalf("gtid mismatch: want=%q got=%q", tc.wantGtid, got)
			}
		})
	}
}

func TestMergeByDomain(t *testing.T) {
	tests := []struct {
		name  string
		gtids [][]Gtid
		want  []Gtid
	}{
		{
			name:  "empty",
			gtids: nil,
			want:  []Gtid{},
		},
		{
			name: "disjoint domains",
			gtids: [][]Gtid{
				{{DomainID: 0, ServerID: 1, SequenceID: 6}},
				{{DomainID: 10, ServerID: 2, SequenceID: 8}},
			},
			want: []Gtid{
				{DomainID: 0, ServerID: 1, SequenceID: 6},
				{DomainID: 10, ServerID: 2, SequenceID: 8},
			},
		},
		{
			name: "same domain, last one wins",
			gtids: [][]Gtid{
				{{DomainID: 0, ServerID: 1, SequenceID: 6}},
				{{DomainID: 0, ServerID: 1, SequenceID: 3}, {DomainID: 10, ServerID: 2, SequenceID: 8}},
			},
			want: []Gtid{
				{DomainID: 0, ServerID: 1, SequenceID: 3},
				{DomainID: 10, ServerID: 2, SequenceID: 8},
			},
		},
		{
			name: "sorted by domain",
			gtids: [][]Gtid{
				{{DomainID: 10, ServerID: 2, SequenceID: 8}, {DomainID: 0, ServerID: 1, SequenceID: 6}},
			},
			want: []Gtid{
				{DomainID: 0, ServerID: 1, SequenceID: 6},
				{DomainID: 10, ServerID: 2, SequenceID: 8},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged := MergeByDomain(tt.gtids...)
			if !reflect.DeepEqual(merged, tt.want) {
				t.Errorf("unexpected merge: got %v, want %v", merged, tt.want)
			}
		})
	}
}

func TestIsGtidPosAhead(t *testing.T) {
	tests := []struct {
		name    string
		pos     string
		target  string
		want    bool
		wantErr bool
	}{
		{name: "empty position", pos: "", target: "0-10-14401", want: false},
		{name: "same position", pos: "0-10-14401", target: "0-10-14401", want: false},
		{name: "behind", pos: "0-10-14400", target: "0-10-14401", want: false},
		{name: "ahead", pos: "0-10-14438", target: "0-10-14401", want: true},
		{name: "ahead with different server ID", pos: "0-11-748575", target: "0-10-748557", want: true},
		{name: "missing target domain", pos: "1-10-100", target: "0-10-50", want: false},
		{name: "ahead in one domain, equal in other", pos: "0-10-100,1-11-50", target: "0-10-90,1-11-50", want: true},
		{name: "ahead in one domain, behind in other", pos: "0-10-100,1-11-40", target: "0-10-90,1-11-50", want: false},
		{name: "extra domain in position", pos: "0-10-100,1-11-40", target: "0-10-90", want: true},
		{name: "invalid position", pos: "foo", target: "0-10-90", wantErr: true},
		{name: "empty target", pos: "0-10-90", target: "", want: false},
		{name: "empty position and target", pos: "", target: "", want: false},
		{name: "invalid target", pos: "0-10-90", target: "foo", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := IsGtidPosAhead(tt.pos, tt.target)
			if (err != nil) != tt.wantErr {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("unexpected result: got %v, want %v", got, tt.want)
			}
		})
	}
}
