package directory_test

import (
	"context"
	"testing"

	"auth-svc/internal/directory"
	"auth-svc/internal/directory/mock"
	"auth-svc/pkg/log"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewServiceWiresEveryStore(t *testing.T) {
	ctx := context.Background()
	s := directory.NewService(&log.MockLogger{}, fixedID{},
		&mock.User{ListFunc: func(context.Context, directory.ListParams) ([]directory.User, int64, error) {
			return []directory.User{{ID: "user"}}, 1, nil
		}},
		&mock.Role{ListFunc: func(context.Context, directory.ListParams) ([]directory.Role, int64, error) {
			return []directory.Role{{ID: "role"}}, 1, nil
		}},
		&mock.Permission{ListFunc: func(context.Context, directory.ListParams) ([]directory.Permission, int64, error) {
			return []directory.Permission{{ID: "permission"}}, 1, nil
		}},
		&mock.Department{ListFunc: func(context.Context, directory.ListParams) ([]directory.Department, int64, error) {
			return []directory.Department{{ID: "department"}}, 1, nil
		}},
	)

	users, err := s.ListUsers(ctx, 0, 0, "")
	require.NoError(t, err)
	assert.Equal(t, []directory.User{{ID: "user"}}, users.Items)

	roles, err := s.ListRoles(ctx, 0, 0, "")
	require.NoError(t, err)
	assert.Equal(t, []directory.Role{{ID: "role"}}, roles.Items)

	permissions, err := s.ListPermissions(ctx, 0, 0, "")
	require.NoError(t, err)
	assert.Equal(t, []directory.Permission{{ID: "permission"}}, permissions.Items)

	departments, err := s.ListDepartments(ctx, 0, 0, "")
	require.NoError(t, err)
	assert.Equal(t, []directory.Department{{ID: "department"}}, departments.Items)
}

func TestUpdateUserUsesUserStore(t *testing.T) {
	var updated directory.UpdateUserParams
	s := newService(&mock.User{UpdateFunc: func(_ context.Context, in directory.UpdateUserParams) error {
		updated = in
		return nil
	}})
	name := "Nguyen An"

	user, err := s.UpdateUser(context.Background(), directory.UpdateUserInput{ID: "1", FullName: &name})

	require.NoError(t, err)
	assert.Equal(t, "1", user.ID)
	assert.Equal(t, directory.UpdateUserParams{ID: "1", FullName: &name}, updated)
}
