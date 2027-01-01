// Package workflow defines approval steps and decides who approves them.
package workflow

import (
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"service-request/internal/apperr"
	"service-request/internal/form"
	"service-request/internal/org"
)

const (
	ModeAny = "ANY"
	ModeAll = "ALL"

	RuleSuperior       = "SUPERIOR"
	RuleSuperiorAtType = "SUPERIOR_AT_TYPE"
	RuleUnitHead       = "UNIT_HEAD"
	RuleUser           = "USER"
	RuleRole           = "ROLE"

	maxSteps       = 20
	maxRules       = 20
	maxLevelOffset = 10
	maxSLAHours    = 90 * 24
)

type Rule struct {
	Type        string `json:"type"`
	LevelOffset *int   `json:"level_offset,omitempty"`
	UnitType    string `json:"unit_type,omitempty"`
	UnitID      string `json:"unit_id,omitempty"`
	UserID      string `json:"user_id,omitempty"`
	// UserName is filled in for display only, never stored.
	UserName string `json:"user_name,omitempty"`
	RoleID   string `json:"role_id,omitempty"`
}

type Condition struct {
	Field string `json:"field"`
	Op    string `json:"op"`
	Value any    `json:"value"`
}

type Step struct {
	Name      string     `json:"name"`
	Mode      string     `json:"mode"`
	Condition *Condition `json:"condition"`
	Rules     []Rule     `json:"rules"`
	// SLAHours is the time to decide, in calendar hours; nil means no deadline.
	SLAHours *int32 `json:"sla_hours"`
}

// DefaultSteps is the workflow of a new service type: the head of the requester's unit approves.
func DefaultSteps() []Step {
	level := 0
	return []Step{{
		Name: "Trưởng đơn vị duyệt", Mode: ModeAny,
		Rules: []Rule{{Type: RuleSuperior, LevelOffset: &level}},
	}}
}

// Validate checks steps against the form and the organisation, and drops parameters a rule does not use.
func Validate(steps []Step, fields []form.Field, dir *org.Directory) ([]Step, error) {
	if len(steps) == 0 {
		return nil, apperr.Invalid("Luồng phê duyệt cần ít nhất một bước")
	}
	if len(steps) > maxSteps {
		return nil, apperr.Invalid("Luồng phê duyệt có tối đa %d bước", maxSteps)
	}
	out := make([]Step, 0, len(steps))
	unconditional := false
	for i, s := range steps {
		s.Name = strings.TrimSpace(s.Name)
		if s.Name == "" || utf8.RuneCountInString(s.Name) > 200 {
			return nil, apperr.Invalid("Bước %d: tên dài từ 1 đến 200 ký tự", i+1)
		}
		if s.Mode != ModeAny && s.Mode != ModeAll {
			return nil, apperr.Invalid("Bước %d: chế độ phải là ANY hoặc ALL", i+1)
		}
		if s.Condition == nil {
			unconditional = true
		} else if err := ValidateCondition(s.Condition, fields); err != nil {
			return nil, apperr.Invalid("Bước %d: %s", i+1, err)
		}
		if s.SLAHours != nil && (*s.SLAHours < 1 || *s.SLAHours > maxSLAHours) {
			return nil, apperr.Invalid("Bước %d: thời hạn phải từ 1 đến %d giờ", i+1, maxSLAHours)
		}
		if len(s.Rules) == 0 || len(s.Rules) > maxRules {
			return nil, apperr.Invalid("Bước %d: cần từ 1 đến %d quy tắc chọn người duyệt", i+1, maxRules)
		}
		rules := make([]Rule, 0, len(s.Rules))
		for _, r := range s.Rules {
			clean, err := validateRule(r, dir)
			if err != nil {
				return nil, apperr.Invalid("Bước %d: %s", i+1, err)
			}
			rules = append(rules, clean)
		}
		s.Rules = rules
		out = append(out, s)
	}
	// Otherwise some form data would skip every step and approve itself.
	if !unconditional {
		return nil, apperr.Invalid("Cần ít nhất một bước không có điều kiện")
	}
	return out, nil
}

