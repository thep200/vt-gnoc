package workflow

import (
	"testing"

	"service-request/internal/form"
	"service-request/internal/org"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// company (ceo) > center (dir) > bu (lead: staff works here); finance (fin); empty has no head.
func directory(edit ...func(units map[string]*org.Unit, people map[string]*org.Employee)) *org.Directory {
	units := map[string]*org.Unit{
		"company": {ID: "company", Type: "COMPANY", HeadUserID: "ceo"},
		"center":  {ID: "center", ParentID: "company", Type: "CENTER", HeadUserID: "dir"},
		"bu":      {ID: "bu", ParentID: "center", Type: "TEAM", HeadUserID: "lead"},
		"finance": {ID: "finance", ParentID: "company", Type: "DEPARTMENT", HeadUserID: "fin"},
		"empty":   {ID: "empty", Type: "DEPARTMENT"},
	}
	people := map[string]*org.Employee{
		"ceo": {UnitID: "company"}, "dir": {UnitID: "center"}, "lead": {UnitID: "bu"},
		"staff": {UnitID: "bu"}, "fin": {UnitID: "finance"}, "lonely": {UnitID: "empty"},
	}
	for _, u := range units {
		u.Active = true
	}
	for id, p := range people {
		p.UserID, p.Active = id, true
	}
	for _, e := range edit {
		e(units, people)
	}
	var us []org.Unit
	for _, u := range units {
		us = append(us, *u)
	}
	var ps []org.Employee
	for _, p := range people {
		ps = append(ps, *p)
	}
	return org.New(us, ps, []org.Role{{ID: "sec", UserIDs: []string{"staff", "fin"}}, {ID: "nobody"}})
}

func superior(level int) Rule { return Rule{Type: RuleSuperior, LevelOffset: &level} }

func TestResolve(t *testing.T) {
	staff := Subject{RequesterID: "staff", UnitID: "bu"}
	for name, tc := range map[string]struct {
		dir   *org.Directory
		mode  string
		rules []Rule
		sub   Subject
		want  []string
	}{
		"nearest head":                 {rules: []Rule{superior(0)}, sub: staff, want: []string{"lead"}},
		"second superior":              {rules: []Rule{superior(1)}, sub: staff, want: []string{"dir"}},
		"beyond the root":              {rules: []Rule{superior(3)}, sub: staff},
		"head asks, goes up":           {rules: []Rule{superior(0)}, sub: Subject{RequesterID: "lead", UnitID: "bu"}, want: []string{"dir"}},
		"top of the tree is blocked":   {rules: []Rule{superior(0)}, sub: Subject{RequesterID: "ceo", UnitID: "company"}},
		"top of the tree, fallback":    {rules: []Rule{superior(0)}, sub: Subject{RequesterID: "ceo", UnitID: "company", FallbackID: "fin"}, want: []string{"fin"}},
		"fallback is the requester":    {rules: []Rule{superior(0)}, sub: Subject{RequesterID: "ceo", UnitID: "company", FallbackID: "ceo"}},
		"unit without head":            {rules: []Rule{superior(0)}, sub: Subject{RequesterID: "lonely", UnitID: "empty"}},
		"requester without unit":       {rules: []Rule{superior(0)}, sub: Subject{RequesterID: "staff"}},
		"superior at type":             {rules: []Rule{{Type: RuleSuperiorAtType, UnitType: "CENTER"}}, sub: staff, want: []string{"dir"}},
		"superior at type, own unit":   {rules: []Rule{{Type: RuleSuperiorAtType, UnitType: "CENTER"}}, sub: Subject{RequesterID: "dir", UnitID: "center"}},
		"unit head":                    {rules: []Rule{{Type: RuleUnitHead, UnitID: "finance"}}, sub: staff, want: []string{"fin"}},
		"unit head is the requester":   {rules: []Rule{{Type: RuleUnitHead, UnitID: "finance"}}, sub: Subject{RequesterID: "fin", UnitID: "finance"}},
		"user is the requester":        {rules: []Rule{{Type: RuleUser, UserID: "staff"}}, sub: staff},
		"role without the requester":   {rules: []Rule{{Type: RuleRole, RoleID: "sec"}}, sub: staff, want: []string{"fin"}},
		"empty role":                   {rules: []Rule{{Type: RuleRole, RoleID: "nobody"}}, sub: staff},
		"union without duplicates":     {rules: []Rule{{Type: RuleUser, UserID: "fin"}, {Type: RuleRole, RoleID: "sec"}, superior(0)}, sub: staff, want: []string{"fin", "lead"}},
		"any tolerates an empty rule":  {rules: []Rule{superior(9), superior(0)}, sub: staff, want: []string{"lead"}},
		"all blocks on an empty rule":  {mode: ModeAll, rules: []Rule{superior(9), superior(0)}, sub: staff},
		"all fills in with a fallback": {mode: ModeAll, rules: []Rule{superior(9), superior(0)}, sub: Subject{RequesterID: "staff", UnitID: "bu", FallbackID: "fin"}, want: []string{"fin", "lead"}},
		"inactive head is passed over": {
			dir:   directory(func(_ map[string]*org.Unit, p map[string]*org.Employee) { p["lead"].Active = false }),
			rules: []Rule{superior(0)}, sub: staff, want: []string{"dir"},
		},
		"same head twice counts once": {
			dir:   directory(func(u map[string]*org.Unit, _ map[string]*org.Employee) { u["center"].HeadUserID = "lead" }),
			rules: []Rule{superior(1)}, sub: staff, want: []string{"ceo"},
		},
		"cycle in the data ends": {
			dir:   directory(func(u map[string]*org.Unit, _ map[string]*org.Employee) { u["company"].ParentID = "bu" }),
			rules: []Rule{superior(0)}, sub: staff, want: []string{"lead"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir, mode := tc.dir, tc.mode
			if dir == nil {
				dir = directory()
			}
			if mode == "" {
				mode = ModeAny
			}
			got := Resolve(dir, mode, tc.rules, tc.sub)
			assert.ElementsMatch(t, tc.want, got)
			assert.NotContains(t, got, tc.sub.RequesterID)
		})
	}
}

func TestApplies(t *testing.T) {
	for name, tc := range map[string]struct {
		cond *Condition
		data map[string]any
		want bool
	}{
		"no condition":            {nil, nil, true},
		"gt true":                 {&Condition{"qty", "gt", 10.0}, map[string]any{"qty": 11.0}, true},
		"gt boundary":             {&Condition{"qty", "gt", 10.0}, map[string]any{"qty": 10.0}, false},
		"gte boundary":            {&Condition{"qty", "gte", 10.0}, map[string]any{"qty": 10.0}, true},
		"lt":                      {&Condition{"qty", "lt", 10.0}, map[string]any{"qty": 10.0}, false},
		"lte":                     {&Condition{"qty", "lte", 10.0}, map[string]any{"qty": 10.0}, true},
		"eq text":                 {&Condition{"size", "eq", "M"}, map[string]any{"size": "M"}, true},
		"neq text":                {&Condition{"size", "neq", "M"}, map[string]any{"size": "M"}, false},
		"date after":              {&Condition{"due", "gt", "2027-01-31"}, map[string]any{"due": "2027-02-01"}, true},
		"missing number runs":     {&Condition{"qty", "gt", 10.0}, map[string]any{}, true},
		"missing checkbox":        {&Condition{"vip", "eq", true}, map[string]any{}, false},
		"missing checkbox, false": {&Condition{"vip", "eq", false}, map[string]any{}, true},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, Step{Condition: tc.cond}.Applies(tc.data))
		})
	}
}

