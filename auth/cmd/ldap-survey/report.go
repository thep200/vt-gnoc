package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"auth-svc/internal/org"

	"github.com/go-ldap/ldap/v3"
)

// minShown hides rare titles, which could identify a person.
const minShown = 5

var (
	unitAttributes   = []string{"managedBy", "manager", "description"}
	personAttributes = []string{"displayName", "mail", "title", "department", "departmentNumber", "ou",
		"company", "division", "manager", "employeeType", "employeeNumber", "employeeID"}
	statusAttributes = []string{"userAccountControl", "nsAccountLock", "pwdAccountLockedTime"}

	// Same values as ldap.org_sync in config/yaml/default.yaml.
	rules = org.Rules{
		LeaderUnitPrefixes: []string{"Ban Tổng Giám đốc", "Ban Giám đốc", "BGĐ", "Lãnh đạo"},
		HeadTitlePrefixes:  []string{"Tổng Giám đốc", "Giám đốc", "Trưởng", "Chánh"},
	}
)

type schema struct {
	kind, userFilter, unitFilter, username, id string
}

func schemaFor(activeDirectory bool) schema {
	if activeDirectory {
		return schema{"Active Directory", "(&(objectCategory=person)(objectClass=user))",
			"(objectClass=organizationalUnit)", "sAMAccountName", "objectGUID"}
	}
	return schema{"LDAP (not Active Directory)", "(objectClass=inetOrgPerson)",
		"(objectClass=organizationalUnit)", "uid", "entryUUID"}
}

func report(s schema, units, people []*ldap.Entry) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }

	active := make([]*ldap.Entry, 0, len(people))
	for _, p := range people {
		if !disabled(p) {
			active = append(active, p)
		}
	}
	line("# LDAP survey\n\n- Directory: %s\n- Units (OU): %d, with %s: %s", s.kind, len(units), s.id, ratio(filled(units, s.id), len(units)))
	line("- People: %d, disabled: %s\n- Rates below cover the %d people not disabled.", len(people), ratio(len(people)-len(active), len(people)), len(active))

	line("\n## Attributes\n\n| Entry | Attribute | Filled | Several values |\n|---|---|---|---|")
	for _, a := range unitAttributes {
		line("| unit | %s | %s | %d |", a, ratio(filled(units, a), len(units)), several(units, a))
	}
	for _, a := range personAttributes {
		line("| person | %s | %s | %d |", a, ratio(filled(active, a), len(active)), several(active, a))
	}
	for _, a := range statusAttributes {
		line("| person (all) | %s | %s | %d |", a, ratio(filled(people, a), len(people)), several(people, a))
	}
	line("\nPeople sharing an email with another entry: %d", sharedEmail(active))

	in := org.Entries{}
	for _, u := range units {
		in.Units = append(in.Units, org.UnitEntry{DN: u.DN, ExternalID: strings.ToLower(u.DN),
			Name: cmp.Or(u.GetEqualFoldAttributeValue("ou"), u.GetEqualFoldAttributeValue("name"))})
	}
	byDN := make(map[string]*ldap.Entry, len(active))
	for _, p := range active {
		// The DN stands in for the username, so duplicates cannot stop the survey.
		in.People = append(in.People, org.PersonEntry{DN: p.DN, Username: p.DN, Title: p.GetEqualFoldAttributeValue("title")})
		byDN[strings.ToLower(p.DN)] = p
	}
	line("\n## Reading the OU tree\n")
	layout, err := org.BuildLayout(in, rules)
	if err != nil {
		// The error text quotes DNs.
		line("The current sync rules cannot process this directory (malformed or duplicate DN).")
	} else {
		inUnit, sameName, types, members := 0, 0, map[string]int{}, map[string][]*ldap.Entry{}
		names := map[string]string{}
		children, roots := map[string]int{}, 0
		for _, u := range layout.Units {
			names[u.ExternalID] = u.Name
			types[u.Type]++
			if children[u.ParentID]++; u.ParentID == "" {
				roots++
			}
		}
		for _, p := range layout.People {
			if p.UnitID == "" {
				continue
			}
			inUnit++
			e := byDN[strings.ToLower(p.Username)]
			members[p.UnitID] = append(members[p.UnitID], e)
			if strings.EqualFold(strings.TrimSpace(e.GetEqualFoldAttributeValue("department")), names[p.UnitID]) {
				sameName++
			}
		}
		byTitle, withMembers := 0, 0
		for _, u := range layout.Units {
			if len(members[u.ExternalID]) == 0 {
				continue
			}
			withMembers++
			if u.Head != "" {
				byTitle++
			}
		}
		line("- Units after merging leader OUs: %d, top level: %d, without child units: %d", len(layout.Units), roots, countIf(layout.Units, func(u org.LayoutUnit) bool { return children[u.ExternalID] == 0 }))
		line("- Units by type:%s", counts(types, 1))
		line("- People in a unit: %s\n- People whose `department` equals their unit's name: %s", ratio(inUnit, len(active)), ratio(sameName, len(active)))
		line("- Units with people placed directly in them: %d", withMembers)
		line("- Of these, head found by title (current sync rule): %s", ratio(byTitle, withMembers))
		line("- Of these, head found by `manager`: %s", ratio(headsByManager(members), withMembers))
		line("- All units, head found by title (current sync rule): %s", ratio(countIf(layout.Units, func(u org.LayoutUnit) bool { return u.Head != "" }), len(layout.Units)))
	}

	line("\n## Reading user attributes\n")
	for _, a := range []string{"department", "departmentNumber", "ou"} {
		groups := map[string][]*ldap.Entry{}
		n := 0
		for _, p := range active {
			if v := strings.ToLower(strings.TrimSpace(p.GetEqualFoldAttributeValue(a))); v != "" {
				groups[v] = append(groups[v], p)
				n++
			}
		}
		line("- `%s`: people with a value %s, distinct values %d, head found by `manager` %s", a, ratio(n, len(active)), len(groups), ratio(headsByManager(groups), len(groups)))
	}

	titles := map[string]int{}
	for _, p := range active {
		if t := strings.TrimSpace(p.GetEqualFoldAttributeValue("title")); t != "" {
			titles[t]++
		}
	}
	line("\n## Titles held by at least %d people\n\nDistinct titles: %d%s", minShown, len(titles), counts(titles, minShown))
	return b.String()
}

