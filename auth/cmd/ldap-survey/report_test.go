package main

import (
	"strings"
	"testing"

	"github.com/go-ldap/ldap/v3"
)

func person(cn, ou, title, manager, uac string) *ldap.Entry {
	attributes := map[string][]string{
		"title": {title}, "department": {ou}, "mail": {cn + "@example.org"}, "userAccountControl": {uac},
	}
	if manager != "" {
		attributes["manager"] = []string{manager}
	}
	return ldap.NewEntry("CN="+cn+",OU="+ou+",DC=example,DC=org", attributes)
}

func TestReport(t *testing.T) {
	var units []*ldap.Entry
	for _, name := range []string{"Phòng A", "Phòng B"} {
		units = append(units, ldap.NewEntry("OU="+name+",DC=example,DC=org",
			map[string][]string{"ou": {name}, "objectGUID": {name}}))
	}
	people := []*ldap.Entry{
		person("secret-a1", "Phòng A", "Trưởng phòng", "", "512"),
		person("secret-a2", "Phòng A", "Kỹ sư", "cn=secret-a1,ou=phòng a,dc=example,dc=org", "512"),
		person("secret-b1", "Phòng B", "Unique title", "", "512"),
		person("secret-b2", "Phòng B", "Trưởng phòng", "", "514"),
	}

	got := report(schemaFor(true), units, people)

	for _, want := range []string{
		"disabled: 1/4 (25.0%)",
		"People in a unit: 3/3 (100.0%)",
		"head found by title (current sync rule): 1/2 (50.0%)", // B's only head is disabled
		"Of these, head found by `manager`: 1/2 (50.0%)",
		"`department`: people with a value 3/3 (100.0%), distinct values 2, head found by `manager` 1/2 (50.0%)",
		"| unit | managedBy | 0/2 (0.0%) | 0 |",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("report lacks %q", want)
		}
	}
	for _, private := range []string{"secret-", "example", "Unique title"} {
		if strings.Contains(got, private) {
			t.Errorf("report leaks %q", private)
		}
	}
	if t.Failed() {
		t.Log(got)
	}
}
