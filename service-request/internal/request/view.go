package request

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"time"

	"service-request/gen/db"
	"service-request/internal/apperr"
	"service-request/internal/catalog"
	"service-request/internal/form"
	"service-request/internal/org"
)

type Summary struct {
	ID          string      `json:"id"`
	Code        string      `json:"code"`
	Title       string      `json:"title"`
	Status      Status      `json:"status"`
	Priority    string      `json:"priority"`
	ServiceType org.Ref     `json:"service_type"`
	Requester   org.Person  `json:"requester"`
	Handler     *org.Person `json:"handler"`
	WaitingOn   string      `json:"waiting_on"`
	CreatedAt   time.Time   `json:"created_at"`
	SubmittedAt *time.Time  `json:"submitted_at"`
	ApprovedAt  *time.Time  `json:"approved_at"`
	// DueAt and Overdue concern the approval step waiting for a decision.
	DueAt   *time.Time `json:"due_at"`
	Overdue bool       `json:"overdue"`
}

type Step struct {
	StepNo int32  `json:"step_no"`
	Name   string `json:"name"`
	Mode   string `json:"mode"`
	Status string `json:"status"`
	// DueAt is nil without a deadline and until the step is active.
	DueAt   *time.Time `json:"due_at"`
	Overdue bool       `json:"overdue"`
	Tasks   []Task     `json:"tasks"`
}

type Task struct {
	ID       string     `json:"id"`
	Assignee org.Person `json:"assignee"`
	Status   string     `json:"status"`
	Comment  string     `json:"comment"`
	ActedAt  *time.Time `json:"acted_at"`
	// DelegatedFrom is the approver the assignee stands in for.
	DelegatedFrom *org.Person `json:"delegated_from"`
}

type Event struct {
	At      time.Time `json:"at"`
	Actor   string    `json:"actor"`
	Action  string    `json:"action"`
	Comment string    `json:"comment"`
}

type Comment struct {
	At     time.Time  `json:"at"`
	Author org.Person `json:"author"`
	Body   string     `json:"body"`
}

type Can struct {
	Edit          bool    `json:"edit"`
	Submit        bool    `json:"submit"`
	Cancel        bool    `json:"cancel"`
	Claim         bool    `json:"claim"`
	Assign        bool    `json:"assign"`
	Release       bool    `json:"release"`
	Resolve       bool    `json:"resolve"`
	Confirm       bool    `json:"confirm"`
	ApproveTaskID *string `json:"approve_task_id"`
}

type Detail struct {
	Summary
	Reason     string          `json:"reason"`
	FormData   json.RawMessage `json:"form_data"`
	Fields     []form.Field    `json:"fields"`
	Round      int32           `json:"round"`
	Steps      []Step          `json:"steps"`
	Events     []Event         `json:"events"`
	Comments   []Comment       `json:"comments"`
	Resolution string          `json:"resolution"`
	Can        Can             `json:"can"`
}

type StepPreview struct {
	StepNo    int        `json:"step_no"`
	Name      string     `json:"name"`
	Mode      string     `json:"mode"`
	Skipped   bool       `json:"skipped"`
	Blocked   bool       `json:"blocked"`
	Approvers []Approver `json:"approvers"`
}

type Approver struct {
	org.Person
	DelegatedFrom *org.Person `json:"delegated_from"`
}

func (t *txn) detail() (*Detail, error) {
	summaries, err := summarize(t.ctx, t.q, t.dir, []db.Request{t.req})
	if err != nil {
		return nil, err
	}
	out := &Detail{
		Summary: summaries[0], Reason: t.req.Reason, FormData: t.req.FormData, Round: t.req.Round, Resolution: t.req.Resolution,
		Steps: []Step{}, Events: []Event{}, Comments: []Comment{},
	}

	// What is still being written follows the current form, because submitting checks against that one.
	formRow, err := t.q.GetForm(t.ctx, t.req.FormVersionID)
	if _, editable := next(t.req.Status, actEdit); err == nil && editable {
		formRow, err = t.q.GetLatestForm(t.ctx, t.req.ServiceTypeID)
	}
	if err != nil {
		return nil, err
	}
	if out.Fields, err = catalog.DecodeFields(formRow.Fields); err != nil {
		return nil, err
	}

	steps, err := t.steps()
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(steps))
	for _, s := range steps {
		ids = append(ids, s.ID)
	}
	tasks, err := t.q.ListTasks(t.ctx, ids)
	if err != nil {
		return nil, err
	}
	for _, s := range steps {
		step := Step{StepNo: s.StepNo, Name: s.Name, Mode: s.Mode, Status: s.Status, DueAt: s.DueAt, Overdue: overdue(s), Tasks: []Task{}}
		for _, task := range tasks {
			if task.StepID != s.ID {
				continue
			}
			step.Tasks = append(step.Tasks, Task{
				ID: task.ID, Assignee: t.dir.Person(task.AssigneeID), Status: task.Status, Comment: task.Comment, ActedAt: task.ActedAt,
				DelegatedFrom: t.dir.PersonOrNil(task.DelegatedFromID),
			})
			if s.Status == "active" && task.Status == "pending" && task.AssigneeID == t.actor.ID &&
				!t.isRequester() && t.req.Status == StatusPending {
				out.Can.ApproveTaskID = &task.ID
			}
		}
		out.Steps = append(out.Steps, step)
	}

	events, err := t.q.ListEvents(t.ctx, t.req.ID)
	if err != nil {
		return nil, err
	}
	for _, e := range events {
		actor := "Hệ thống"
		if e.ActorID != nil {
			actor = t.dir.Name(*e.ActorID)
		}
		out.Events = append(out.Events, Event{At: e.CreatedAt, Actor: actor, Action: e.Action, Comment: e.Comment})
	}
	comments, err := t.q.ListComments(t.ctx, t.req.ID)
	if err != nil {
		return nil, err
	}
	for _, c := range comments {
		out.Comments = append(out.Comments, Comment{At: c.CreatedAt, Author: t.dir.Person(c.AuthorID), Body: c.Body})
	}

	can := func(a action, allowed bool) bool {
		_, ok := next(t.req.Status, a)
		return ok && allowed
	}
	out.Can.Edit = can(actEdit, t.isRequester())
	out.Can.Submit = can(actSubmit, t.isRequester())
	out.Can.Cancel = can(actCancel, t.isRequester())
	out.Can.Claim = can(actClaim, t.worksInQueue(t.actor.ID))
	out.Can.Assign = can(actAssign, t.managesQueue())
	out.Can.Release = can(actRelease, t.isHandler() || t.managesQueue())
	out.Can.Resolve = can(actResolve, t.isHandler())
	out.Can.Confirm = can(actConfirm, t.isRequester())
	return out, nil
}

