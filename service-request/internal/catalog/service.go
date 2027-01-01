// Package catalog manages what people can request: categories, service types, forms and approval workflows.
package catalog

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"service-request/gen/db"
	"service-request/internal/apperr"
	"service-request/internal/database"
	"service-request/internal/form"
	"service-request/internal/org"
	"service-request/internal/workflow"

	"github.com/google/uuid"
)

// Actor is the signed-in person.
type Actor struct {
	ID      string
	IsAdmin bool
}

type ServiceType struct {
	ID          string  `json:"id"`
	Code        string  `json:"code"`
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Category    org.Ref `json:"category"`
	OwnerUnit   org.Ref `json:"owner_unit"`
	IsActive    bool    `json:"is_active"`
}

type AdminServiceType struct {
	ServiceType
	FormVersion int32 `json:"form_version"`
	StepCount   int32 `json:"step_count"`
}

type Form struct {
	VersionID string       `json:"version_id"`
	VersionNo int32        `json:"version_no"`
	Fields    []form.Field `json:"fields"`
}

type ServiceTypeDetail struct {
	ServiceType
	Form Form `json:"form"`
}

type Workflow struct {
	ScopeUnit *org.Ref        `json:"scope_unit"`
	VersionNo int32           `json:"version_no"`
	Steps     []workflow.Step `json:"steps"`
}

type Workflows struct {
	Workflows []Workflow  `json:"workflows"`
	Fallback  *org.Person `json:"fallback"`
}

type Service struct {
	db *database.DB
}

func NewService(database *database.DB) *Service { return &Service{db: database} }

func (s *Service) Categories(ctx context.Context, actor Actor) ([]org.Ref, error) {
	if _, err := s.requireManager(ctx, actor); err != nil {
		return nil, err
	}
	rows, err := s.db.ListCategories(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]org.Ref, 0, len(rows))
	for _, r := range rows {
		out = append(out, org.Ref{ID: r.ID, Name: r.Name})
	}
	return out, nil
}

func (s *Service) CreateCategory(ctx context.Context, actor Actor, code, name string) (*org.Ref, error) {
	if !actor.IsAdmin {
		return nil, errNotAdmin
	}
	code, err := cleanCode(code)
	if err != nil {
		return nil, err
	}
	if name, err = cleanName(name); err != nil {
		return nil, err
	}
	ref := &org.Ref{ID: newID(), Name: name}
	err = s.db.InsertCategory(ctx, db.InsertCategoryParams{ID: ref.ID, Code: code, Name: name})
	if database.IsDuplicate(err) {
		return nil, apperr.Invalid("Mã nhóm %q đã được dùng", code)
	}
	if err != nil {
		return nil, err
	}
	return ref, nil
}

// Active lists the service types people can request.
func (s *Service) Active(ctx context.Context) ([]ServiceType, error) {
	rows, err := s.db.ListServiceTypes(ctx, true)
	if err != nil {
		return nil, err
	}
	out := make([]ServiceType, 0, len(rows))
	for _, r := range rows {
		out = append(out, listed(r))
	}
	return out, nil
}

// Managed lists every service type the actor may configure.
func (s *Service) Managed(ctx context.Context, actor Actor) ([]AdminServiceType, error) {
	dir, err := s.requireManager(ctx, actor)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.ListServiceTypes(ctx, false)
	if err != nil {
		return nil, err
	}
	out := make([]AdminServiceType, 0, len(rows))
	for _, r := range rows {
		if actor.IsAdmin || dir.Head(r.OwnerUnitID) == actor.ID {
			out = append(out, AdminServiceType{ServiceType: listed(r), FormVersion: r.FormVersion, StepCount: r.StepCount})
		}
	}
	return out, nil
}

// Get returns a service type with its current form. Closed ones are only shown to those who configure them.
func (s *Service) Get(ctx context.Context, actor Actor, id string) (*ServiceTypeDetail, error) {
	row, err := getServiceType(ctx, s.db.Queries, id)
	if err != nil {
		return nil, err
	}
	if !row.IsActive {
		if _, err := s.authorize(ctx, s.db.Queries, actor, row.OwnerUnitID); err != nil {
			return nil, apperr.NotFound("loại dịch vụ")
		}
	}
	return detail(ctx, s.db.Queries, row)
}

type CreateInput struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CategoryID  string `json:"category_id"`
	OwnerUnitID string `json:"owner_unit_id"`
}

