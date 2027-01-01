package workflow

import (
	"slices"

	"service-request/internal/org"
)

// Assignment is one approval to ask for.
type Assignment struct {
	UserID string
	// ForID is the approver UserID stands in for, or "" when they approve in their own name.
	ForID string
}

// Assign applies the delegations in force (delegator to delegate) to the approvers of a step.
//
// Only one hop is followed: nobody passes on a power they were lent. The approver
// keeps the task when the delegate may not take it, that is when the delegate is the
// requester, is inactive, or in ALL mode already decides on the step: one person must
// not give two of the required approvals.
func Assign(dir *org.Directory, mode string, approvers []string, delegates map[string]string, requesterID string) []Assignment {
	var out []Assignment
	taken := func(id string) bool {
		return slices.Contains(approvers, id) ||
			slices.ContainsFunc(out, func(a Assignment) bool { return a.UserID == id })
	}
	for _, id := range approvers {
		to := delegates[id]
		switch {
		case to == "" || to == requesterID || !dir.IsActive(to):
			out = append(out, Assignment{UserID: id})
		case !taken(to):
			out = append(out, Assignment{UserID: to, ForID: id})
		case mode == ModeAll:
			out = append(out, Assignment{UserID: id})
		case delegates[to] != "" && slices.Contains(approvers, to):
			// The delegate is an approver who is away too, so their own task may go elsewhere.
			out = append(out, Assignment{UserID: id})
		}
	}
	return out
}
