package org

import (
	"fmt"
	"strings"

	"github.com/go-ldap/ldap/v3"
	"golang.org/x/text/unicode/norm"
)

// Unit types.
const (
	TypeCompany    = "COMPANY"
	TypeBoard      = "BOARD"
	TypeDepartment = "DEPARTMENT"
	TypeCenter     = "CENTER"
	TypeBranch     = "BRANCH"
	TypeTeam       = "TEAM"
)

// Entries is the raw content of the directory server.
type Entries struct {
	Units  []UnitEntry
	People []PersonEntry
}

type UnitEntry struct {
	DN         string
	ExternalID string
	Name       string
}

type PersonEntry struct {
	DN       string
	Username string
	FullName string
	Email    string
	Title    string
}

// Layout is the organisation derived from Entries. Units and people refer to
// each other by external id and username.
type Layout struct {
	Units  []LayoutUnit
	People []LayoutPerson
}

type LayoutUnit struct {
	ExternalID string
	ParentID   string
	Name       string
	Type       string
	Head       string
}

type LayoutPerson struct {
	Username string
	FullName string
	Email    string
	Title    string
	UnitID   string
}

// Rules tell units and leaders apart by name.
type Rules struct {
	LeaderUnitPrefixes []string
	HeadTitlePrefixes  []string
}

// BuildLayout maps every OU to a unit, except leader OUs, whose members and
// children belong to the unit above. A unit's head is its only member whose
// title matches; with none or several candidates the head is left empty.
func BuildLayout(in Entries, rules Rules) (*Layout, error) {
	byDN := make(map[string]UnitEntry, len(in.Units))
	seen := make(map[string]string, len(in.Units))
	for _, u := range in.Units {
		key, err := dnKey(u.DN)
		if err != nil {
			return nil, err
		}
		if other, dup := seen[u.ExternalID]; dup {
			return nil, fmt.Errorf("units %q and %q share the external id %q", other, u.DN, u.ExternalID)
		}
		seen[u.ExternalID] = u.DN
		byDN[strings.Join(key, sep)] = u
	}

	// owner returns the closest unit strictly above the entry that is not a leader OU.
	owner := func(key []string) (string, bool) {
		for i := 1; i < len(key); i++ {
			if u, ok := byDN[strings.Join(key[i:], sep)]; ok && !hasPrefix(u.Name, rules.LeaderUnitPrefixes) {
				return u.ExternalID, true
			}
		}
		return "", false
	}

	out := &Layout{}
	// A leader OU without a unit above has nothing to merge into, so it stays a unit.
	standalone := make(map[string]string)
	for _, u := range in.Units {
		key, _ := dnKey(u.DN)
		parent, hasParent := owner(key)
		if hasPrefix(u.Name, rules.LeaderUnitPrefixes) {
			if hasParent {
				continue
			}
			standalone[strings.Join(key, sep)] = u.ExternalID
		}
		out.Units = append(out.Units, LayoutUnit{
			ExternalID: u.ExternalID,
			ParentID:   parent,
			Name:       clean(u.Name),
			Type:       unitType(u.Name, !hasParent),
		})
	}

	heads := make(map[string][]string)
	usernames := make(map[string]string, len(in.People))
	for _, p := range in.People {
		key, err := dnKey(p.DN)
		if err != nil {
			return nil, err
		}
		if other, dup := usernames[p.Username]; dup {
			return nil, fmt.Errorf("entries %q and %q share the username %q", other, p.DN, p.Username)
		}
		usernames[p.Username] = p.DN

		unit, ok := owner(key)
		for i := 1; !ok && i < len(key); i++ {
			unit, ok = standalone[strings.Join(key[i:], sep)]
		}
		if ok && hasPrefix(p.Title, rules.HeadTitlePrefixes) {
			heads[unit] = append(heads[unit], p.Username)
		}
		out.People = append(out.People, LayoutPerson{
			Username: p.Username,
			FullName: clean(p.FullName),
			Email:    strings.TrimSpace(p.Email),
			Title:    clean(p.Title),
			UnitID:   unit,
		})
	}
	for i, u := range out.Units {
		if candidates := heads[u.ExternalID]; len(candidates) == 1 {
			out.Units[i].Head = candidates[0]
		}
	}
	return out, nil
}

const sep = "\x1f"

// dnKey splits a DN into comparable parts, the entry itself first.
func dnKey(dn string) ([]string, error) {
	parsed, err := ldap.ParseDN(dn)
	if err != nil {
		return nil, fmt.Errorf("parse DN %q: %w", dn, err)
	}
	key := make([]string, 0, len(parsed.RDNs))
	for _, rdn := range parsed.RDNs {
		parts := make([]string, 0, len(rdn.Attributes))
		for _, a := range rdn.Attributes {
			parts = append(parts, fold(a.Type)+"="+fold(a.Value))
		}
		key = append(key, strings.Join(parts, "+"))
	}
	return key, nil
}

// clean normalises to NFC: Vietnamese text reaches LDAP both composed and decomposed.
func clean(s string) string { return norm.NFC.String(strings.TrimSpace(s)) }

func fold(s string) string { return strings.ToLower(clean(s)) }

func hasPrefix(s string, prefixes []string) bool {
	s = fold(s)
	for _, p := range prefixes {
		if p = fold(p); p != "" && strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

func unitType(name string, isRoot bool) string {
	for _, t := range []struct{ prefix, unitType string }{
		{"Công ty", TypeCompany},
		{"Trung tâm", TypeCenter},
		{"Chi nhánh", TypeBranch},
		{"Phòng", TypeDepartment},
		{"Ban", TypeBoard},
	} {
		if hasPrefix(name, []string{t.prefix}) {
			return t.unitType
		}
	}
	if isRoot {
		return TypeCompany
	}
	return TypeTeam
}
