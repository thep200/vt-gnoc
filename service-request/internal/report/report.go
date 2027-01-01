// Package report measures the volume and speed of service requests.
package report

import (
	"cmp"
	"context"
	"slices"
	"time"

	"service-request/gen/db"
	"service-request/internal/apperr"
	"service-request/internal/catalog"
	"service-request/internal/database"
	"service-request/internal/org"
)

const (
	dayFormat = "2006-01-02"
	maxDays   = 366
)

// Days in a report are Vietnamese calendar days, wherever the server runs.
var zone = time.FixedZone("ICT", 7*60*60)

type Service struct {
	db *database.DB
}

func NewService(database *database.DB) *Service { return &Service{db: database} }

// Figures are nil where nothing can be measured yet, which is not the same as zero.
type Figures struct {
	Total              int64    `json:"total"`
	Approved           int64    `json:"approved"`
	AvgApprovalSeconds *float64 `json:"avg_approval_seconds"`
	Resolved           int64    `json:"resolved"`
	AvgHandlingSeconds *float64 `json:"avg_handling_seconds"`
	WithDeadline       int64    `json:"with_deadline"`
	Overdue            int64    `json:"overdue"`
	OverdueRate        *float64 `json:"overdue_rate"` // share of WithDeadline, 0 to 1
}

type Line struct {
	org.Ref
	Figures
}

type Report struct {
	From          string  `json:"from"`
	To            string  `json:"to"`
	Total         Figures `json:"total"`
	ByUnit        []Line  `json:"by_unit"`
	ByServiceType []Line  `json:"by_service_type"`
}

// Requests reports on requests submitted from one day to another, both included.
// Administrators see every handling unit; heads see theirs and those below.
func (s *Service) Requests(ctx context.Context, actor catalog.Actor, from, to string) (*Report, error) {
	since, before, err := period(from, to)
	if err != nil {
		return nil, err
	}
	dir, err := org.Load(ctx, s.db.Queries)
	if err != nil {
		return nil, err
	}
	units, err := visibleUnits(dir, actor)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.ReportRequests(ctx, db.ReportRequestsParams{
		Since: since, Before: before, AnyUnit: actor.IsAdmin, UnitIds: units,
	})
	if err != nil {
		return nil, err
	}
	out := summarize(dir, rows)
	out.From, out.To = from, to
	return out, nil
}

func period(from, to string) (since, before time.Time, err error) {
	since, errFrom := time.ParseInLocation(dayFormat, from, zone)
	last, errTo := time.ParseInLocation(dayFormat, to, zone)
	if errFrom != nil || errTo != nil {
		return since, before, apperr.Invalid("Khoảng thời gian cần from và to dạng YYYY-MM-DD")
	}
	before = last.AddDate(0, 0, 1)
	if !since.Before(before) {
		return since, before, apperr.Invalid("Ngày bắt đầu phải trước hoặc bằng ngày kết thúc")
	}
	if before.Sub(since) > maxDays*24*time.Hour {
		return since, before, apperr.Invalid("Khoảng thời gian dài tối đa %d ngày", maxDays)
	}
	return since, before, nil
}

func visibleUnits(dir *org.Directory, actor catalog.Actor) ([]string, error) {
	if actor.IsAdmin {
		return []string{}, nil // not used: every unit counts
	}
	headed := dir.HeadedUnits(actor.ID)
	if len(headed) == 0 {
		return nil, apperr.Forbidden("Chỉ trưởng đơn vị hoặc quản trị được xem báo cáo")
	}
	return dir.Within(headed), nil
}

// sums adds up rows, so that an average weighs every request the same.
type sums struct {
	ref                                              org.Ref
	total, approved, resolved, withDeadline, overdue int64
	approvalSeconds, handlingSeconds                 float64
}

func (s *sums) add(r db.ReportRequestsRow) {
	s.total += r.Total
	s.approved += r.Approved
	s.approvalSeconds += r.ApprovalSeconds
	s.resolved += r.Resolved
	s.handlingSeconds += r.HandlingSeconds
	s.withDeadline += r.WithDeadline
	s.overdue += r.Overdue
}

func (s *sums) figures() Figures {
	return Figures{
		Total:    s.total,
		Approved: s.approved, AvgApprovalSeconds: ratio(s.approvalSeconds, s.approved),
		Resolved: s.resolved, AvgHandlingSeconds: ratio(s.handlingSeconds, s.resolved),
		WithDeadline: s.withDeadline, Overdue: s.overdue, OverdueRate: ratio(float64(s.overdue), s.withDeadline),
	}
}

func ratio(sum float64, count int64) *float64 {
	if count == 0 {
		return nil
	}
	v := sum / float64(count)
	return &v
}

func summarize(dir *org.Directory, rows []db.ReportRequestsRow) *Report {
	var all sums
	units, types := map[string]*sums{}, map[string]*sums{}
	for _, r := range rows {
		unit := org.Ref{ID: r.HandlingUnitID, Name: r.HandlingUnitID}
		if known := dir.UnitRef(r.HandlingUnitID); known != nil {
			unit = *known
		}
		all.add(r)
		group(units, unit).add(r)
		group(types, org.Ref{ID: r.ServiceTypeID, Name: r.ServiceTypeName}).add(r)
	}
	return &Report{Total: all.figures(), ByUnit: lines(units), ByServiceType: lines(types)}
}

func group(groups map[string]*sums, ref org.Ref) *sums {
	if groups[ref.ID] == nil {
		groups[ref.ID] = &sums{ref: ref}
	}
	return groups[ref.ID]
}

// lines puts the busiest first.
func lines(groups map[string]*sums) []Line {
	out := make([]Line, 0, len(groups))
	for _, s := range groups {
		out = append(out, Line{Ref: s.ref, Figures: s.figures()})
	}
	slices.SortFunc(out, func(a, b Line) int {
		return cmp.Or(cmp.Compare(b.Total, a.Total), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return out
}
