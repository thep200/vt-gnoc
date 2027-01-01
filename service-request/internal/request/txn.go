package request

import (
	"context"
	"encoding/json"
	"slices"

	"service-request/gen/db"
	"service-request/internal/apperr"
	"service-request/internal/delegation"
	"service-request/internal/event"
	"service-request/internal/org"
	"service-request/internal/workflow"
)

// txn is one operation on one request inside a transaction.
type txn struct {
	ctx   context.Context
	q     *db.Queries
	dir   *org.Directory
	actor Actor // zero when the service itself acts, e.g. closing after the deadline
	req   db.Request
}

func (t *txn) save() error {
	r := t.req
	n, err := t.q.UpdateRequest(t.ctx, db.UpdateRequestParams{
		ID: r.ID, Version: r.Version, FormVersionID: r.FormVersionID, WorkflowID: r.WorkflowID,
		RequesterUnitID: r.RequesterUnitID, HandlingUnitID: r.HandlingUnitID, HandlerID: r.HandlerID,
		Title: r.Title, Reason: r.Reason, Priority: r.Priority, FormData: r.FormData, Status: r.Status, Round: r.Round,
		Resolution: r.Resolution, SubmittedAt: r.SubmittedAt, ApprovedAt: r.ApprovedAt, ResolvedAt: r.ResolvedAt,
	})
	if err != nil {
		return err
	}
	if n == 0 {
		return errStateChanged
	}
	t.req.Version++
	return nil
}

func (t *txn) setContent(c *content) {
	t.req.FormVersionID, t.req.FormData = c.formID, c.raw
	t.req.Title, t.req.Reason, t.req.Priority = c.title, c.reason, c.priority
}

// ---------- who may do what ----------

func (t *txn) isRequester() bool { return t.req.RequesterID == t.actor.ID }

func (t *txn) isHandler() bool { return deref(t.req.HandlerID) == t.actor.ID }

// worksInQueue reports whether the user belongs to the handling unit.
func (t *txn) worksInQueue(userID string) bool {
	return contains(t.dir.WorkUnits(userID), t.req.HandlingUnitID)
}

func (t *txn) managesQueue() bool {
	return t.actor.IsAdmin || t.dir.Head(t.req.HandlingUnitID) == t.actor.ID
}

func (t *txn) requireRequester() error {
	if !t.isRequester() {
		return apperr.Forbidden("Chỉ người yêu cầu được thao tác")
	}
	return nil
}

func (t *txn) requireViewer() error {
	if t.isRequester() || t.isHandler() {
		return nil
	}
	if t.req.Status != StatusDraft {
		if t.actor.IsAdmin {
			return nil
		}
		if slices.Contains(handlingStatuses, t.req.Status) && t.worksInQueue(t.actor.ID) {
			return nil
		}
		approver, err := t.q.HasTaskOnRequest(t.ctx, db.HasTaskOnRequestParams{RequestID: t.req.ID, UserID: t.actor.ID})
		if err != nil {
			return err
		}
		if approver {
			return nil
		}
	}
	return apperr.Forbidden("Bạn không có quyền xem yêu cầu này")
}

// ---------- approval steps ----------

func (t *txn) steps() ([]db.RequestStep, error) {
	return t.q.ListSteps(t.ctx, db.ListStepsParams{RequestID: t.req.ID, Round: t.req.Round})
}

// openStep returns the step waiting for a decision (active or blocked), if any.
func (t *txn) openStep() (*db.RequestStep, error) {
	steps, err := t.steps()
	if err != nil {
		return nil, err
	}
	for _, s := range steps {
		if s.Status == "active" || s.Status == "blocked" {
			return &s, nil
		}
	}
	return nil, nil
}

func (t *txn) pendingAssignees(stepID string) ([]string, error) {
	tasks, err := t.q.ListTasks(t.ctx, []string{stepID})
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, task := range tasks {
		if task.Status == "pending" {
			ids = append(ids, task.AssigneeID)
		}
	}
	return ids, nil
}

func (t *txn) setStep(id, status, reason string) error {
	return t.q.SetStepStatus(t.ctx, db.SetStepStatusParams{ID: id, Status: status, BlockReason: reason})
}

func (t *txn) closeStep(id, status string) error {
	if err := t.q.CancelPendingTasks(t.ctx, id); err != nil {
		return err
	}
	return t.setStep(id, status, "")
}

