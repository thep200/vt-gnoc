package request

import (
	"context"
	"time"

	"service-request/gen/db"
	"service-request/internal/apperr"
	"service-request/internal/database"
	"service-request/internal/org"
	"service-request/internal/workflow"
)

func (s *Service) Approve(ctx context.Context, actor Actor, taskID, comment string) (*Detail, error) {
	comment, err := optionalText(comment, "Ý kiến")
	if err != nil {
		return nil, err
	}
	return s.decide(ctx, actor, taskID, "approved", comment, func(t *txn, step db.RequestStep) error {
		if err := t.event("approved", comment); err != nil {
			return err
		}
		if step.Mode == workflow.ModeAll {
			left, err := t.pendingAssignees(step.ID)
			if err != nil || len(left) > 0 {
				return err
			}
		}
		if err := t.closeStep(step.ID, "approved"); err != nil {
			return err
		}
		return t.activateNext()
	})
}

func (s *Service) Reject(ctx context.Context, actor Actor, taskID, comment string) (*Detail, error) {
	comment, err := requiredText(comment, "Lý do từ chối")
	if err != nil {
		return nil, err
	}
	return s.decide(ctx, actor, taskID, "rejected", comment, func(t *txn, step db.RequestStep) error {
		return t.refuse(step.ID, actReject, "rejected", comment)
	})
}

func (s *Service) Return(ctx context.Context, actor Actor, taskID, comment string) (*Detail, error) {
	comment, err := requiredText(comment, "Nội dung cần bổ sung")
	if err != nil {
		return nil, err
	}
	return s.decide(ctx, actor, taskID, "returned", comment, func(t *txn, step db.RequestStep) error {
		return t.refuse(step.ID, actReturn, "returned", comment)
	})
}

func (t *txn) refuse(stepID string, a action, outcome, comment string) error {
	if err := t.closeStep(stepID, outcome); err != nil {
		return err
	}
	t.req.Status, _ = next(t.req.Status, a)
	if err := t.event(outcome, comment); err != nil {
		return err
	}
	return t.notify("request."+outcome, []string{t.req.RequesterID}, comment)
}

// decide records the assignee's decision on a pending task, then runs fn.
func (s *Service) decide(ctx context.Context, actor Actor, taskID, outcome, comment string, fn func(*txn, db.RequestStep) error) (*Detail, error) {
	found, err := s.db.GetTaskWithRequest(ctx, taskID)
	if database.IsNotFound(err) {
		return nil, apperr.NotFound("lượt duyệt")
	}
	if err != nil {
		return nil, err
	}
	// The assignee of a task never changes, so this holds before the lock too.
	if found.AssigneeID != actor.ID {
		return nil, apperr.Forbidden("Lượt duyệt này không phải của bạn")
	}
	return s.change(ctx, actor, found.RequestID, actDecide, func(t *txn) error {
		if t.isRequester() {
			return apperr.Forbidden("Không được tự duyệt yêu cầu của mình")
		}
		step, err := t.openStep()
		if err != nil {
			return err
		}
		if step == nil || step.ID != found.StepID || step.Status != "active" {
			return errStateChanged
		}
		n, err := t.q.ActOnTask(ctx, db.ActOnTaskParams{ID: taskID, Status: outcome, Comment: comment})
		if err != nil {
			return err
		}
		if n == 0 {
			return errStateChanged
		}
		return fn(t, *step)
	})
}

// complete runs once every step is approved.
func (t *txn) complete() error {
	now := time.Now()
	t.req.Status, _ = next(t.req.Status, actApprove)
	t.req.ApprovedAt = &now
	if err := t.systemEvent("approval_completed", ""); err != nil {
		return err
	}
	recipients := []string{t.req.RequesterID}
	if head := t.dir.Head(t.req.HandlingUnitID); head != "" && head != t.req.RequesterID {
		recipients = append(recipients, head)
	}
	return t.notify("request.approved", recipients, "")
}

type PendingApproval struct {
	TaskID      string     `json:"task_id"`
	Request     Summary    `json:"request"`
	StepNo      int32      `json:"step_no"`
	TotalSteps  int32      `json:"total_steps"`
	ActivatedAt *time.Time `json:"activated_at"`
	// DelegatedFrom is the approver the actor stands in for.
	DelegatedFrom *org.Person `json:"delegated_from"`
}

// PendingApprovals lists what waits for the actor, oldest first.
func (s *Service) PendingApprovals(ctx context.Context, actor Actor) ([]PendingApproval, error) {
	rows, err := s.db.ListPendingApprovals(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.RequestID)
	}
	summaries, err := s.summariesByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	dir, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]PendingApproval, 0, len(rows))
	for _, r := range rows {
		if sum, ok := summaries[r.RequestID]; ok {
			out = append(out, PendingApproval{
				TaskID: r.TaskID, Request: sum, StepNo: r.StepNo, TotalSteps: r.TotalSteps, ActivatedAt: r.ActivatedAt,
				DelegatedFrom: dir.PersonOrNil(r.DelegatedFromID),
			})
		}
	}
	return out, nil
}

type BlockedRequest struct {
	Request Summary `json:"request"`
	StepNo  int32   `json:"step_no"`
	Reason  string  `json:"reason"`
}

func (s *Service) Blocked(ctx context.Context, actor Actor) ([]BlockedRequest, error) {
	if !actor.IsAdmin {
		return nil, errNotAdmin
	}
	rows, err := s.db.ListBlocked(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, r.RequestID)
	}
	summaries, err := s.summariesByID(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]BlockedRequest, 0, len(rows))
	for _, r := range rows {
		if sum, ok := summaries[r.RequestID]; ok {
			out = append(out, BlockedRequest{Request: sum, StepNo: r.StepNo, Reason: r.BlockReason})
		}
	}
	return out, nil
}

// Reassign hands the open step to someone else. Decisions already made stay;
// everyone still pending on the step is replaced.
func (s *Service) Reassign(ctx context.Context, actor Actor, id, assigneeID string) (*Detail, error) {
	if !actor.IsAdmin {
		return nil, errNotAdmin
	}
	return s.change(ctx, actor, id, actReassign, func(t *txn) error {
		if assigneeID == t.req.RequesterID {
			return apperr.Invalid("Người yêu cầu không được duyệt yêu cầu của chính mình")
		}
		if !t.dir.IsActive(assigneeID) {
			return apperr.Invalid("Người duyệt không tồn tại hoặc đã ngừng")
		}
		step, err := t.openStep()
		if err != nil {
			return err
		}
		if step == nil {
			return errStateChanged
		}
		if err := t.q.CancelPendingTasks(ctx, step.ID); err != nil {
			return err
		}
		if err := t.event("reassigned", "Bước "+step.Name+": "+t.dir.Name(assigneeID)); err != nil {
			return err
		}
		// The administrator picked this person, so their delegation does not apply.
		return t.assignStep(step.ID, []workflow.Assignment{{UserID: assigneeID}})
	})
}

var errNotAdmin = apperr.Forbidden("Cần quyền quản trị yêu cầu dịch vụ")

func (s *Service) directory(ctx context.Context) (*org.Directory, error) {
	return org.Load(ctx, s.db.Queries)
}
