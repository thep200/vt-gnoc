package org

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"auth-svc/config"
	"auth-svc/gen/db/oauthqr"
	"auth-svc/internal/database"
	"auth-svc/internal/directory"
	"auth-svc/pkg/app"
	"auth-svc/pkg/log"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	SourceLDAP   = "ldap"
	SourceManual = "manual"

	// lockedPassword is not a bcrypt hash, so no password ever matches it.
	lockedPassword = "!"
)

var (
	ErrTooManyRemoved = errors.New("org: the directory lost too many entries, nothing was changed")
	ErrCycle          = errors.New("org: a unit cannot be placed under itself")
	ErrManagedByLDAP  = errors.New("org: this unit is managed by LDAP")
)

type Unit struct {
	ID         string `json:"id"`
	ParentID   string `json:"parent_id"`
	Name       string `json:"name"`
	Type       string `json:"unit_type"`
	Source     string `json:"source"`
	HeadUserID string `json:"head_user_id"`
	HeadSource string `json:"head_source"`
}

type Employee struct {
	UserID   string
	Username string
	FullName string
	Email    string
	Title    string
	UnitID   string
}

type Role struct {
	ID      string
	Name    string
	UserIDs []string
}

// Snapshot lists active units, users and role members.
type Snapshot struct {
	Units     []Unit
	Employees []Employee
	Roles     []Role
}

// Result summarises one synchronisation.
type Result struct {
	Units            int      `json:"units"`
	Users            int      `json:"users"`
	UnitsDeactivated int      `json:"units_deactivated"`
	UsersDeactivated int      `json:"users_deactivated"`
	UnitsWithoutHead []string `json:"units_without_head"`
	SkippedUsers     []string `json:"skipped_users"`
}

type Service struct {
	cfg    config.OrgSync
	source Source
	db     *database.Auth
	idgen  app.IDGenerator
	logger log.Logger
}

func NewService(cfg config.OrgSync, source Source, db *database.Auth, idgen app.IDGenerator, logger log.Logger) *Service {
	return &Service{cfg: cfg, source: source, db: db, idgen: idgen, logger: logger}
}

