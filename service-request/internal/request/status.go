// Package request runs a service request from draft to closure.
package request

import "slices"

type Status = string

const (
	StatusDraft      Status = "draft"
	StatusPending    Status = "pending_approval"
	StatusReturned   Status = "returned"
	StatusRejected   Status = "rejected"
	StatusApproved   Status = "approved"
	StatusInProgress Status = "in_progress"
	StatusResolved   Status = "resolved"
	StatusClosed     Status = "closed"
	StatusCancelled  Status = "cancelled"
)

var allStatuses = []Status{
	StatusDraft, StatusPending, StatusReturned, StatusRejected, StatusApproved,
	StatusInProgress, StatusResolved, StatusClosed, StatusCancelled,
}

// handlingStatuses are the ones the handling unit sees.
var handlingStatuses = []Status{StatusApproved, StatusInProgress, StatusResolved, StatusClosed}

type action string

const (
	actEdit     action = "edit"
	actSubmit   action = "submit"
	actCancel   action = "cancel"
	actDecide   action = "decide" // the request stays pending until its last step
	actApprove  action = "approve_last"
	actReject   action = "reject"
	actReturn   action = "return"
	actReassign action = "reassign"
	actClaim    action = "claim"
	actAssign   action = "assign"
	actRelease  action = "release"
	actResolve  action = "resolve"
	actConfirm  action = "confirm"
	actReopen   action = "reopen"
)

var transitions = map[action]map[Status]Status{
	actEdit:     {StatusDraft: StatusDraft, StatusReturned: StatusReturned},
	actSubmit:   {StatusDraft: StatusPending, StatusReturned: StatusPending},
	actCancel:   {StatusDraft: StatusCancelled, StatusPending: StatusCancelled, StatusReturned: StatusCancelled},
	actDecide:   {StatusPending: StatusPending},
	actApprove:  {StatusPending: StatusApproved},
	actReject:   {StatusPending: StatusRejected},
	actReturn:   {StatusPending: StatusReturned},
	actReassign: {StatusPending: StatusPending},
	actClaim:    {StatusApproved: StatusInProgress},
	actAssign:   {StatusApproved: StatusInProgress, StatusInProgress: StatusInProgress},
	actRelease:  {StatusInProgress: StatusApproved},
	actResolve:  {StatusInProgress: StatusResolved},
	actConfirm:  {StatusResolved: StatusClosed},
	actReopen:   {StatusResolved: StatusInProgress},
}

func next(from Status, a action) (Status, bool) {
	to, ok := transitions[a][from]
	return to, ok
}

func isStatus(s string) bool { return slices.Contains(allStatuses, s) }
