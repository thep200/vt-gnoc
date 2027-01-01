package http

import (
	"context"
	"slices"
	"strings"

	"service-request/internal/apperr"
	"service-request/internal/catalog"
	"service-request/internal/delegation"
	"service-request/internal/form"
	"service-request/internal/org"
	"service-request/internal/request"
	"service-request/internal/workflow"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

const maxEmployees = 20

func (s *Server) me(c fiber.Ctx) (any, error) { return s.requests.Me(c.Context(), actorOf(c)) }

func (s *Server) counts(c fiber.Ctx) (any, error) { return s.requests.Counts(c.Context(), actorOf(c)) }

// ---------- requests ----------

type requestAction = func(ctx context.Context, actor request.Actor, id string) (*request.Detail, error)

type requestTextAction = func(ctx context.Context, actor request.Actor, id, text string) (*request.Detail, error)

func (s *Server) byID(fn requestAction) func(fiber.Ctx) (any, error) {
	return func(c fiber.Ctx) (any, error) {
		id, err := pathID(c)
		if err != nil {
			return nil, err
		}
		return fn(c.Context(), actorOf(c), id)
	}
}

func (s *Server) withNote(fn requestTextAction) func(fiber.Ctx) (any, error) {
	return withText(fn, func(c fiber.Ctx) (string, error) {
		in, err := body[struct {
			Note string `json:"note"`
		}](c)
		return in.Note, err
	})
}

func (s *Server) withComment(fn requestTextAction) func(fiber.Ctx) (any, error) {
	return withText(fn, func(c fiber.Ctx) (string, error) {
		in, err := body[struct {
			Comment string `json:"comment"`
		}](c)
		return in.Comment, err
	})
}

func withText(fn requestTextAction, read func(fiber.Ctx) (string, error)) func(fiber.Ctx) (any, error) {
	return func(c fiber.Ctx) (any, error) {
		id, err := pathID(c)
		if err != nil {
			return nil, err
		}
		text, err := read(c)
		if err != nil {
			return nil, err
		}
		return fn(c.Context(), actorOf(c), id, text)
	}
}

func (s *Server) comment(c fiber.Ctx) (any, error) {
	return withText(s.requests.Comment, func(c fiber.Ctx) (string, error) {
		in, err := body[struct {
			Body string `json:"body"`
		}](c)
		return in.Body, err
	})(c)
}

func (s *Server) assign(c fiber.Ctx) (any, error) {
	return withText(s.requests.Assign, func(c fiber.Ctx) (string, error) {
		in, err := body[struct {
			HandlerID string `json:"handler_id"`
		}](c)
		return in.HandlerID, err
	})(c)
}

func (s *Server) reassign(c fiber.Ctx) (any, error) {
	return withText(s.requests.Reassign, func(c fiber.Ctx) (string, error) {
		in, err := body[struct {
			AssigneeID string `json:"assignee_id"`
		}](c)
		return in.AssigneeID, err
	})(c)
}

func (s *Server) createRequest(c fiber.Ctx) (any, error) {
	in, err := body[request.Input](c)
	if err != nil {
		return nil, err
	}
	return s.requests.Create(c.Context(), actorOf(c), in)
}

func (s *Server) updateRequest(c fiber.Ctx) (any, error) {
	id, err := pathID(c)
	if err != nil {
		return nil, err
	}
	in, err := body[request.Input](c)
	if err != nil {
		return nil, err
	}
	return s.requests.Update(c.Context(), actorOf(c), id, in)
}

func (s *Server) getRequest(c fiber.Ctx) (any, error) { return s.byID(s.requests.Get)(c) }

func (s *Server) listRequests(c fiber.Ctx) (any, error) {
	return s.requests.List(c.Context(), actorOf(c), c.Query("scope"), c.Query("status"),
		fiber.Query[int32](c, "limit"), fiber.Query[int32](c, "offset"))
}

func (s *Server) preview(c fiber.Ctx) (any, error) {
	in, err := body[request.Input](c)
	if err != nil {
		return nil, err
	}
	if uuid.Validate(in.ServiceTypeID) != nil {
		return nil, apperr.Invalid("Loại dịch vụ không hợp lệ")
	}
	return s.requests.Preview(c.Context(), actorOf(c).ID, in.ServiceTypeID, in.FormData, false)
}

func (s *Server) pendingApprovals(c fiber.Ctx) (any, error) {
	return s.requests.PendingApprovals(c.Context(), actorOf(c))
}

func (s *Server) blocked(c fiber.Ctx) (any, error) {
	return s.requests.Blocked(c.Context(), actorOf(c))
}

func (s *Server) requestReport(c fiber.Ctx) (any, error) {
	return s.reports.Requests(c.Context(), actorOf(c), c.Query("from"), c.Query("to"))
}

// ---------- delegations ----------

func (s *Server) listDelegations(c fiber.Ctx) (any, error) {
	return s.delegations.List(c.Context(), actorOf(c).ID)
}

func (s *Server) createDelegation(c fiber.Ctx) (any, error) {
	in, err := body[delegation.Input](c)
	if err != nil {
		return nil, err
	}
	return s.delegations.Create(c.Context(), actorOf(c).ID, in)
}

func (s *Server) revokeDelegation(c fiber.Ctx) (any, error) {
	id, err := pathID(c)
	if err != nil {
		return nil, err
	}
	return s.delegations.Revoke(c.Context(), actorOf(c).ID, id)
}

// ---------- catalogue ----------

func (s *Server) activeTypes(c fiber.Ctx) (any, error) { return s.catalog.Active(c.Context()) }

func (s *Server) serviceType(c fiber.Ctx) (any, error) {
	id, err := pathID(c)
	if err != nil {
		return nil, err
	}
	return s.catalog.Get(c.Context(), actorOf(c), id)
}

func (s *Server) categories(c fiber.Ctx) (any, error) {
	return s.catalog.Categories(c.Context(), actorOf(c))
}

func (s *Server) createCategory(c fiber.Ctx) (any, error) {
	in, err := body[struct {
		Code string `json:"code"`
		Name string `json:"name"`
	}](c)
	if err != nil {
		return nil, err
	}
	return s.catalog.CreateCategory(c.Context(), actorOf(c), in.Code, in.Name)
}

func (s *Server) managedTypes(c fiber.Ctx) (any, error) {
	return s.catalog.Managed(c.Context(), actorOf(c))
}

func (s *Server) createType(c fiber.Ctx) (any, error) {
	in, err := body[catalog.CreateInput](c)
	if err != nil {
		return nil, err
	}
	return s.catalog.Create(c.Context(), actorOf(c), in)
}

func (s *Server) updateType(c fiber.Ctx) (any, error) {
	return onType(c, func(id string, in catalog.UpdateInput) (any, error) {
		return s.catalog.Update(c.Context(), actorOf(c), id, in)
	})
}

func (s *Server) publishForm(c fiber.Ctx) (any, error) {
	return onType(c, func(id string, in struct {
		Fields []form.Field `json:"fields"`
	}) (any, error) {
		return s.catalog.PublishForm(c.Context(), actorOf(c), id, in.Fields)
	})
}

func (s *Server) workflows(c fiber.Ctx) (any, error) {
	id, err := pathID(c)
	if err != nil {
		return nil, err
	}
	return s.catalog.Workflows(c.Context(), actorOf(c), id)
}

func (s *Server) publishWorkflow(c fiber.Ctx) (any, error) {
	return onType(c, func(id string, in struct {
		ScopeUnitID *string         `json:"scope_unit_id"`
		Steps       []workflow.Step `json:"steps"`
	}) (any, error) {
		return s.catalog.PublishWorkflow(c.Context(), actorOf(c), id, in.ScopeUnitID, in.Steps)
	})
}

func (s *Server) simulate(c fiber.Ctx) (any, error) {
	return onType(c, func(id string, in struct {
		UserID   string         `json:"user_id"`
		FormData map[string]any `json:"form_data"`
	}) (any, error) {
		if err := s.catalog.AuthorizeType(c.Context(), actorOf(c), id); err != nil {
			return nil, err
		}
		return s.requests.Preview(c.Context(), in.UserID, id, in.FormData, true)
	})
}

func onType[T any](c fiber.Ctx, fn func(id string, in T) (any, error)) (any, error) {
	id, err := pathID(c)
	if err != nil {
		return nil, err
	}
	in, err := body[T](c)
	if err != nil {
		return nil, err
	}
	return fn(id, in)
}

// ---------- organisation ----------

type orgUnit struct {
	ID         string      `json:"id"`
	ParentID   *string     `json:"parent_id"`
	Name       string      `json:"name"`
	UnitType   string      `json:"unit_type"`
	Head       *org.Person `json:"head"`
	HeadSource *string     `json:"head_source"`
}

func toOrgUnit(dir *org.Directory, u org.Unit) orgUnit {
	out := orgUnit{ID: u.ID, Name: u.Name, UnitType: u.Type}
	if u.ParentID != "" {
		out.ParentID = &u.ParentID
	}
	if head := dir.Head(u.ID); head != "" {
		out.Head, out.HeadSource = dir.PersonOrNil(&head), &u.HeadSource
	}
	return out
}

func (s *Server) orgUnits(c fiber.Ctx) (any, error) {
	dir, err := org.Load(c.Context(), s.db.Queries)
	if err != nil {
		return nil, err
	}
	out := []orgUnit{}
	for _, u := range dir.Units {
		if u.Active {
			out = append(out, toOrgUnit(dir, u))
		}
	}
	return out, nil
}

func (s *Server) employees(c fiber.Ctx) (any, error) {
	dir, err := org.Load(c.Context(), s.db.Queries)
	if err != nil {
		return nil, err
	}
	q, unitID := org.Fold(c.Query("q")), c.Query("unit_id")
	out := []org.Person{}
	for _, e := range dir.Employees {
		if len(out) == maxEmployees {
			break
		}
		if unitID != "" && !slices.Contains(dir.WorkUnits(e.UserID), unitID) {
			continue
		}
		if e.Active && (strings.Contains(org.Fold(e.FullName), q) || strings.Contains(org.Fold(e.Username), q)) {
			out = append(out, dir.Person(e.UserID))
		}
	}
	return out, nil
}

func (s *Server) roles(c fiber.Ctx) (any, error) {
	dir, err := org.Load(c.Context(), s.db.Queries)
	if err != nil {
		return nil, err
	}
	out := []org.Ref{}
	for _, r := range dir.Roles {
		out = append(out, org.Ref{ID: r.ID, Name: r.Name})
	}
	return out, nil
}

func (s *Server) requireAdmin(c fiber.Ctx) error {
	if !actorOf(c).IsAdmin {
		return apperr.Forbidden("Cần quyền quản trị yêu cầu dịch vụ")
	}
	return nil
}

func (s *Server) setHead(c fiber.Ctx) (any, error) {
	if err := s.requireAdmin(c); err != nil {
		return nil, err
	}
	in, err := body[struct {
		UserID string `json:"user_id"` // null and "" both remove the manual head
	}](c)
	if err != nil {
		return nil, err
	}
	// Params points into the request buffer; the id outlives this call.
	id := strings.Clone(c.Params("id"))
	if err := s.org.SetHead(c.Context(), id, in.UserID, actorOf(c).ID); err != nil {
		return nil, err
	}
	dir, err := org.Load(c.Context(), s.db.Queries)
	if err != nil {
		return nil, err
	}
	u, ok := dir.Unit(id)
	if !ok {
		return nil, apperr.NotFound("đơn vị")
	}
	return toOrgUnit(dir, u), nil
}

func (s *Server) syncOrg(c fiber.Ctx) (any, error) {
	if err := s.requireAdmin(c); err != nil {
		return nil, err
	}
	return s.org.SyncLDAP(c.Context())
}