// disabled reports the account states each directory product records.
func disabled(p *ldap.Entry) bool {
	uac, _ := strconv.ParseInt(p.GetEqualFoldAttributeValue("userAccountControl"), 10, 64)
	return uac&2 != 0 || strings.EqualFold(p.GetEqualFoldAttributeValue("nsAccountLock"), "true") ||
		p.GetEqualFoldAttributeValue("pwdAccountLockedTime") == "000001010000Z"
}

// headsByManager counts groups with exactly one member who manages another
// member and is not managed from inside the group.
func headsByManager(groups map[string][]*ldap.Entry) int {
	heads := 0
	for _, members := range groups {
		inside := map[string]bool{}
		for _, m := range members {
			inside[strings.ToLower(m.DN)] = true
		}
		tops := map[string]bool{}
		managers := map[string]string{}
		for _, m := range members {
			dn, manager := strings.ToLower(m.DN), strings.ToLower(m.GetEqualFoldAttributeValue("manager"))
			if inside[manager] && manager != dn {
				managers[dn] = manager
			}
		}
		for _, manager := range managers {
			if _, managed := managers[manager]; !managed {
				tops[manager] = true
			}
		}
		if len(tops) == 1 {
			heads++
		}
	}
	return heads
}

func sharedEmail(people []*ldap.Entry) int {
	seen, n := map[string]int{}, 0
	for _, p := range people {
		if m := strings.ToLower(p.GetEqualFoldAttributeValue("mail")); m != "" {
			seen[m]++
		}
	}
	for _, c := range seen {
		if c > 1 {
			n += c
		}
	}
	return n
}

func filled(entries []*ldap.Entry, attribute string) int {
	return countIf(entries, func(e *ldap.Entry) bool { return e.GetEqualFoldAttributeValue(attribute) != "" })
}

func several(entries []*ldap.Entry, attribute string) int {
	return countIf(entries, func(e *ldap.Entry) bool { return len(e.GetEqualFoldAttributeValues(attribute)) > 1 })
}

func countIf[T any](items []T, match func(T) bool) int {
	n := 0
	for _, i := range items {
		if match(i) {
			n++
		}
	}
	return n
}

func ratio(n, total int) string {
	if total == 0 {
		return "0/0"
	}
	return fmt.Sprintf("%d/%d (%.1f%%)", n, total, 100*float64(n)/float64(total))
}

func counts(m map[string]int, atLeast int) string {
	keys := slices.SortedFunc(maps.Keys(m), func(a, b string) int {
		return cmp.Or(cmp.Compare(m[b], m[a]), cmp.Compare(a, b))
	})
	var b strings.Builder
	for _, k := range keys {
		if m[k] >= atLeast {
			fmt.Fprintf(&b, "\n  - %s: %d", k, m[k])
		}
	}
	return b.String()
}
