package form

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var fields = []Field{
	{Key: "qty", Label: "Số lượng", Type: TypeNumber, Required: true},
	{Key: "size", Label: "Cỡ", Type: TypeSelect, Options: []string{"S", "M"}},
	{Key: "due", Label: "Hạn", Type: TypeDate},
	{Key: "vip", Label: "VIP", Type: TypeBoolean},
	{Key: "note", Label: "Ghi chú", Type: TypeText},
}

func TestClean(t *testing.T) {
	out, err := Clean(fields, map[string]any{"qty": 3.0, "size": "M", "due": "2027-01-31", "vip": false, "note": "  "}, true)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"qty": 3.0, "size": "M", "due": "2027-01-31", "vip": false}, out)
}

func TestCleanRejects(t *testing.T) {
	for name, data := range map[string]map[string]any{
		"missing required": {"size": "M"},
		"wrong number":     {"qty": "3"},
		"unknown option":   {"qty": 1.0, "size": "XL"},
		"bad date":         {"qty": 1.0, "due": "31/01/2027"},
		"wrong boolean":    {"qty": 1.0, "vip": "yes"},
		"unknown field":    {"qty": 1.0, "hack": true},
		"text not string":  {"qty": 1.0, "note": map[string]any{}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Clean(fields, data, true)
			assert.Error(t, err)
		})
	}
}

func TestCleanDraftAllowsMissingButNotWrong(t *testing.T) {
	_, err := Clean(fields, map[string]any{}, false)
	assert.NoError(t, err)
	_, err = Clean(fields, map[string]any{"qty": "x"}, false)
	assert.Error(t, err)
}

func TestValidateFields(t *testing.T) {
	_, err := ValidateFields(fields)
	assert.NoError(t, err)
	for name, bad := range map[string][]Field{
		"duplicate key": {{Key: "a", Label: "A", Type: TypeText}, {Key: "a", Label: "B", Type: TypeText}},
		"bad key":       {{Key: "a b", Label: "A", Type: TypeText}},
		"no label":      {{Key: "a", Type: TypeText}},
		"no options":    {{Key: "a", Label: "A", Type: TypeSelect, Options: []string{" "}}},
		"bad type":      {{Key: "a", Label: "A", Type: "file"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := ValidateFields(bad)
			assert.Error(t, err)
		})
	}
}