// summarize keeps the order of rows.
func summarize(ctx context.Context, q *db.Queries, dir *org.Directory, rows []db.Request) ([]Summary, error) {
	out := make([]Summary, 0, len(rows))
	if len(rows) == 0 {
		return out, nil
	}
	types, err := q.ListServiceTypes(ctx, false)
	if err != nil {
		return nil, err
	}
	typeNames := make(map[string]string, len(types))
	for _, st := range types {
		typeNames[st.ID] = st.Name
	}

	var pending []string
	for _, r := range rows {
		if r.Status == StatusPending {
			pending = append(pending, r.ID)
		}
	}
	waiting := map[string]openApproval{}
	if len(pending) > 0 {
		if waiting, err = waitingApprovals(ctx, q, dir, pending); err != nil {
			return nil, err
		}
	}

	for _, r := range rows {
		s := Summary{
			ID: r.ID, Code: r.Code, Title: r.Title, Status: r.Status, Priority: r.Priority,
			ServiceType: org.Ref{ID: r.ServiceTypeID, Name: typeNames[r.ServiceTypeID]},
			Requester:   dir.Person(r.RequesterID), Handler: dir.PersonOrNil(r.HandlerID),
			CreatedAt: r.CreatedAt, SubmittedAt: r.SubmittedAt, ApprovedAt: r.ApprovedAt,
		}
		switch r.Status {
		case StatusPending:
			open := waiting[r.ID]
			s.WaitingOn, s.DueAt, s.Overdue = open.who, open.dueAt, open.overdue
		case StatusApproved:
			if u := dir.UnitRef(r.HandlingUnitID); u != nil {
				s.WaitingOn = u.Name
			}
		case StatusInProgress:
			s.WaitingOn = dir.Name(deref(r.HandlerID))
		case StatusDraft, StatusReturned, StatusResolved:
			s.WaitingOn = dir.Name(r.RequesterID)
		}
		out = append(out, s)
	}
	return out, nil
}

// overdue reports whether the step still waits for a decision after its deadline.
func overdue(s db.RequestStep) bool {
	return s.Status == "active" && s.DueAt != nil && time.Now().After(*s.DueAt)
}

type openApproval struct {
	who     string // e.g. "Lê Cường · bước 2/3"
	dueAt   *time.Time
	overdue bool
}

// waitingApprovals describes the open step of each request.
func waitingApprovals(ctx context.Context, q *db.Queries, dir *org.Directory, requestIDs []string) (map[string]openApproval, error) {
	steps, err := q.ListCurrentSteps(ctx, requestIDs)
	if err != nil {
		return nil, err
	}
	totals := map[string]int{}
	open := map[string]db.RequestStep{}
	var openIDs []string
	for _, s := range steps {
		totals[s.RequestID]++
		if s.Status == "active" || s.Status == "blocked" {
			open[s.RequestID] = s
			openIDs = append(openIDs, s.ID)
		}
	}
	tasks, err := q.ListTasks(ctx, openIDs)
	if err != nil {
		return nil, err
	}
	names := map[string][]string{}
	for _, task := range tasks {
		if task.Status == "pending" {
			names[task.StepID] = append(names[task.StepID], dir.Name(task.AssigneeID))
		}
	}
	out := make(map[string]openApproval, len(open))
	for id, s := range open {
		who := "Chưa có người duyệt"
		if list := names[s.ID]; len(list) > 2 {
			who = fmt.Sprintf("%s và %d người khác", list[0], len(list)-1)
		} else if len(list) > 0 {
			who = strings.Join(list, ", ")
		}
		out[id] = openApproval{
			who: fmt.Sprintf("%s · bước %d/%d", who, s.StepNo, totals[id]), dueAt: s.DueAt, overdue: overdue(s),
		}
	}
	return out, nil
}

