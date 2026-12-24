package replication

import (
	"bytes"
	"encoding"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/go-logr/logr"
)

// compile-time interface assertions
var (
	_ encoding.TextMarshaler   = (*Gtid)(nil)
	_ encoding.TextUnmarshaler = (*Gtid)(nil)
	_ json.Marshaler           = (*Gtid)(nil)
	_ json.Unmarshaler         = (*Gtid)(nil)
)

// Gtid is a Global Transaction ID. See: https://mariadb.com/docs/server/ha-and-performance/standard-replication/gtid#implementation.
// +kubebuilder:validation:Type=string
type Gtid struct {
	DomainID   uint32
	ServerID   uint32
	SequenceID uint64
}

func (g *Gtid) String() string {
	return fmt.Sprintf("%d-%d-%d", g.DomainID, g.ServerID, g.SequenceID)
}

func (g *Gtid) MarshalText() ([]byte, error) {
	if g == nil {
		return nil, nil
	}
	return []byte(g.String()), nil
}

func (g *Gtid) UnmarshalText(text []byte) error {
	if g == nil {
		return fmt.Errorf("nil Gtid receiver")
	}
	if len(text) == 0 {
		return fmt.Errorf("empty GTID text")
	}
	parsed, err := ParseGtid(string(text))
	if err != nil {
		return err
	}
	*g = *parsed
	return nil
}

func (g *Gtid) MarshalJSON() ([]byte, error) {
	if g == nil {
		return []byte("null"), nil
	}
	return json.Marshal(g.String())
}

func (g *Gtid) UnmarshalJSON(data []byte) error {
	if g == nil {
		return fmt.Errorf("nil Gtid receiver")
	}
	if len(data) == 0 || string(data) == "null" {
		*g = Gtid{}
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return fmt.Errorf("gtid: expected JSON string or null: %w", err)
	}
	parsed, err := ParseGtid(s)
	if err != nil {
		return err
	}
	*g = *parsed
	return nil
}

func (g *Gtid) LessThan(o *Gtid) (bool, error) {
	if g == nil || o == nil {
		return false, nil
	}
	if g.DomainID != o.DomainID {
		return false, fmt.Errorf("domain IDs are different (%d and %d). Not comparable", g.DomainID, o.DomainID)
	}
	return g.SequenceID < o.SequenceID, nil
}

func (g *Gtid) Equal(o *Gtid) bool {
	if g == nil || o == nil {
		return false
	}
	return g.DomainID == o.DomainID &&
		g.ServerID == o.ServerID &&
		g.SequenceID == o.SequenceID
}

func (g *Gtid) GreaterThan(o *Gtid) (bool, error) {
	if g == nil || o == nil {
		return false, nil
	}
	if g.DomainID != o.DomainID {
		return false, fmt.Errorf("domain IDs are different (%d and %d). Not comparable", g.DomainID, o.DomainID)
	}
	return g.SequenceID > o.SequenceID, nil
}

// Diff returns the sequence difference between the current GTID and the one provided as argument.
// If the GTID provided as argument is older than the current GTID, -1 is returned.
// Otherwise the sequence difference is returned.
func (g *Gtid) Diff(o *Gtid) (int, error) {
	if g == nil || o == nil {
		return 0, nil
	}
	if g.DomainID != o.DomainID {
		return 0, fmt.Errorf("domain IDs are different (%d and %d). Not comparable", g.DomainID, o.DomainID)
	}
	if o.SequenceID <= g.SequenceID {
		return -1, nil
	}
	return int(o.SequenceID - g.SequenceID), nil
}

func ParseGtidWithDomainId(rawGtid string, domainId uint32, logger logr.Logger) (*Gtid, error) {
	if !strings.Contains(rawGtid, ",") {
		return ParseGtid(rawGtid)
	}
	parts := strings.Split(rawGtid, ",")

	for _, part := range parts {
		rawGtid = strings.TrimSpace(part)
		if part == "" {
			logger.Info("Ignoring empty GTID")
			continue
		}

		gtid, err := ParseGtid(rawGtid)
		if err != nil {
			logger.Error(err, "Error parsing GTID", "gtid", rawGtid)
			continue
		}
		if gtid.DomainID == domainId {
			return gtid, nil
		}
	}
	return nil, fmt.Errorf("GTID for domain ID %d not found", domainId)
}

