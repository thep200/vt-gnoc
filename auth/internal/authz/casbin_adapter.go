package authz

import (
	"context"
	"fmt"

	"auth-svc/internal/authz/policy"

	"github.com/casbin/casbin/v3/model"
	"github.com/casbin/casbin/v3/persist"
)

type rbacAdapter struct {
	source policy.Source
}

var _ persist.Adapter = (*rbacAdapter)(nil)

func (a *rbacAdapter) LoadPolicy(model model.Model) error {
	// Context
	ctx := context.Background()

	// Get policy from source
	policy, err := a.source.GetPolicy(ctx)
	if err != nil {
		return err
	}

	// Load user-role policies
	for _, ur := range policy.UserRole {
		line := fmt.Sprintf("g, user:%s, role:%s", ur.UserID, ur.RoleID)
		if err := persist.LoadPolicyLine(line, model); err != nil {
			return err
		}
	}

	// Load role-permission policies
	for _, rp := range policy.RolePermission {
		line := fmt.Sprintf("p, role:%s, %s", rp.RoleID, rp.Permission)
		if err := persist.LoadPolicyLine(line, model); err != nil {
			return err
		}
	}

	return nil
}

func (a *rbacAdapter) SavePolicy(model model.Model) error                         { return nil }
func (a *rbacAdapter) AddPolicy(sec string, ptype string, rule []string) error    { return nil }
func (a *rbacAdapter) RemovePolicy(sec string, ptype string, rule []string) error { return nil }
func (a *rbacAdapter) RemoveFilteredPolicy(sec string, ptype string, fieldIndex int, fieldValues ...string) error {
	return nil
}
