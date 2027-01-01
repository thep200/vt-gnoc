// Package delegation lets an approver hand the approvals of a period to someone else.
//
// A delegation decides who gets a task when the task is created. Tasks that exist
// already stay where they are, both when it starts and when it ends.
package delegation

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"service-request/gen/db"
	"service-request/internal/apperr"
	"service-request/internal/database"
	"service-request/internal/org"

	"github.com/google/uuid"
)

const (
	maxReason = 500
	maxYears  = 1
)

const (
	StatusUpcoming = "upcoming"
	StatusActive   = "active"
	StatusEnded    = "ended"
	StatusRevoked  = "revoked"
)

type Service struct {
	db *database.DB
}

func NewService(database *database.DB) *Service { return &Service{db: database} }

type Input struct {
	DelegateID string `json:"delegate_id"`
	// StartsAt left out, or in the past, means now.
	StartsAt *time.Time `json:"starts_at"`
	EndsAt   *time.Time `json:"ends_at"`
	Reason   string     `json:"reason"`
}

type Delegation struct {
	ID        string     `json:"id"`
	Delegator org.Person `json:"delegator"`
	Delegate  org.Person `json:"delegate"`
	StartsAt  time.Time  `json:"starts_at"`
	EndsAt    time.Time  `json:"ends_at"`
	Reason    string     `json:"reason"`
	Status    string     `json:"status"`
}

type Lists struct {
	Given []Delegation `json:"given"`
	// Received leaves out what is over.
	Received []Delegation `json:"received"`
}

// Active maps each approver who is away right now to their delegate.
func Active(ctx context.Context, q *db.Queries) (map[string]string, error) {
	rows, err := q.ListActiveDelegations(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(rows))
	for _, r := range rows {
		out[r.DelegatorID] = r.DelegateID
	}
	return out, nil
}

func (s *Service) List(ctx context.Context, userID string) (*Lists, error) {
	dir, err := org.Load(ctx, s.db.Queries)
	if err != nil {
		return nil, err
	}
	given, err := s.db.ListGivenDelegations(ctx, userID)
	if err != nil {
		return nil, err
	}
	received, err := s.db.ListReceivedDelegations(ctx, userID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	return &Lists{Given: views(dir, given, now), Received: views(dir, received, now)}, nil
}

// Create delegates the caller's own approvals; nobody can do it for someone else.
func (s *Service) Create(ctx context.Context, userID string, in Input) (*Delegation, error) {
	now := time.Now()
	start, end, reason, err := check(userID, in, now)
	if err != nil {
		return nil, err
	}
	var out Delegation
	err = s.db.WithTx(ctx, func(q *db.Queries) error {
		// One at a time per person, so two calls cannot both pass the overlap check.
		if _, err := q.LockEmployee(ctx, userID); err != nil {
			return err
		}
		dir, err := org.Load(ctx, q)
		if err != nil {
			return err
		}
		if !dir.IsActive(in.DelegateID) {
			return apperr.Invalid("Người được uỷ quyền không tồn tại hoặc đã ngừng")
		}
		overlaps, err := q.HasOverlappingDelegation(ctx, db.HasOverlappingDelegationParams{DelegatorID: userID, StartsAt: start, EndsAt: end})
		if err != nil {
			return err
		}
		if overlaps {
			return apperr.Invalid("Bạn đã có uỷ quyền khác trong khoảng thời gian này, hãy thu hồi trước")
		}
		row, err := q.InsertDelegation(ctx, db.InsertDelegationParams{
			ID: uuid.Must(uuid.NewV7()).String(), DelegatorID: userID, DelegateID: in.DelegateID,
			StartsAt: start, EndsAt: end, Reason: reason,
		})
		if err != nil {
			return err
		}
		out = view(dir, row, now)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// Revoke ends a delegation early.
func (s *Service) Revoke(ctx context.Context, userID, id string) (*Delegation, error) {
	row, err := s.db.GetDelegation(ctx, id)
	if database.IsNotFound(err) || (err == nil && row.DelegatorID != userID && row.DelegateID != userID) {
		return nil, apperr.NotFound("uỷ quyền")
	}
	if err != nil {
		return nil, err
	}
	if row.DelegatorID != userID {
		return nil, apperr.Forbidden("Chỉ người uỷ quyền được thu hồi")
	}
	row, err = s.db.RevokeDelegation(ctx, id)
	if database.IsNotFound(err) {
		return nil, apperr.Conflict("Uỷ quyền đã kết thúc hoặc đã thu hồi")
	}
	if err != nil {
		return nil, err
	}
	dir, err := org.Load(ctx, s.db.Queries)
	if err != nil {
		return nil, err
	}
	out := view(dir, row, time.Now())
	return &out, nil
}

func check(userID string, in Input, now time.Time) (start, end time.Time, reason string, err error) {
	reason = strings.TrimSpace(in.Reason)
	start = now
	if in.StartsAt != nil && in.StartsAt.After(now) {
		start = *in.StartsAt
	}
	switch {
	case in.DelegateID == "":
		err = apperr.Invalid("Cần chọn người được uỷ quyền")
	case in.DelegateID == userID:
		err = apperr.Invalid("Không thể uỷ quyền cho chính mình")
	case in.EndsAt == nil:
		err = apperr.Invalid("Cần chọn thời điểm kết thúc")
	case !in.EndsAt.After(start):
		err = apperr.Invalid("Thời điểm kết thúc phải sau thời điểm bắt đầu và sau hiện tại")
	case in.EndsAt.After(now.AddDate(maxYears, 0, 0)):
		err = apperr.Invalid("Uỷ quyền phải kết thúc trong vòng %d năm", maxYears)
	case utf8.RuneCountInString(reason) > maxReason:
		err = apperr.Invalid("Lý do dài tối đa %d ký tự", maxReason)
	default:
		end = *in.EndsAt
	}
	return start, end, reason, err
}

func views(dir *org.Directory, rows []db.Delegation, now time.Time) []Delegation {
	out := make([]Delegation, 0, len(rows))
	for _, r := range rows {
		out = append(out, view(dir, r, now))
	}
	return out
}

func view(dir *org.Directory, r db.Delegation, now time.Time) Delegation {
	return Delegation{
		ID: r.ID, Delegator: dir.Person(r.DelegatorID), Delegate: dir.Person(r.DelegateID),
		StartsAt: r.StartsAt, EndsAt: r.EndsAt, Reason: r.Reason, Status: status(r, now),
	}
}

func status(r db.Delegation, now time.Time) string {
	switch {
	case r.RevokedAt != nil:
		return StatusRevoked
	case !now.Before(r.EndsAt):
		return StatusEnded
	case now.Before(r.StartsAt):
		return StatusUpcoming
	default:
		return StatusActive
	}
}