func (s *Service) summariesByID(ctx context.Context, ids []string) (map[string]Summary, error) {
	rows, err := s.db.ListRequestsByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	dir, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}
	list, err := summarize(ctx, s.db.Queries, dir, rows)
	if err != nil {
		return nil, err
	}
	out := make(map[string]Summary, len(list))
	for _, item := range list {
		out[item.ID] = item
	}
	return out, nil
}

type Page struct {
	Items []Summary `json:"items"`
	Total int64     `json:"total"`
}

const (
	defaultLimit = 20
	maxLimit     = 100
)

// List returns the requests of a scope, newest first. status takes one or several values separated by commas.
func (s *Service) List(ctx context.Context, actor Actor, scope, status string, limit, offset int32) (*Page, error) {
	if limit <= 0 {
		limit = defaultLimit
	}
	limit, offset = min(limit, maxLimit), max(offset, 0)
	dir, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}

	p := db.ListRequestsParams{Limit: limit, Offset: offset, UnitIds: dir.WorkUnits(actor.ID)}
	switch scope {
	case "", "mine":
		p.RequesterID, p.AnyUnit, p.Statuses = &actor.ID, true, allStatuses
	case "queue_unclaimed":
		p.Statuses = []Status{StatusApproved}
	case "queue_mine":
		p.HandlerID, p.AnyUnit, p.Statuses = &actor.ID, true, []Status{StatusInProgress}
	case "queue_all":
		p.AnyUnit, p.Statuses = actor.IsAdmin, handlingStatuses
	case "queue_done":
		p.Statuses = []Status{StatusResolved, StatusClosed}
	default:
		return nil, apperr.Invalid("Phạm vi %q không hợp lệ", scope)
	}
	if status != "" {
		wanted := strings.Split(status, ",")
		for _, w := range wanted {
			if !isStatus(w) {
				return nil, apperr.Invalid("Trạng thái %q không hợp lệ", w)
			}
		}
		within := p.Statuses
		p.Statuses = slices.DeleteFunc(wanted, func(w string) bool { return !slices.Contains(within, w) })
	}

	rows, err := s.db.ListRequests(ctx, p)
	if err != nil {
		return nil, err
	}
	total, err := s.count(ctx, p)
	if err != nil {
		return nil, err
	}
	items, err := summarize(ctx, s.db.Queries, dir, rows)
	if err != nil {
		return nil, err
	}
	return &Page{Items: items, Total: total}, nil
}

func (s *Service) count(ctx context.Context, p db.ListRequestsParams) (int64, error) {
	return s.db.CountRequests(ctx, db.CountRequestsParams{
		RequesterID: p.RequesterID, HandlerID: p.HandlerID, AnyUnit: p.AnyUnit, UnitIds: p.UnitIds, Statuses: p.Statuses,
	})
}

type Me struct {
	org.Person
	IsAdmin       bool     `json:"is_admin"`
	HeadedUnitIDs []string `json:"headed_unit_ids"`
}

func (s *Service) Me(ctx context.Context, actor Actor) (*Me, error) {
	dir, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}
	return &Me{Person: dir.Person(actor.ID), IsAdmin: actor.IsAdmin, HeadedUnitIDs: dir.HeadedUnits(actor.ID)}, nil
}

type Counts struct {
	// NeedMyAction counts the actor's own requests that were returned or await confirmation.
	NeedMyAction     int64 `json:"need_my_action"`
	PendingApprovals int64 `json:"pending_approvals"`
	QueueUnclaimed   int64 `json:"queue_unclaimed"`
	Blocked          int64 `json:"blocked"`
}

func (s *Service) Counts(ctx context.Context, actor Actor) (*Counts, error) {
	dir, err := s.directory(ctx)
	if err != nil {
		return nil, err
	}
	out := &Counts{}
	if out.NeedMyAction, err = s.count(ctx, db.ListRequestsParams{
		RequesterID: &actor.ID, AnyUnit: true, Statuses: []Status{StatusReturned, StatusResolved},
	}); err != nil {
		return nil, err
	}
	if out.QueueUnclaimed, err = s.count(ctx, db.ListRequestsParams{
		UnitIds: dir.WorkUnits(actor.ID), Statuses: []Status{StatusApproved},
	}); err != nil {
		return nil, err
	}
	pending, err := s.db.ListPendingApprovals(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	out.PendingApprovals = int64(len(pending))
	if actor.IsAdmin {
		blocked, err := s.db.ListBlocked(ctx)
		if err != nil {
			return nil, err
		}
		out.Blocked = int64(len(blocked))
	}
	return out, nil
}
