package request

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestTransitions(t *testing.T) {
	allowed := map[Status][]action{
		StatusDraft:      {actEdit, actSubmit, actCancel},
		StatusPending:    {actCancel, actDecide, actApprove, actReject, actReturn, actReassign},
		StatusReturned:   {actEdit, actSubmit, actCancel},
		StatusRejected:   {},
		StatusApproved:   {actClaim, actAssign},
		StatusInProgress: {actAssign, actRelease, actResolve},
		StatusResolved:   {actConfirm, actReopen},
		StatusClosed:     {},
		StatusCancelled:  {},
	}
	for _, from := range allStatuses {
		var got []action
		for a := range transitions {
			if to, ok := next(from, a); ok {
				got = append(got, a)
				assert.True(t, isStatus(to))
			}
		}
		assert.ElementsMatch(t, allowed[from], got, "from %s", from)
	}
}

func TestLifecycleTargets(t *testing.T) {
	status := StatusDraft
	for _, step := range []struct {
		a    action
		want Status
	}{
		{actSubmit, StatusPending}, {actReturn, StatusReturned}, {actSubmit, StatusPending}, {actApprove, StatusApproved},
		{actClaim, StatusInProgress}, {actRelease, StatusApproved}, {actClaim, StatusInProgress},
		{actResolve, StatusResolved}, {actReopen, StatusInProgress}, {actResolve, StatusResolved}, {actConfirm, StatusClosed},
	} {
		to, ok := next(status, step.a)
		assert.True(t, ok, "%s from %s", step.a, status)
		assert.Equal(t, step.want, to)
		status = to
	}
}