// RunPeriodically synchronises now and then at every interval until ctx ends.
func (s *Service) RunPeriodically(ctx context.Context) {
	if s.cfg.IntervalSeconds == 0 {
		return
	}
	ticker := time.NewTicker(time.Duration(s.cfg.IntervalSeconds) * time.Second)
	defer ticker.Stop()
	for {
		// Sync logs and records its own failures; the next tick retries.
		_, _ = s.Sync(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

// Sync copies the LDAP organisation. It changes everything or nothing.
func (s *Service) Sync(ctx context.Context) (*Result, error) {
	started := time.Now()
	result, err := s.sync(ctx)

	run := oauthqr.InsertSyncRunParams{
		StartedAt: pgtype.Timestamptz{Time: started, Valid: true},
		Status:    "success",
	}
	if err != nil {
		run.Status, run.Error = "failed", err.Error()
		s.logger.Error(ctx, "organisation sync failed", "error", err)
	} else {
		run.Units, run.Users = int32(result.Units), int32(result.Users)
		run.UnitsDeactivated, run.UsersDeactivated = int32(result.UnitsDeactivated), int32(result.UsersDeactivated)
		run.UnitsWithoutHead = int32(len(result.UnitsWithoutHead))
		if len(result.UnitsWithoutHead) > 0 {
			s.logger.Warn(ctx, "units without a head", "units", strings.Join(result.UnitsWithoutHead, "; "))
		}
		if len(result.SkippedUsers) > 0 {
			s.logger.Warn(ctx, "ldap users skipped, a local account owns the username", "usernames", strings.Join(result.SkippedUsers, "; "))
		}
	}
	if recordErr := s.db.Querier().InsertSyncRun(ctx, run); recordErr != nil {
		s.logger.Error(ctx, "failed to record organisation sync", "error", recordErr)
	}
	return result, err
}

func (s *Service) sync(ctx context.Context) (*Result, error) {
	entries, err := s.source.Read(ctx)
	if err != nil {
		return nil, err
	}
	layout, err := BuildLayout(entries, Rules{
		LeaderUnitPrefixes: s.cfg.LeaderUnitPrefixes,
		HeadTitlePrefixes:  s.cfg.HeadTitlePrefixes,
	})
	if err != nil {
		return nil, err
	}

	var result *Result
	err = s.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if err := q.LockOrg(ctx); err != nil {
			return err
		}
		result, err = s.apply(ctx, q, layout)
		return err
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Service) apply(ctx context.Context, q *oauthqr.Queries, layout *Layout) (*Result, error) {
	result := &Result{}
	unitIDs, err := s.applyUnits(ctx, q, layout, result)
	if err != nil {
		return nil, fmt.Errorf("apply units: %w", err)
	}
	userIDs, err := s.applyPeople(ctx, q, layout, unitIDs, result)
	if err != nil {
		return nil, fmt.Errorf("apply people: %w", err)
	}
	if err := applyHeads(ctx, q, layout, unitIDs, userIDs); err != nil {
		return nil, fmt.Errorf("apply heads: %w", err)
	}

	units, err := q.ListOrgUnits(ctx)
	if err != nil {
		return nil, err
	}
	for _, u := range units {
		if u.IsActive && u.HeadUserID == "" {
			result.UnitsWithoutHead = append(result.UnitsWithoutHead, u.Name)
		}
	}
	return result, nil
}

// applyUnits returns the unit id of every external id.
func (s *Service) applyUnits(ctx context.Context, q *oauthqr.Queries, layout *Layout, result *Result) (map[string]string, error) {
	rows, err := q.ListOrgUnits(ctx)
	if err != nil {
		return nil, err
	}
	ids := make(map[string]string, len(layout.Units))
	active := map[string]string{} // external id -> id
	for _, r := range rows {
		if r.Source != SourceLDAP || r.ExternalID == nil {
			continue
		}
		ids[*r.ExternalID] = r.ID
		if r.IsActive {
			active[*r.ExternalID] = r.ID
		}
	}

	before := len(active)
	for _, u := range layout.Units {
		delete(active, u.ExternalID)
	}
	if err := s.checkDrop("units", before, len(active), len(layout.Units)); err != nil {
		return nil, err
	}

	for _, u := range layout.Units {
		if ids[u.ExternalID] == "" {
			if ids[u.ExternalID], err = s.idgen.Gen(); err != nil {
				return nil, err
			}
		}
		if err := q.UpsertLDAPUnit(ctx, oauthqr.UpsertLDAPUnitParams{
			ID: ids[u.ExternalID], Name: u.Name, UnitType: u.Type, ExternalID: &u.ExternalID,
		}); err != nil {
			return nil, err
		}
	}
	// Parents need every unit to exist first.
	for _, u := range layout.Units {
		if _, err := q.SetUnitParent(ctx, oauthqr.SetUnitParentParams{ID: ids[u.ExternalID], ParentID: optional(ids[u.ParentID])}); err != nil {
			return nil, err
		}
	}
	if err := q.DeactivateUnits(ctx, values(active)); err != nil {
		return nil, err
	}
	result.Units, result.UnitsDeactivated = len(layout.Units), len(active)
	return ids, nil
}

// applyPeople returns the user id of every synchronised username.
func (s *Service) applyPeople(
	ctx context.Context, q *oauthqr.Queries, layout *Layout, unitIDs map[string]string, result *Result,
) (map[string]string, error) {
	rows, err := q.ListOrgMembers(ctx)
	if err != nil {
		return nil, err
	}
	existing := make(map[string]oauthqr.ListOrgMembersRow, len(rows))
	emails := make(map[string]string, len(rows)) // email -> username
	gone := map[string]string{}                  // username -> id
	for _, r := range rows {
		existing[r.Username] = r
		if r.Source != directory.UserSourceLDAP {
			if r.Email != nil {
				emails[*r.Email] = r.Username
			}
			continue
		}
		if r.Status == directory.UserStatusActive {
			gone[r.Username] = r.ID
		}
	}

	before := len(gone)
	for _, p := range layout.People {
		delete(gone, p.Username)
	}
	if err := s.checkDrop("users", before, len(gone), len(layout.People)); err != nil {
		return nil, err
	}

	// Emails are unique: free the ones that change hands before writing the new owners.
	var release []string
	ids := make(map[string]string, len(layout.People))
	people := make([]LayoutPerson, 0, len(layout.People))
	for _, p := range layout.People {
		current, known := existing[p.Username]
		if known && current.Source != directory.UserSourceLDAP {
			result.SkippedUsers = append(result.SkippedUsers, p.Username)
			continue
		}
		if owner, taken := emails[p.Email]; taken && p.Email != "" {
			s.logger.Warn(ctx, "ldap email dropped, another account uses it", "username", p.Username, "owner", owner)
			p.Email = ""
		} else if p.Email != "" {
			emails[p.Email] = p.Username
		}
		if known {
			ids[p.Username] = current.ID
			if current.Email != nil && *current.Email != p.Email {
				release = append(release, current.ID)
			}
		} else if ids[p.Username], err = s.idgen.Gen(); err != nil {
			return nil, err
		}
		people = append(people, p)
	}
	for _, r := range rows {
		if _, synced := ids[r.Username]; !synced && r.Email != nil && r.Source == directory.UserSourceLDAP && emails[*r.Email] != "" {
			release = append(release, r.ID)
		}
	}
	if err := q.ClearUserEmails(ctx, release); err != nil {
		return nil, err
	}

	for _, p := range people {
		id := ids[p.Username]
		if err := q.UpsertLDAPUser(ctx, oauthqr.UpsertLDAPUserParams{
			ID: id, Email: optional(p.Email), Username: p.Username, FullName: optional(p.FullName), Password: lockedPassword,
		}); err != nil {
			return nil, fmt.Errorf("user %q: %w", p.Username, err)
		}
		if err := q.DeleteUserDepartments(ctx, id); err != nil {
			return nil, err
		}
		if unit := unitIDs[p.UnitID]; unit != "" {
			if err := q.InsertPrimaryDepartment(ctx, oauthqr.InsertPrimaryDepartmentParams{
				UserID: id, DepartmentID: unit, PositionTitle: p.Title,
			}); err != nil {
				return nil, err
			}
		}
	}
	if err := q.DeactivateUsers(ctx, values(gone)); err != nil {
		return nil, err
	}
	result.Users, result.UsersDeactivated = len(people), len(gone)
	return ids, nil
}

func applyHeads(ctx context.Context, q *oauthqr.Queries, layout *Layout, unitIDs, userIDs map[string]string) error {
	rows, err := q.ListOpenLDAPHeads(ctx)
	if err != nil {
		return err
	}
	current := make(map[string]string, len(rows))
	for _, r := range rows {
		current[r.DepartmentID] = r.UserID
	}
	wanted := make(map[string]string, len(layout.Units))
	for _, u := range layout.Units {
		if head := userIDs[u.Head]; head != "" {
			wanted[unitIDs[u.ExternalID]] = head
		}
	}
	for unit, user := range current {
		if wanted[unit] != user {
			if _, err := q.CloseHead(ctx, oauthqr.CloseHeadParams{DepartmentID: unit, Source: SourceLDAP}); err != nil {
				return err
			}
		}
	}
	for unit, user := range wanted {
		if current[unit] != user {
			if err := q.InsertHead(ctx, oauthqr.InsertHeadParams{DepartmentID: unit, UserID: user, Source: SourceLDAP}); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) checkDrop(what string, before, removed, incoming int) error {
	if incoming == 0 || (before > 0 && removed*100 > before*s.cfg.MaxDropPercent) {
		return fmt.Errorf("%w: %d of %d %s are missing (%d found)", ErrTooManyRemoved, removed, before, what, incoming)
	}
	return nil
}

// Units returns the active organisation tree as a flat list.
func (s *Service) Units(ctx context.Context) ([]Unit, error) {
	rows, err := s.db.Querier().ListOrgUnits(ctx)
	if err != nil {
		return nil, err
	}
	units := make([]Unit, 0, len(rows))
	for _, r := range rows {
		if !r.IsActive {
			continue
		}
		units = append(units, Unit{
			ID: r.ID, ParentID: value(r.ParentID), Name: r.Name, Type: r.UnitType, Source: r.Source,
			HeadUserID: r.HeadUserID, HeadSource: r.HeadSource,
		})
	}
	return units, nil
}

func (s *Service) Snapshot(ctx context.Context) (*Snapshot, error) {
	units, err := s.Units(ctx)
	if err != nil {
		return nil, err
	}
	out := &Snapshot{Units: units}

	members, err := s.db.Querier().ListOrgMembers(ctx)
	if err != nil {
		return nil, err
	}
	for _, m := range members {
		if m.Status != directory.UserStatusActive {
			continue
		}
		out.Employees = append(out.Employees, Employee{
			UserID: m.ID, Username: m.Username, FullName: value(m.FullName), Email: value(m.Email),
			Title: value(m.PositionTitle), UnitID: value(m.DepartmentID),
		})
	}

	roles, err := s.db.Querier().ListRoleMembers(ctx)
	if err != nil {
		return nil, err
	}
	index := map[string]int{}
	for _, r := range roles {
		i, ok := index[r.RoleID]
		if !ok {
			i = len(out.Roles)
			index[r.RoleID] = i
			out.Roles = append(out.Roles, Role{ID: r.RoleID, Name: r.RoleName})
		}
		if r.UserID != nil {
			out.Roles[i].UserIDs = append(out.Roles[i].UserIDs, *r.UserID)
		}
	}
	return out, nil
}

// SetManualHead assigns a head by hand; an empty userID hands the unit back to LDAP.
func (s *Service) SetManualHead(ctx context.Context, unitID, userID, actorID string) error {
	return s.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if err := q.LockOrg(ctx); err != nil {
			return err
		}
		unit, err := findUnit(ctx, q, unitID)
		if err != nil {
			return err
		}
		if !unit.IsActive {
			return fmt.Errorf("%w: the unit is no longer active", directory.ErrInvalidInput)
		}
		if userID != "" {
			user, err := q.GetUserByID(ctx, userID)
			if err != nil {
				return notFound(err)
			}
			if user.Status != directory.UserStatusActive {
				return fmt.Errorf("%w: the user is not active", directory.ErrInvalidInput)
			}
		}
		if _, err := q.CloseHead(ctx, oauthqr.CloseHeadParams{DepartmentID: unitID, Source: SourceManual}); err != nil {
			return err
		}
		if userID == "" {
			return nil
		}
		return q.InsertHead(ctx, oauthqr.InsertHeadParams{
			DepartmentID: unitID, UserID: userID, Source: SourceManual, AssignedBy: optional(actorID),
		})
	})
}

// SetParent moves a locally maintained unit; an empty parentID makes it a root.
func (s *Service) SetParent(ctx context.Context, unitID, parentID string) error {
	err := s.db.WithTx(ctx, func(q *oauthqr.Queries) error {
		if err := q.LockOrg(ctx); err != nil {
			return err
		}
		rows, err := q.ListOrgUnits(ctx)
		if err != nil {
			return err
		}
		parents := make(map[string]string, len(rows))
		sources := make(map[string]string, len(rows))
		for _, r := range rows {
			parents[r.ID], sources[r.ID] = value(r.ParentID), r.Source
		}
		if sources[unitID] == "" || (parentID != "" && sources[parentID] == "") {
			return directory.ErrNotFound
		}
		if sources[unitID] == SourceLDAP {
			return ErrManagedByLDAP
		}
		if isWithin(parents, parentID, unitID) {
			return ErrCycle
		}
		_, err = q.SetUnitParent(ctx, oauthqr.SetUnitParentParams{ID: unitID, ParentID: optional(parentID)})
		return err
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return fmt.Errorf("%w: a sibling unit has the same name", directory.ErrConflict)
	}
	return err
}

// isWithin reports whether unit equals ancestor or sits below it.
func isWithin(parents map[string]string, unit, ancestor string) bool {
	for steps := 0; unit != "" && steps <= len(parents); steps++ {
		if unit == ancestor {
			return true
		}
		unit = parents[unit]
	}
	return false
}
