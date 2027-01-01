package org

import (
	"context"
	"errors"
	"sync"
	"time"

	"service-request/gen/db"
	"service-request/gen/proto/authsvcpb"
	"service-request/internal/apperr"
	"service-request/internal/database"
)

// minPullGap limits pulls triggered by unknown accounts.
const minPullGap = 5 * time.Second

type Auth interface {
	OrgSnapshot(ctx context.Context) (*authsvcpb.GetOrgSnapshotResponse, error)
	SyncLDAP(ctx context.Context) error
	SetUnitHead(ctx context.Context, unitID, userID, actorID string) error
}

// Projection keeps the local copy of the organisation in step with auth.
type Projection struct {
	db   *database.DB
	auth Auth

	mu       sync.Mutex
	lastPull time.Time
}

func NewProjection(database *database.DB, auth Auth) *Projection {
	return &Projection{db: database, auth: auth}
}

type PullResult struct {
	Units     int       `json:"units"`
	Employees int       `json:"employees"`
	SyncedAt  time.Time `json:"synced_at"`
}

// Pull replaces the copy with what auth knows now. Units and people that are
// gone stay as inactive rows, because requests refer to them.
func (p *Projection) Pull(ctx context.Context) (*PullResult, error) {
	var result *PullResult
	err := p.db.WithTx(ctx, func(q *db.Queries) error {
		// Taken before reading auth, so an older snapshot cannot overwrite a newer one.
		if err := q.LockOrg(ctx); err != nil {
			return err
		}
		snapshot, err := p.auth.OrgSnapshot(ctx)
		if err != nil {
			return err
		}
		if len(snapshot.GetEmployees()) == 0 {
			return errors.New("auth returned an empty organisation")
		}
		if err := store(ctx, q, snapshot); err != nil {
			return err
		}
		result = &PullResult{Units: len(snapshot.GetUnits()), Employees: len(snapshot.GetEmployees()), SyncedAt: time.Now()}
		return nil
	})
	return result, err
}

func store(ctx context.Context, q *db.Queries, snapshot *authsvcpb.GetOrgSnapshotResponse) error {
	units := db.UpsertUnitsParams{Ids: []string{}}
	for _, u := range snapshot.GetUnits() {
		units.Ids = append(units.Ids, u.GetId())
		units.ParentIds = append(units.ParentIds, u.GetParentId())
		units.Names = append(units.Names, u.GetName())
		units.UnitTypes = append(units.UnitTypes, u.GetUnitType())
		units.HeadUserIds = append(units.HeadUserIds, u.GetHeadUserId())
		units.HeadSources = append(units.HeadSources, u.GetHeadSource())
	}
	if err := q.UpsertUnits(ctx, units); err != nil {
		return err
	}
	if err := q.DeactivateMissingUnits(ctx, units.Ids); err != nil {
		return err
	}

	people := db.UpsertEmployeesParams{}
	for _, e := range snapshot.GetEmployees() {
		people.UserIds = append(people.UserIds, e.GetUserId())
		people.Usernames = append(people.Usernames, e.GetUsername())
		people.FullNames = append(people.FullNames, e.GetFullName())
		people.Emails = append(people.Emails, e.GetEmail())
		people.Titles = append(people.Titles, e.GetTitle())
		people.UnitIds = append(people.UnitIds, e.GetUnitId())
	}
	if err := q.UpsertEmployees(ctx, people); err != nil {
		return err
	}
	if err := q.DeactivateMissingEmployees(ctx, people.UserIds); err != nil {
		return err
	}

	roleIDs := []string{}
	for _, r := range snapshot.GetRoles() {
		roleIDs = append(roleIDs, r.GetId())
		members := r.GetUserIds()
		if members == nil {
			members = []string{}
		}
		if err := q.UpsertRole(ctx, db.UpsertRoleParams{ID: r.GetId(), Name: r.GetName(), UserIds: members}); err != nil {
			return err
		}
	}
	return q.DeleteMissingRoles(ctx, roleIDs)
}

// SyncLDAP makes auth read LDAP now, then refreshes the copy.
func (p *Projection) SyncLDAP(ctx context.Context) (*PullResult, error) {
	if err := p.auth.SyncLDAP(ctx); err != nil {
		return nil, err
	}
	return p.Pull(ctx)
}

// SetHead assigns a unit's head by hand; an empty userID restores the LDAP one.
func (p *Projection) SetHead(ctx context.Context, unitID, userID, actorID string) error {
	if err := p.auth.SetUnitHead(ctx, unitID, userID, actorID); err != nil {
		return err
	}
	_, err := p.Pull(ctx)
	return err
}

// EnsureEmployee pulls once when a signed-in account is not in the copy yet.
func (p *Projection) EnsureEmployee(ctx context.Context, userID string) error {
	known, err := p.db.IsActiveEmployee(ctx, userID)
	if err != nil || known {
		return err
	}
	p.mu.Lock()
	if time.Since(p.lastPull) >= minPullGap {
		p.lastPull = time.Now()
		_, err = p.Pull(ctx)
	}
	p.mu.Unlock()
	if err != nil {
		return err
	}
	if known, err = p.db.IsActiveEmployee(ctx, userID); err != nil {
		return err
	}
	if !known {
		return apperr.Forbidden("Tài khoản chưa có trong danh bạ")
	}
	return nil
}
