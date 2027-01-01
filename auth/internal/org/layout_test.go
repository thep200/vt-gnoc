package org

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/text/unicode/norm"
)

var rules = Rules{
	LeaderUnitPrefixes: []string{"Ban Giám đốc", "Lãnh đạo"},
	HeadTitlePrefixes:  []string{"Giám đốc", "Trưởng"},
}

func unit(id, name, parentDN string) UnitEntry {
	dn := "ou=" + name
	if parentDN != "" {
		dn += "," + parentDN
	}
	return UnitEntry{DN: dn, ExternalID: id, Name: name}
}

func byID(l *Layout) map[string]LayoutUnit {
	out := map[string]LayoutUnit{}
	for _, u := range l.Units {
		out[u.ExternalID] = u
	}
	return out
}

func TestBuildLayoutMergesLeaderUnits(t *testing.T) {
	company := unit("c", "Công ty IDC", "dc=x")
	leaders := unit("l", norm.NFD.String("Ban Giám đốc"), company.DN)
	center := unit("t", "Trung tâm Cloud", company.DN)
	bu := unit("b", "BU Storage", center.DN)

	l, err := BuildLayout(Entries{
		Units: []UnitEntry{bu, leaders, center, company},
		People: []PersonEntry{
			{DN: "uid=minh," + leaders.DN, Username: "minh", Title: "Giám đốc"},
			{DN: "uid=pho," + leaders.DN, Username: "pho", Title: "Phó Giám đốc"},
			// The DN written by people and by OUs may differ in case.
			{DN: "uid=binh,OU=bu storage,OU=TRUNG TÂM CLOUD,ou=Công ty IDC,DC=x", Username: "binh", Title: "Trưởng BU"},
		},
	}, rules)
	require.NoError(t, err)

	units := byID(l)
	assert.Len(t, units, 3)
	assert.Equal(t, LayoutUnit{ExternalID: "c", Name: "Công ty IDC", Type: TypeCompany, Head: "minh"}, units["c"])
	assert.Equal(t, LayoutUnit{ExternalID: "t", ParentID: "c", Name: "Trung tâm Cloud", Type: TypeCenter}, units["t"])
	assert.Equal(t, LayoutUnit{ExternalID: "b", ParentID: "t", Name: "BU Storage", Type: TypeTeam, Head: "binh"}, units["b"])
	assert.Equal(t, "c", l.People[0].UnitID)
}

func TestBuildLayoutLeavesHeadEmptyWhenAmbiguous(t *testing.T) {
	dept := unit("p", "Phòng A", "dc=x")
	l, err := BuildLayout(Entries{
		Units: []UnitEntry{dept},
		People: []PersonEntry{
			{DN: "uid=a," + dept.DN, Username: "a", Title: "Trưởng phòng"},
			{DN: "uid=b," + dept.DN, Username: "b", Title: "Trưởng nhóm"},
		},
	}, rules)
	require.NoError(t, err)
	assert.Empty(t, byID(l)["p"].Head)
}

func TestBuildLayoutRejectsDuplicateUsernames(t *testing.T) {
	_, err := BuildLayout(Entries{People: []PersonEntry{
		{DN: "uid=a,dc=x", Username: "a"}, {DN: "uid=a,ou=y,dc=x", Username: "a"},
	}}, rules)
	assert.Error(t, err)
}

func TestCheckDrop(t *testing.T) {
	s := &Service{}
	s.cfg.MaxDropPercent = 20
	assert.NoError(t, s.checkDrop("users", 0, 0, 5))
	assert.NoError(t, s.checkDrop("users", 10, 2, 8))
	assert.ErrorIs(t, s.checkDrop("users", 10, 3, 7), ErrTooManyRemoved)
	assert.ErrorIs(t, s.checkDrop("users", 0, 0, 0), ErrTooManyRemoved)
}

func TestIsWithin(t *testing.T) {
	parents := map[string]string{"c": "b", "b": "a", "a": ""}
	assert.True(t, isWithin(parents, "c", "a"))
	assert.True(t, isWithin(parents, "a", "a"))
	assert.False(t, isWithin(parents, "a", "c"))
	assert.False(t, isWithin(parents, "", "a"))
}
