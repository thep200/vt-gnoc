package org

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestFold(t *testing.T) {
	assert.Equal(t, "le cuong", Fold(" Lê Cường "))
	assert.Equal(t, "dang duc", Fold("Đặng Đức"))
}

func TestWorkUnits(t *testing.T) {
	d := New([]Unit{
		{ID: "root", Active: true},
		{ID: "a", ParentID: "root", Active: true},
		{ID: "b", ParentID: "root", HeadUserID: "u", Active: true},
		{ID: "closed", HeadUserID: "u"},
	}, []Employee{{UserID: "u", UnitID: "a", Active: true}, {UserID: "x"}}, nil)
	assert.Equal(t, []string{"b", "a", "root"}, d.WorkUnits("u"))
	assert.Empty(t, d.WorkUnits("x"))
}

func TestWithin(t *testing.T) {
	d := New([]Unit{
		{ID: "root", Active: true},
		{ID: "a", ParentID: "root", Active: true},
		{ID: "a1", ParentID: "a"},
		{ID: "b", ParentID: "root", Active: true},
		{ID: "loop1", ParentID: "loop2"},
		{ID: "loop2", ParentID: "loop1"},
	}, nil, nil)
	assert.Equal(t, []string{"a", "a1"}, d.Within([]string{"a"}))
	assert.Equal(t, []string{"root", "a", "a1", "b"}, d.Within([]string{"root", "a"}))
	assert.Empty(t, d.Within(nil))
}