func validateRule(r Rule, dir *org.Directory) (Rule, error) {
	switch r.Type {
	case RuleSuperior:
		level := 0
		if r.LevelOffset != nil {
			level = *r.LevelOffset
		}
		if level < 0 || level > maxLevelOffset {
			return r, apperr.Invalid("cấp trên thứ N phải từ 0 đến %d", maxLevelOffset)
		}
		return Rule{Type: r.Type, LevelOffset: &level}, nil
	case RuleSuperiorAtType:
		if !slices.Contains(org.UnitTypes, r.UnitType) {
			return r, apperr.Invalid("loại đơn vị %q không hợp lệ", r.UnitType)
		}
		return Rule{Type: r.Type, UnitType: r.UnitType}, nil
	case RuleUnitHead:
		if u, ok := dir.Unit(r.UnitID); !ok || !u.Active {
			return r, apperr.Invalid("đơn vị của quy tắc không tồn tại")
		}
		return Rule{Type: r.Type, UnitID: r.UnitID}, nil
	case RuleUser:
		if !dir.IsActive(r.UserID) {
			return r, apperr.Invalid("người duyệt không tồn tại hoặc đã ngừng")
		}
		return Rule{Type: r.Type, UserID: r.UserID}, nil
	case RuleRole:
		if _, ok := dir.Role(r.RoleID); !ok {
			return r, apperr.Invalid("vai trò không tồn tại")
		}
		return Rule{Type: r.Type, RoleID: r.RoleID}, nil
	}
	return r, apperr.Invalid("loại quy tắc %q không hợp lệ", r.Type)
}

// ValidateCondition checks that the condition can be evaluated on the form; nil is valid.
func ValidateCondition(c *Condition, fields []form.Field) error {
	if c == nil {
		return nil
	}
	i := slices.IndexFunc(fields, func(f form.Field) bool { return f.Key == c.Field })
	if i < 0 {
		return apperr.Invalid("điều kiện dùng trường %q không có trong biểu mẫu", c.Field)
	}
	f := fields[i]
	ordered := false
	valid := false
	switch f.Type {
	case form.TypeNumber:
		_, valid = c.Value.(float64)
		ordered = true
	case form.TypeDate:
		s, ok := c.Value.(string)
		_, err := time.Parse(time.DateOnly, s)
		valid, ordered = ok && err == nil, true
	case form.TypeBoolean:
		_, valid = c.Value.(bool)
	case form.TypeSelect:
		s, ok := c.Value.(string)
		valid = ok && slices.Contains(f.Options, s)
	default:
		_, valid = c.Value.(string)
	}
	if !valid {
		return apperr.Invalid("giá trị so sánh không hợp với trường %q", f.Label)
	}
	switch c.Op {
	case "eq", "neq":
		return nil
	case "gt", "gte", "lt", "lte":
		if ordered {
			return nil
		}
	}
	return apperr.Invalid("phép so sánh %q không dùng được cho trường %q", c.Op, f.Label)
}

// Applies reports whether the step must run for this form data. When the field
// was left empty the step runs, so omitting a value never removes an approval;
// an absent checkbox counts as false.
func (s Step) Applies(data map[string]any) bool {
	c := s.Condition
	if c == nil {
		return true
	}
	actual, present := data[c.Field]
	if _, isBool := c.Value.(bool); isBool && !present {
		actual, present = false, true
	}
	if !present {
		return true
	}
	switch c.Op {
	case "eq":
		return actual == c.Value
	case "neq":
		return actual != c.Value
	}
	var cmp int
	switch want := c.Value.(type) {
	case float64:
		got, ok := actual.(float64)
		if !ok {
			return true
		}
		switch {
		case got < want:
			cmp = -1
		case got > want:
			cmp = 1
		}
	case string: // ISO dates sort as text
		got, ok := actual.(string)
		if !ok {
			return true
		}
		cmp = strings.Compare(got, want)
	default:
		return true
	}
	switch c.Op {
	case "gt":
		return cmp > 0
	case "gte":
		return cmp >= 0
	case "lt":
		return cmp < 0
	case "lte":
		return cmp <= 0
	}
	return true
}