func ParseGtid(rawGtid string) (*Gtid, error) {
	if rawGtid == "" {
		return nil, fmt.Errorf("empty GTID string")
	}
	parts := strings.Split(rawGtid, "-")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid GTID format: expected 3 parts (domain-server-sequence), got %d", len(parts))
	}

	domainID, err := strconv.ParseUint(parts[0], 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid domain ID: %v", err)
	}
	serverID, err := strconv.ParseUint(parts[1], 10, 32)
	if err != nil {
		return nil, fmt.Errorf("invalid server ID: %v", err)
	}
	sequenceID, err := strconv.ParseUint(parts[2], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid sequence ID: %v", err)
	}

	return &Gtid{
		DomainID:   uint32(domainID),
		ServerID:   uint32(serverID),
		SequenceID: sequenceID,
	}, nil
}

// ParseGtidInMetadataFile extracts the raw GTID from a mariadb-operator.info file.
// Example line: "mariadb-repl-bin.000001 335 0-10-9"
func ParseRawGtidInMetaFile(fileBytes []byte) (string, error) {
	trimmed := bytes.TrimSpace(fileBytes)
	if len(trimmed) == 0 {
		return "", errors.New("file is empty")
	}
	parts := strings.Fields(string(trimmed))
	if len(parts) < 3 {
		return "", errors.New("unexpected file format, expected at least 3 fields")
	}
	return parts[2], nil
}

func ParseAllGtids(rawGtid string) ([]Gtid, error) {
	if rawGtid == "" {
		return nil, errors.New("input raw GTID must be set")
	}
	if !strings.Contains(rawGtid, ",") {
		gtid, err := ParseGtid(rawGtid)
		if err != nil {
			return nil, fmt.Errorf("error parsing GTID %s: %v", rawGtid, err)
		}
		return []Gtid{*gtid}, nil
	}
	var gtids []Gtid

	for rawPart := range strings.SplitSeq(rawGtid, ",") {
		part := strings.TrimSpace(rawPart)
		if part == "" {
			continue
		}
		gtid, err := ParseGtid(part)
		if err != nil {
			return nil, fmt.Errorf("error parsing GTID %s: %v", part, err)
		}
		gtids = append(gtids, *gtid)
	}
	return gtids, nil
}

// IsGtidPosAhead returns true when the GTID position 'pos' contains every domain of 'target', with a sequence greater than or equal
// to the target one, and is strictly ahead in at least one of them. An empty 'pos' or 'target' is never ahead.
func IsGtidPosAhead(pos, target string) (bool, error) {
	if pos == "" || target == "" {
		return false, nil
	}
	posGtids, err := ParseAllGtids(pos)
	if err != nil {
		return false, fmt.Errorf("error parsing GTID position: %v", err)
	}
	targetGtids, err := ParseAllGtids(target)
	if err != nil {
		return false, fmt.Errorf("error parsing target GTID: %v", err)
	}
	posByDomain := make(map[uint32]uint64, len(posGtids))
	for _, g := range posGtids {
		posByDomain[g.DomainID] = g.SequenceID
	}

	isAhead := false
	for _, g := range targetGtids {
		seq, ok := posByDomain[g.DomainID]
		if !ok || seq < g.SequenceID {
			return false, nil
		}
		if seq > g.SequenceID {
			isAhead = true
		}
	}
	return isAhead, nil
}

func FilterByDomain(gtids []Gtid, keepDomains ...uint32) []Gtid {
	var filtered []Gtid
	keepMap := make(map[uint32]bool)
	for _, d := range keepDomains {
		keepMap[d] = true
	}

	for _, g := range gtids {
		if keepMap[g.DomainID] {
			filtered = append(filtered, g)
		}
	}
	return filtered
}

func GtidsToString(gtids ...Gtid) string {
	if len(gtids) == 0 {
		return ""
	}
	gtidStrings := make([]string, len(gtids))
	for i, g := range gtids {
		gtidStrings[i] = g.String()
	}
	return strings.Join(gtidStrings, ",")
}

// MergeByDomain merges the given GTIDs by replication domain, the last GTID for a given domain
// taking precedence over the previous ones. The result is sorted by domain to keep it deterministic.
func MergeByDomain(gtids ...[]Gtid) []Gtid {
	byDomain := make(map[uint32]Gtid)
	for _, list := range gtids {
		for _, gtid := range list {
			byDomain[gtid.DomainID] = gtid
		}
	}

	union := make([]Gtid, 0, len(byDomain))
	for _, gtid := range byDomain {
		union = append(union, gtid)
	}
	sort.Slice(union, func(i, j int) bool {
		return union[i].DomainID < union[j].DomainID
	})
	return union
}