// Create adds a service type with an empty form and the default workflow.
func (s *Service) Create(ctx context.Context, actor Actor, in CreateInput) (*ServiceType, error) {
	code, err := cleanCode(in.Code)
	if err != nil {
		return nil, err
	}
	name, err := cleanName(in.Name)
	if err != nil {
		return nil, err
	}
	description, err := cleanDescription(in.Description)
	if err != nil {
		return nil, err
	}
	id := newID()
	var out *ServiceType
	err = s.db.WithTx(ctx, func(q *db.Queries) error {
		dir, err := s.authorize(ctx, q, actor, in.OwnerUnitID)
		if err != nil {
			return err
		}
		if err := checkReferences(ctx, q, dir, in.CategoryID, in.OwnerUnitID); err != nil {
			return err
		}
		if err := q.InsertServiceType(ctx, db.InsertServiceTypeParams{
			ID: id, CategoryID: in.CategoryID, OwnerUnitID: in.OwnerUnitID, Code: code, Name: name, Description: description,
		}); err != nil {
			if database.IsDuplicate(err) {
				return apperr.Invalid("Mã dịch vụ %q đã được dùng", code)
			}
			return err
		}
		if err := q.InsertForm(ctx, db.InsertFormParams{
			ID: newID(), ServiceTypeID: id, VersionNo: 1, Fields: json.RawMessage("[]"), CreatedBy: actor.ID,
		}); err != nil {
			return err
		}
		if _, err := publishWorkflow(ctx, q, id, nil, workflow.DefaultSteps(), actor.ID); err != nil {
			return err
		}
		row, err := q.GetServiceType(ctx, id)
		out = ptr(view(row))
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// OptionalID tells an absent JSON value from null: null (or "") clears the field.
type OptionalID struct {
	Set   bool
	Value string
}

func (o *OptionalID) UnmarshalJSON(b []byte) error {
	var v *string
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	o.Set = true
	if v != nil {
		o.Value = *v
	}
	return nil
}

type UpdateInput struct {
	Name           *string    `json:"name"`
	Description    *string    `json:"description"`
	CategoryID     *string    `json:"category_id"`
	OwnerUnitID    *string    `json:"owner_unit_id"`
	IsActive       *bool      `json:"is_active"`
	FallbackUserID OptionalID `json:"fallback_user_id"`
}

func (s *Service) Update(ctx context.Context, actor Actor, id string, in UpdateInput) (*ServiceType, error) {
	var out *ServiceType
	err := s.change(ctx, actor, id, func(q *db.Queries, dir *org.Directory, row db.GetServiceTypeRow) error {
		p := db.UpdateServiceTypeParams{
			ID: id, CategoryID: row.CategoryID, OwnerUnitID: row.OwnerUnitID, Name: row.Name,
			Description: row.Description, IsActive: row.IsActive, FallbackUserID: row.FallbackUserID,
		}
		var err error
		if in.Name != nil {
			if p.Name, err = cleanName(*in.Name); err != nil {
				return err
			}
		}
		if in.Description != nil {
			if p.Description, err = cleanDescription(*in.Description); err != nil {
				return err
			}
		}
		if in.CategoryID != nil {
			p.CategoryID = *in.CategoryID
		}
		if in.OwnerUnitID != nil && *in.OwnerUnitID != row.OwnerUnitID {
			// Handing the service over also needs a say in the receiving unit.
			if !actor.IsAdmin && dir.Head(*in.OwnerUnitID) != actor.ID {
				return errNotManager
			}
			p.OwnerUnitID = *in.OwnerUnitID
		}
		if in.CategoryID != nil || in.OwnerUnitID != nil {
			if err := checkReferences(ctx, q, dir, p.CategoryID, p.OwnerUnitID); err != nil {
				return err
			}
		}
		if in.IsActive != nil {
			p.IsActive = *in.IsActive
		}
		if in.FallbackUserID.Set {
			p.FallbackUserID = nil
			if id := in.FallbackUserID.Value; id != "" {
				if !dir.IsActive(id) {
					return apperr.Invalid("Người duyệt dự phòng không tồn tại hoặc đã ngừng")
				}
				p.FallbackUserID = &id
			}
		}
		if err := q.UpdateServiceType(ctx, p); err != nil {
			return err
		}
		updated, err := q.GetServiceType(ctx, id)
		out = ptr(view(updated))
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// PublishForm adds a form version. Requests already submitted keep theirs.
func (s *Service) PublishForm(ctx context.Context, actor Actor, id string, fields []form.Field) (*ServiceTypeDetail, error) {
	fields, err := form.ValidateFields(fields)
	if err != nil {
		return nil, err
	}
	var out *ServiceTypeDetail
	err = s.change(ctx, actor, id, func(q *db.Queries, dir *org.Directory, row db.GetServiceTypeRow) error {
		published, err := q.ListPublishedWorkflows(ctx, id)
		if err != nil {
			return err
		}
		for _, w := range published {
			steps, err := decodeSteps(w.Steps)
			if err != nil {
				return err
			}
			for _, step := range steps {
				if err := workflow.ValidateCondition(step.Condition, fields); err != nil {
					return apperr.Invalid("Biểu mẫu mới làm hỏng bước %q của luồng duyệt: %s", step.Name, err)
				}
			}
		}
		current, err := q.GetLatestForm(ctx, id)
		if err != nil {
			return err
		}
		raw, err := json.Marshal(fields)
		if err != nil {
			return err
		}
		if err := q.InsertForm(ctx, db.InsertFormParams{
			ID: newID(), ServiceTypeID: id, VersionNo: current.VersionNo + 1, Fields: raw, CreatedBy: actor.ID,
		}); err != nil {
			return err
		}
		out, err = detail(ctx, q, row)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Service) Workflows(ctx context.Context, actor Actor, id string) (*Workflows, error) {
	row, err := getServiceType(ctx, s.db.Queries, id)
	if err != nil {
		return nil, err
	}
	dir, err := s.authorize(ctx, s.db.Queries, actor, row.OwnerUnitID)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.ListPublishedWorkflows(ctx, id)
	if err != nil {
		return nil, err
	}
	out := &Workflows{Workflows: make([]Workflow, 0, len(rows)), Fallback: dir.PersonOrNil(row.FallbackUserID)}
	for _, w := range rows {
		steps, err := decodeSteps(w.Steps)
		if err != nil {
			return nil, err
		}
		nameUsers(steps, dir.Name)
		item := Workflow{VersionNo: w.VersionNo, Steps: steps}
		if w.ScopeUnitID != nil {
			item.ScopeUnit = dir.UnitRef(*w.ScopeUnitID)
		}
		out.Workflows = append(out.Workflows, item)
	}
	return out, nil
}

// nameUsers sets the display name of the rules that point at one person.
func nameUsers(steps []workflow.Step, name func(userID string) string) {
	for _, step := range steps {
		for i := range step.Rules {
			step.Rules[i].UserName = ""
			if id := step.Rules[i].UserID; id != "" {
				step.Rules[i].UserName = name(id)
			}
		}
	}
}

// PublishWorkflow replaces the workflow of a scope. Requests already submitted
// keep their steps. Empty steps remove a unit's override; the default stays.
func (s *Service) PublishWorkflow(ctx context.Context, actor Actor, id string, scope *string, steps []workflow.Step) (*Workflow, error) {
	if scope != nil && *scope == "" {
		scope = nil
	}
	nameUsers(steps, func(string) string { return "" })
	var out *Workflow
	err := s.change(ctx, actor, id, func(q *db.Queries, dir *org.Directory, _ db.GetServiceTypeRow) error {
		out = &Workflow{Steps: []workflow.Step{}}
		if scope != nil {
			out.ScopeUnit = dir.UnitRef(*scope)
			if u, _ := dir.Unit(*scope); !u.Active {
				return apperr.Invalid("Đơn vị áp dụng không tồn tại")
			}
			if len(steps) == 0 {
				return q.RetireWorkflow(ctx, db.RetireWorkflowParams{ServiceTypeID: id, ScopeUnitID: scope})
			}
		}
		current, err := q.GetLatestForm(ctx, id)
		if err != nil {
			return err
		}
		fields, err := DecodeFields(current.Fields)
		if err != nil {
			return err
		}
		if out.Steps, err = workflow.Validate(steps, fields, dir); err != nil {
			return err
		}
		out.VersionNo, err = publishWorkflow(ctx, q, id, scope, out.Steps, actor.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// AuthorizeType fails unless the actor may configure the service type.
func (s *Service) AuthorizeType(ctx context.Context, actor Actor, id string) error {
	row, err := getServiceType(ctx, s.db.Queries, id)
	if err != nil {
		return err
	}
	_, err = s.authorize(ctx, s.db.Queries, actor, row.OwnerUnitID)
	return err
}

// change runs fn on a locked service type the actor may configure.
func (s *Service) change(ctx context.Context, actor Actor, id string, fn func(*db.Queries, *org.Directory, db.GetServiceTypeRow) error) error {
	return s.db.WithTx(ctx, func(q *db.Queries) error {
		if _, err := q.LockServiceType(ctx, id); err != nil {
			if database.IsNotFound(err) {
				return apperr.NotFound("loại dịch vụ")
			}
			return err
		}
		row, err := q.GetServiceType(ctx, id)
		if err != nil {
			return err
		}
		dir, err := s.authorize(ctx, q, actor, row.OwnerUnitID)
		if err != nil {
			return err
		}
		return fn(q, dir, row)
	})
}

var (
	errNotAdmin   = apperr.Forbidden("Cần quyền quản trị yêu cầu dịch vụ")
	errNotManager = apperr.Forbidden("Chỉ quản trị hoặc trưởng đơn vị cung cấp được thao tác")
)

// authorize lets administrators and the head of the owning unit through.
func (s *Service) authorize(ctx context.Context, q *db.Queries, actor Actor, ownerUnitID string) (*org.Directory, error) {
	dir, err := org.Load(ctx, q)
	if err != nil {
		return nil, err
	}
	if !actor.IsAdmin && dir.Head(ownerUnitID) != actor.ID {
		return nil, errNotManager
	}
	return dir, nil
}

// requireManager lets administrators and the head of any unit through.
func (s *Service) requireManager(ctx context.Context, actor Actor) (*org.Directory, error) {
	dir, err := org.Load(ctx, s.db.Queries)
	if err != nil {
		return nil, err
	}
	if !actor.IsAdmin && len(dir.HeadedUnits(actor.ID)) == 0 {
		return nil, errNotManager
	}
	return dir, nil
}

func checkReferences(ctx context.Context, q *db.Queries, dir *org.Directory, categoryID, unitID string) error {
	categories, err := q.ListCategories(ctx)
	if err != nil {
		return err
	}
	if !slices.ContainsFunc(categories, func(c db.ServiceCategory) bool { return c.ID == categoryID }) {
		return apperr.Invalid("Nhóm dịch vụ không tồn tại")
	}
	if u, _ := dir.Unit(unitID); !u.Active {
		return apperr.Invalid("Đơn vị cung cấp không tồn tại")
	}
	return nil
}

func publishWorkflow(ctx context.Context, q *db.Queries, id string, scope *string, steps []workflow.Step, actorID string) (int32, error) {
	version, err := q.NextWorkflowVersion(ctx, db.NextWorkflowVersionParams{ServiceTypeID: id, ScopeUnitID: scope})
	if err != nil {
		return 0, err
	}
	if err := q.RetireWorkflow(ctx, db.RetireWorkflowParams{ServiceTypeID: id, ScopeUnitID: scope}); err != nil {
		return 0, err
	}
	raw, err := json.Marshal(steps)
	if err != nil {
		return 0, err
	}
	return version, q.InsertWorkflow(ctx, db.InsertWorkflowParams{
		ID: newID(), ServiceTypeID: id, ScopeUnitID: scope, VersionNo: version, Steps: raw, CreatedBy: actorID,
	})
}

func getServiceType(ctx context.Context, q *db.Queries, id string) (db.GetServiceTypeRow, error) {
	row, err := q.GetServiceType(ctx, id)
	if database.IsNotFound(err) {
		return row, apperr.NotFound("loại dịch vụ")
	}
	return row, err
}

func detail(ctx context.Context, q *db.Queries, row db.GetServiceTypeRow) (*ServiceTypeDetail, error) {
	current, err := q.GetLatestForm(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	fields, err := DecodeFields(current.Fields)
	if err != nil {
		return nil, err
	}
	return &ServiceTypeDetail{
		ServiceType: view(row),
		Form:        Form{VersionID: current.ID, VersionNo: current.VersionNo, Fields: fields},
	}, nil
}

func view(r db.GetServiceTypeRow) ServiceType {
	return ServiceType{
		ID: r.ID, Code: r.Code, Name: r.Name, Description: r.Description, IsActive: r.IsActive,
		Category:  org.Ref{ID: r.CategoryID, Name: r.CategoryName},
		OwnerUnit: org.Ref{ID: r.OwnerUnitID, Name: r.OwnerUnitName},
	}
}

func listed(r db.ListServiceTypesRow) ServiceType {
	return ServiceType{
		ID: r.ID, Code: r.Code, Name: r.Name, Description: r.Description, IsActive: r.IsActive,
		Category:  org.Ref{ID: r.CategoryID, Name: r.CategoryName},
		OwnerUnit: org.Ref{ID: r.OwnerUnitID, Name: r.OwnerUnitName},
	}
}

func DecodeFields(raw json.RawMessage) ([]form.Field, error) {
	fields := []form.Field{}
	err := json.Unmarshal(raw, &fields)
	return fields, err
}

func decodeSteps(raw json.RawMessage) ([]workflow.Step, error) {
	steps := []workflow.Step{}
	err := json.Unmarshal(raw, &steps)
	return steps, err
}

var codePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]{0,49}$`)

func cleanCode(s string) (string, error) {
	s = strings.TrimSpace(s)
	if !codePattern.MatchString(s) {
		return "", apperr.Invalid("Mã chỉ gồm chữ không dấu, số, gạch ngang, gạch dưới, dấu chấm, tối đa 50 ký tự")
	}
	return s, nil
}

func cleanName(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n == 0 || n > 200 {
		return "", apperr.Invalid("Tên dài từ 1 đến 200 ký tự")
	}
	return s, nil
}

func cleanDescription(s string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > 5000 {
		return "", apperr.Invalid("Mô tả dài tối đa 5000 ký tự")
	}
	return s, nil
}

func newID() string { return uuid.Must(uuid.NewV7()).String() }

func ptr[T any](v T) *T { return &v }
