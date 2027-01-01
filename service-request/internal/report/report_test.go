package report

import (
	"testing"
	"time"

	"service-request/gen/db"
	"service-request/internal/catalog"
	"service-request/internal/org"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPeriod(t *testing.T) {
	since, before, err := period("2026-12-01", "2026-12-31")
	require.NoError(t, err)
	assert.Equal(t, "2026-11-30T17:00:00Z", since.UTC().Format(time.RFC3339))
	assert.Equal(t, "2026-12-31T17:00:00Z", before.UTC().Format(time.RFC3339), "the last day counts in full")

	_, _, err = period("2026-01-01", "2027-01-01")
	assert.NoError(t, err, "366 days")

	for _, bad := range [][2]string{
		{"", ""}, {"2026-12-01", ""}, {"01/12/2026", "2026-12-31"}, {"2026-02-30", "2026-03-01"},
		{"2026-12-02", "2026-12-01"}, {"2026-01-01", "2027-01-02"},
	} {
		_, _, err := period(bad[0], bad[1])
		assert.Error(t, err, bad)
	}
}

func directory() *org.Directory {
	return org.New([]org.Unit{
		{ID: "root", Name: "Công ty", Active: true},
		{ID: "center", Name: "Trung tâm", ParentID: "root", HeadUserID: "head", Active: true},
		{ID: "team", Name: "Tổ", ParentID: "center", Active: true},
		{ID: "other", Name: "Phòng khác", ParentID: "root", Active: true},
	}, []org.Employee{{UserID: "head", UnitID: "center", Active: true}, {UserID: "member", UnitID: "center", Active: true}}, nil)
}

func TestVisibleUnits(t *testing.T) {
	units, err := visibleUnits(directory(), catalog.Actor{ID: "head"})
	require.NoError(t, err)
	assert.Equal(t, []string{"center", "team"}, units)

	_, err = visibleUnits(directory(), catalog.Actor{ID: "member"})
	assert.Error(t, err, "members do not see the report")

	_, err = visibleUnits(directory(), catalog.Actor{ID: "member", IsAdmin: true})
	assert.NoError(t, err)
}

func TestSummarize(t *testing.T) {
	out := summarize(directory(), []db.ReportRequestsRow{
		{HandlingUnitID: "center", ServiceTypeID: "vm", ServiceTypeName: "Máy ảo", Total: 4, Approved: 3, ApprovalSeconds: 30, Resolved: 1, HandlingSeconds: 5, WithDeadline: 3, Overdue: 1},
		{HandlingUnitID: "team", ServiceTypeID: "vm", ServiceTypeName: "Máy ảo", Total: 1, Approved: 1, ApprovalSeconds: 90, WithDeadline: 1},
		{HandlingUnitID: "team", ServiceTypeID: "dns", ServiceTypeName: "Tên miền", Total: 7},
	})
	assert.EqualValues(t, 12, out.Total.Total)
	assert.Equal(t, 30.0, *out.Total.AvgApprovalSeconds, "weighted by requests: 120 s over 4")

	assert.Equal(t, 0.25, *out.Total.OverdueRate, "requests without a deadline do not count")

	require.Len(t, out.ByUnit, 2)
	assert.Equal(t, "Tổ", out.ByUnit[0].Name, "busiest first")
	assert.Nil(t, out.ByUnit[0].AvgHandlingSeconds, "nothing resolved is not zero seconds")

	require.Len(t, out.ByServiceType, 2)
	assert.Equal(t, "Tên miền", out.ByServiceType[0].Name)
	assert.Nil(t, out.ByServiceType[0].OverdueRate, "no deadline, no rate")
	assert.EqualValues(t, 5, out.ByServiceType[1].Total)

	empty := summarize(directory(), nil)
	assert.NotNil(t, empty.ByUnit, "an empty list, not null")
}
