// Package org holds the copy of the organisation this service resolves approvers from.
package org

import (
	"context"
	"slices"

	"service-request/gen/db"
)

var UnitTypes = []string{"COMPANY", "BOARD", "DEPARTMENT", "CENTER", "BRANCH", "TEAM"}

type Ref struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Person struct {
	UserID   string `json:"user_id"`
	Username string `json:"username"`
	FullName string `json:"full_name"`
	Title    string `json:"title"`
	Unit     *Ref   `json:"unit"`
}

type Unit struct {
	ID         string
	ParentID   string
	Name       string
	Type       string
	HeadUserID string
	HeadSource string
	Active     bool
}

type Employee struct {
	UserID   string
	Username string
	FullName string
	Email    string
	Title    string
	UnitID   string
	Active   bool
}

type Role struct {
	ID      string
	Name    string
	UserIDs []string
}

// Directory is one consistent reading of the organisation. Slices keep the display order.
type Directory struct {
	Units     []Unit
	Employees []Employee
	Roles     []Role

	units     map[string]Unit
	employees map[string]Employee
	roles     map[string]Role
}

func New(units []Unit, employees []Employee, roles []Role) *Directory {
	d := &Directory{
		Units: units, Employees: employees, Roles: roles,
		units:     make(map[string]Unit, len(units)),
		employees: make(map[string]Employee, len(employees)),
		roles:     make(map[string]Role, len(roles)),
	}
	for _, u := range units {
		d.units[u.ID] = u
	}
	for _, e := range employees {
		d.employees[e.UserID] = e
	}
	for _, r := range roles {
		d.roles[r.ID] = r
	}
	return d
}

func Load(ctx context.Context, q *db.Queries) (*Directory, error) {
	unitRows, err := q.ListUnits(ctx)
	if err != nil {
		return nil, err
	}
	employeeRows, err := q.ListEmployees(ctx)
	if err != nil {
		return nil, err
	}
	roleRows, err := q.ListRoles(ctx)
	if err != nil {
		return nil, err
	}
	units := make([]Unit, 0, len(unitRows))
	for _, u := range unitRows {
		units = append(units, Unit{
			ID: u.ID, ParentID: deref(u.ParentID), Name: u.Name, Type: u.UnitType,
			HeadUserID: deref(u.HeadUserID), HeadSource: deref(u.HeadSource), Active: u.IsActive,
		})
	}
	employees := make([]Employee, 0, len(employeeRows))
	for _, e := range employeeRows {
		employees = append(employees, Employee{
			UserID: e.UserID, Username: e.Username, FullName: e.FullName, Email: e.Email,
			Title: e.Title, UnitID: deref(e.UnitID), Active: e.IsActive,
		})
	}
	roles := make([]Role, 0, len(roleRows))
	for _, r := range roleRows {
		roles = append(roles, Role{ID: r.ID, Name: r.Name, UserIDs: r.UserIds})
	}
	return New(units, employees, roles), nil
}

func (d *Directory) Unit(id string) (Unit, bool) { u, ok := d.units[id]; return u, ok }

func (d *Directory) Employee(id string) (Employee, bool) { e, ok := d.employees[id]; return e, ok }

func (d *Directory) Role(id string) (Role, bool) { r, ok := d.roles[id]; return r, ok }

func (d *Directory) IsActive(userID string) bool { return d.employees[userID].Active }

func (d *Directory) UnitRef(id string) *Ref {
	u, ok := d.units[id]
	if !ok {
		return nil
	}
	return &Ref{ID: u.ID, Name: u.Name}
}

// Name is what people see; accounts without a full name show their username.
func (d *Directory) Name(userID string) string {
	e, ok := d.employees[userID]
	if !ok {
		return userID
	}
	if e.FullName == "" {
		return e.Username
	}
	return e.FullName
}

func (d *Directory) Person(userID string) Person {
	e := d.employees[userID]
	return Person{UserID: userID, Username: e.Username, FullName: d.Name(userID), Title: e.Title, Unit: d.UnitRef(e.UnitID)}
}

func (d *Directory) PersonOrNil(userID *string) *Person {
	if userID == nil || *userID == "" {
		return nil
	}
	p := d.Person(*userID)
	return &p
}

// Chain lists the unit and everything above it, closest first.
func (d *Directory) Chain(unitID string) []Unit {
	var chain []Unit
	for len(chain) <= len(d.units) { // a cycle in the data must not hang the caller
		u, ok := d.units[unitID]
		if !ok {
			break
		}
		chain = append(chain, u)
		unitID = u.ParentID
	}
	return chain
}

// Head returns the active head of an active unit, or "".
func (d *Directory) Head(unitID string) string {
	u := d.units[unitID]
	if !u.Active || !d.IsActive(u.HeadUserID) {
		return ""
	}
	return u.HeadUserID
}

func (d *Directory) HeadedUnits(userID string) []string {
	ids := []string{}
	for _, u := range d.Units {
		if d.Head(u.ID) == userID {
			ids = append(ids, u.ID)
		}
	}
	return ids
}

// WorkUnits lists the units whose queue the user serves: their own unit, those above it and those they head.
func (d *Directory) WorkUnits(userID string) []string {
	ids := d.HeadedUnits(userID)
	for _, u := range d.Chain(d.employees[userID].UnitID) {
		if !slices.Contains(ids, u.ID) {
			ids = append(ids, u.ID)
		}
	}
	return ids
}

// Within lists the given units and everything below them, closed units included.
func (d *Directory) Within(rootIDs []string) []string {
	ids := []string{}
	for _, u := range d.Units {
		if slices.ContainsFunc(d.Chain(u.ID), func(above Unit) bool { return slices.Contains(rootIDs, above.ID) }) {
			ids = append(ids, u.ID)
		}
	}
	return ids
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
