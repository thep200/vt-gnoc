package workflow

import (
	"testing"

	"service-request/internal/org"

	"github.com/stretchr/testify/assert"
)

func TestAssign(t *testing.T) {
	own := func(id string) Assignment { return Assignment{UserID: id} }
	stands := func(id, forID string) Assignment { return Assignment{UserID: id, ForID: forID} }
	for name, tc := range map[string]struct {
		dir       *org.Directory
		mode      string
		approvers []string
		delegates map[string]string
		want      []Assignment
	}{
		"nobody away":               {approvers: []string{"lead", "dir"}, want: []Assignment{own("lead"), own("dir")}},
		"no approvers":              {delegates: map[string]string{"lead": "fin"}},
		"delegate takes over":       {approvers: []string{"lead"}, delegates: map[string]string{"lead": "fin"}, want: []Assignment{stands("fin", "lead")}},
		"delegate is the requester": {approvers: []string{"lead"}, delegates: map[string]string{"lead": "staff"}, want: []Assignment{own("lead")}},
		"delegate is inactive": {
			dir:       directory(func(_ map[string]*org.Unit, p map[string]*org.Employee) { p["fin"].Active = false }),
			approvers: []string{"lead"}, delegates: map[string]string{"lead": "fin"}, want: []Assignment{own("lead")},
		},
		"one hop only": {approvers: []string{"lead"}, delegates: map[string]string{"lead": "fin", "fin": "ceo"}, want: []Assignment{stands("fin", "lead")}},
		"any: delegate already approves": {
			mode: ModeAny, approvers: []string{"lead", "dir"}, delegates: map[string]string{"lead": "dir"}, want: []Assignment{own("dir")},
		},
		"any: one delegate for two": {
			mode: ModeAny, approvers: []string{"lead", "dir"}, delegates: map[string]string{"lead": "fin", "dir": "fin"}, want: []Assignment{stands("fin", "lead")},
		},
		"any: delegate is away too": {
			mode: ModeAny, approvers: []string{"lead", "dir"}, delegates: map[string]string{"lead": "dir", "dir": "fin"},
			want: []Assignment{own("lead"), stands("fin", "dir")},
		},
		"any: delegating to each other": {
			mode: ModeAny, approvers: []string{"lead", "dir"}, delegates: map[string]string{"lead": "dir", "dir": "lead"},
			want: []Assignment{own("lead"), own("dir")},
		},
		"all: still two people when the delegate approves": {
			mode: ModeAll, approvers: []string{"lead", "dir"}, delegates: map[string]string{"lead": "dir"}, want: []Assignment{own("lead"), own("dir")},
		},
		"all: still two people with one delegate for both": {
			mode: ModeAll, approvers: []string{"lead", "dir"}, delegates: map[string]string{"lead": "fin", "dir": "fin"},
			want: []Assignment{stands("fin", "lead"), own("dir")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			if tc.dir == nil {
				tc.dir = directory()
			}
			assert.Equal(t, tc.want, Assign(tc.dir, tc.mode, tc.approvers, tc.delegates, "staff"))
		})
	}
}