// activateNext opens the next waiting step, looking its approvers up now so that
// recent staff changes count. Without any step left the request is approved;
// without any approver the step is blocked until an administrator steps in.
func (t *txn) activateNext() error {
	steps, err := t.steps()
	if err != nil {
		return err
	}
	i := slices.IndexFunc(steps, func(s db.RequestStep) bool { return s.Status == "waiting" })
	if i < 0 {
		return t.complete()
	}
	step := steps[i]

	var rules []workflow.Rule
	if err := json.Unmarshal(step.Rules, &rules); err != nil {
		return err
	}
	st, err := t.q.GetServiceType(t.ctx, t.req.ServiceTypeID)
	if err != nil {
		return err
	}
	approvers := workflow.Resolve(t.dir, step.Mode, rules, workflow.Subject{
		RequesterID: t.req.RequesterID, UnitID: deref(t.req.RequesterUnitID), FallbackID: deref(st.FallbackUserID),
	})
	if len(approvers) == 0 {
		reason := "Không tìm được người duyệt cho bước " + step.Name
		if err := t.setStep(step.ID, "blocked", reason); err != nil {
			return err
		}
		if err := t.systemEvent("step_blocked", reason); err != nil {
			return err
		}
		return t.notify("request.step_blocked", t.administrators(), reason)
	}
	delegates, err := delegation.Active(t.ctx, t.q)
	if err != nil {
		return err
	}
	assignments := workflow.Assign(t.dir, step.Mode, approvers, delegates, t.req.RequesterID)
	for _, a := range assignments {
		if a.ForID == "" {
			continue
		}
		if err := t.systemEvent("delegated", "Bước "+step.Name+": "+t.standIn(a)); err != nil {
			return err
		}
	}
	return t.assignStep(step.ID, assignments)
}

// standIn says who approves for whom.
func (t *txn) standIn(a workflow.Assignment) string {
	return t.dir.Name(a.UserID) + " duyệt thay " + t.dir.Name(a.ForID)
}

func (t *txn) assignStep(stepID string, assignments []workflow.Assignment) error {
	var own []string
	for _, a := range assignments {
		n, err := t.q.UpsertTask(t.ctx, db.UpsertTaskParams{
			ID: newID(), StepID: stepID, AssigneeID: a.UserID, DelegatedFromID: optional(a.ForID),
		})
		if err != nil {
			return err
		}
		if n == 0 {
			return apperr.Invalid("%s đã có quyết định ở bước này", t.dir.Name(a.UserID))
		}
		if a.ForID == "" {
			own = append(own, a.UserID)
		}
	}
	if err := t.setStep(stepID, "active", ""); err != nil {
		return err
	}
	if len(own) > 0 {
		if err := t.notify("request.approval_needed", own, ""); err != nil {
			return err
		}
	}
	for _, a := range assignments {
		if a.ForID == "" {
			continue
		}
		if err := t.notify("request.approval_needed", []string{a.UserID}, t.standIn(a)); err != nil {
			return err
		}
	}
	return nil
}

// administrators returns the members of the roles that administer service requests.
func (t *txn) administrators() []string {
	var ids []string
	for _, roleID := range []string{"sr_admin", "super_admin"} {
		role, _ := t.dir.Role(roleID)
		for _, id := range role.UserIDs {
			if t.dir.IsActive(id) && !slices.Contains(ids, id) {
				ids = append(ids, id)
			}
		}
	}
	return ids
}

// ---------- history and events ----------

func (t *txn) event(action, comment string) error {
	return t.q.InsertEvent(t.ctx, db.InsertEventParams{
		RequestID: t.req.ID, ActorID: optional(t.actor.ID), Action: action, Comment: comment,
	})
}

func (t *txn) systemEvent(action, comment string) error {
	return t.q.InsertEvent(t.ctx, db.InsertEventParams{RequestID: t.req.ID, Action: action, Comment: comment})
}

// notify writes the event in the same transaction; the worker publishes it.
func (t *txn) notify(kind string, recipients []string, comment string) error {
	if recipients == nil {
		recipients = []string{}
	}
	e := event.Event{
		ID: newID(), Type: kind, RequestID: t.req.ID, Code: t.req.Code, Title: t.req.Title, Status: t.req.Status,
		ActorID: t.actor.ID, Recipients: recipients, Comment: comment,
	}
	payload, err := e.Encode()
	if err != nil {
		return err
	}
	return t.q.InsertOutbox(t.ctx, db.InsertOutboxParams{ID: e.ID, Topic: event.Topic, MessageKey: t.req.ID, Payload: payload})
}
