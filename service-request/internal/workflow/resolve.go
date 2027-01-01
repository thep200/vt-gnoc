package workflow

import (
	"slices"

	"service-request/internal/org"
)

// Subject is the request an approver is looked up for.
type Subject struct {
	RequesterID string
	UnitID      string
	// FallbackID approves when the rules find nobody.
	FallbackID string
}

// Resolve returns the approvers of a step, or none when the step is blocked.
// The requester never qualifies. In ALL mode every rule has to find someone:
// losing one of the required approvals must not go unnoticed.
func Resolve(dir *org.Directory, mode string, rules []Rule, sub Subject) []string {
	fallback := ""
	if sub.FallbackID != sub.RequesterID && dir.IsActive(sub.FallbackID) {
		fallback = sub.FallbackID
	}

	var approvers []string
	add := func(ids ...string) {
		for _, id := range ids {
			if !slices.Contains(approvers, id) {
				approvers = append(approvers, id)
			}
		}
	}
	for _, r := range rules {
		found := candidates(dir, r, sub)
		if len(found) == 0 && mode == ModeAll {
			if fallback == "" {
				return nil
			}
			found = []string{fallback}
		}
		add(found...)
	}
	if len(approvers) == 0 && fallback != "" {
		add(fallback)
	}
	return approvers
}

func candidates(dir *org.Directory, r Rule, sub Subject) []string {
	var ids []string
	switch r.Type {
	case RuleSuperior:
		level := 0
		if r.LevelOffset != nil {
			level = *r.LevelOffset
		}
		if chain := superiors(dir, sub); level >= 0 && level < len(chain) {
			ids = []string{chain[level]}
		}
	case RuleSuperiorAtType:
		for _, u := range dir.Chain(sub.UnitID) {
			if head := dir.Head(u.ID); u.Type == r.UnitType && head != "" && head != sub.RequesterID {
				ids = []string{head}
				break
			}
		}
	case RuleUnitHead:
		ids = []string{dir.Head(r.UnitID)}
	case RuleUser:
		ids = []string{r.UserID}
	case RuleRole:
		role, _ := dir.Role(r.RoleID)
		ids = slices.Clone(role.UserIDs)
	}
	return slices.DeleteFunc(ids, func(id string) bool {
		return id == sub.RequesterID || !dir.IsActive(id)
	})
}

// superiors lists the heads above the requester, closest first. Someone heading
// both a unit and the one above it counts once.
func superiors(dir *org.Directory, sub Subject) []string {
	var out []string
	for _, u := range dir.Chain(sub.UnitID) {
		head := dir.Head(u.ID)
		if head == "" || head == sub.RequesterID {
			continue
		}
		if len(out) == 0 || out[len(out)-1] != head {
			out = append(out, head)
		}
	}
	return out
}