func TestValidate(t *testing.T) {
	fields := []form.Field{
		{Key: "qty", Label: "SL", Type: form.TypeNumber},
		{Key: "size", Label: "Cỡ", Type: form.TypeSelect, Options: []string{"S"}},
	}
	step := func(edit func(*Step)) []Step {
		s := DefaultSteps()[0]
		edit(&s)
		return []Step{DefaultSteps()[0], s}
	}
	_, err := Validate(step(func(s *Step) { s.Condition = &Condition{"qty", "gt", 10.0} }), fields, directory())
	require.NoError(t, err)
	hours := int32(maxSLAHours)
	kept, err := Validate(step(func(s *Step) { s.SLAHours = &hours }), fields, directory())
	require.NoError(t, err)
	assert.Equal(t, &hours, kept[1].SLAHours)

	for name, steps := range map[string][]Step{
		"no steps":          {},
		"only conditional":  step(func(s *Step) { s.Condition = &Condition{"qty", "gt", 10.0} })[1:],
		"unknown field":     step(func(s *Step) { s.Condition = &Condition{"x", "gt", 10.0} }),
		"wrong value type":  step(func(s *Step) { s.Condition = &Condition{"qty", "gt", "10"} }),
		"order on select":   step(func(s *Step) { s.Condition = &Condition{"size", "gt", "S"} }),
		"unknown option":    step(func(s *Step) { s.Condition = &Condition{"size", "eq", "XL"} }),
		"no rules":          step(func(s *Step) { s.Rules = nil }),
		"bad mode":          step(func(s *Step) { s.Mode = "ONE" }),
		"unknown user":      step(func(s *Step) { s.Rules = []Rule{{Type: RuleUser, UserID: "ghost"}} }),
		"unknown unit":      step(func(s *Step) { s.Rules = []Rule{{Type: RuleUnitHead, UnitID: "ghost"}} }),
		"unknown role":      step(func(s *Step) { s.Rules = []Rule{{Type: RuleRole, RoleID: "ghost"}} }),
		"bad unit type":     step(func(s *Step) { s.Rules = []Rule{{Type: RuleSuperiorAtType, UnitType: "X"}} }),
		"negative level":    step(func(s *Step) { s.Rules = []Rule{superior(-1)} }),
		"unknown rule":      step(func(s *Step) { s.Rules = []Rule{{Type: "X"}} }),
		"no time to decide": step(func(s *Step) { s.SLAHours = new(int32) }),
		"deadline too far":  step(func(s *Step) { hours := int32(maxSLAHours + 1); s.SLAHours = &hours }),
	} {
		t.Run(name, func(t *testing.T) {
			_, err := Validate(steps, fields, directory())
			assert.Error(t, err)
		})
	}
}
