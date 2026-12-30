package http

import (
	"context"
	"errors"
	"slices"
	"strings"

	"auth-svc/internal/authz"
	"auth-svc/internal/authz/policy"
	"auth-svc/internal/directory"
	"auth-svc/pkg/app"
	"auth-svc/pkg/log"

	"github.com/gofiber/fiber/v3"
)

type DirectoryHandler struct {
	directory *directory.Service
	responder *app.FbResponder
	guard     fiber.Handler
	selfGuard fiber.Handler
	ploader   policy.Loader
	logger    log.Logger
}

var _ Handler = (*DirectoryHandler)(nil)

func NewDirectoryHandler(
	directorysvc *directory.Service,
	responder *app.FbResponder,
	guard, selfGuard fiber.Handler,
	ploader policy.Loader,
	logger log.Logger,
) *DirectoryHandler {
	return &DirectoryHandler{
		directory: directorysvc,
		responder: responder,
		guard:     guard,
		selfGuard: selfGuard,
		ploader:   ploader,
		logger:    logger,
	}
}

func (h *DirectoryHandler) Handle(r fiber.Router) {
	g := r.Group("/api/v1")
	g.Get("/users/:id/permissions", h.selfGuard, h.getUserPermissions)

	users := g.Group("/users", h.guard)
	users.Get("/", h.listUsers)
	users.Post("/", h.createUser)
	users.Get("/:id", h.getUser)
	users.Patch("/:id", h.updateUser)
	users.Delete("/:id", h.deleteUser)
	users.Put("/:id/password", h.resetPassword)
	users.Put("/:id/password/change", h.changePassword)
	users.Put("/:id/department", h.assignDepartment)
	users.Put("/:id/roles", h.assignRoles)

	roles := g.Group("/roles", h.guard)
	roles.Get("/", h.listRoles)
	roles.Post("/", h.createRole)
	roles.Get("/:id", h.getRole)
	roles.Patch("/:id", h.updateRole)
	roles.Delete("/:id", h.deleteRole)
	roles.Get("/:id/permissions", h.getRolePermissions)
	roles.Put("/:id/permissions", h.setRolePermissions)
	roles.Post("/:id/permissions", h.addRolePermissions)
	roles.Delete("/:id/permissions", h.removeRolePermissions)

	permissions := g.Group("/permissions", h.guard)
	permissions.Get("/", h.listPermissions)
	permissions.Post("/", h.createPermission)
	permissions.Get("/:id", h.getPermission)
	permissions.Patch("/:id", h.updatePermission)
	permissions.Delete("/:id", h.deletePermission)

	departments := g.Group("/departments", h.guard)
	departments.Get("/", h.listDepartments)
	departments.Post("/", h.createDepartment)
	departments.Get("/:id", h.getDepartment)
	departments.Patch("/:id", h.updateDepartment)
	departments.Delete("/:id", h.deleteDepartment)
}

// ---------- request DTOs ----------

type createUserRequest struct {
	Email          string   `json:"email"`
	Username       string   `json:"username"`
	FullName       string   `json:"full_name"`
	Password       string   `json:"password"`
	Status         string   `json:"status"`
	MustChangePass *bool    `json:"must_change_pass"`
	DepartmentID   string   `json:"department_id"`
	RoleIDs        []string `json:"role_ids"`
}

type updateUserRequest struct {
	Email    *string `json:"email"`
	FullName *string `json:"full_name"`
	Status   *string `json:"status"`
}

type resetPasswordRequest struct {
	NewPassword string `json:"new_password"`
}

type changePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type assignDepartmentRequest struct {
	DepartmentID string `json:"department_id"`
}

type assignRolesRequest struct {
	RoleIDs []string `json:"role_ids"`
}

type createRoleRequest struct {
	Name          string   `json:"name"`
	Description   string   `json:"description"`
	PermissionIDs []string `json:"permission_ids"`
}

type updateNamedRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type rolePermissionsRequest struct {
	PermissionIDs []string `json:"permission_ids"`
}

type createPermissionRequest struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

type updatePermissionRequest struct {
	Code        *string `json:"code"`
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type createDepartmentRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (h *DirectoryHandler) notifyPolicyChange(ctx context.Context) {
	if err := h.ploader.Load(ctx); err != nil {
		h.logger.Error(ctx, "notify policy change", "error", err)
	}
}

// ---------- users ----------

func (h *DirectoryHandler) listUsers(c fiber.Ctx) error {
	limit, offset, query := pagination(c)
	page, err := h.directory.ListUsers(c.Context(), limit, offset, query)
	return h.respond(c, page, err)
}

func (h *DirectoryHandler) createUser(c fiber.Ctx) error {
	var req createUserRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	mustChangePass := true
	if req.MustChangePass != nil {
		mustChangePass = *req.MustChangePass
	}
	user, err := h.directory.CreateUser(c.Context(), directory.CreateUserInput{
		Email:          req.Email,
		Username:       req.Username,
		FullName:       req.FullName,
		Password:       req.Password,
		Status:         req.Status,
		MustChangePass: mustChangePass,
		DepartmentID:   req.DepartmentID,
		RoleIDs:        req.RoleIDs,
	})
	h.notifyPolicyChange(c.Context())
	return h.respond(c, user, err)
}

func (h *DirectoryHandler) getUser(c fiber.Ctx) error {
	user, err := h.directory.GetUser(c.Context(), c.Params("id"))
	return h.respond(c, user, err)
}

func (h *DirectoryHandler) updateUser(c fiber.Ctx) error {
	var req updateUserRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	if h.isSelf(c) && req.Status != nil && *req.Status != directory.UserStatusActive {
		return h.responder.Bad(c, errSelfLockout)
	}
	user, err := h.directory.UpdateUser(c.Context(), directory.UpdateUserInput{
		ID:       c.Params("id"),
		Email:    req.Email,
		FullName: req.FullName,
		Status:   req.Status,
	})
	h.notifyPolicyChange(c.Context())
	return h.respond(c, user, err)
}

func (h *DirectoryHandler) deleteUser(c fiber.Ctx) error {
	if h.isSelf(c) {
		return h.responder.Bad(c, errSelfLockout)
	}
	h.notifyPolicyChange(c.Context())
	return h.respond(c, nil, h.directory.DeleteUser(c.Context(), c.Params("id")))
}

func (h *DirectoryHandler) resetPassword(c fiber.Ctx) error {
	var req resetPasswordRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	return h.respond(c, nil, h.directory.ResetPassword(c.Context(), c.Params("id"), req.NewPassword))
}

func (h *DirectoryHandler) changePassword(c fiber.Ctx) error {
	var req changePasswordRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	return h.respond(c, nil, h.directory.ChangePassword(c.Context(), c.Params("id"), req.OldPassword, req.NewPassword))
}

func (h *DirectoryHandler) assignDepartment(c fiber.Ctx) error {
	var req assignDepartmentRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	user, err := h.directory.AssignDepartment(c.Context(), c.Params("id"), req.DepartmentID)
	return h.respond(c, user, err)
}

func (h *DirectoryHandler) assignRoles(c fiber.Ctx) error {
	var req assignRolesRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	if h.isSelf(c) && !slices.Contains(req.RoleIDs, authz.RoleSuperAdmin) {
		return h.responder.Bad(c, errSelfLockout)
	}
	user, err := h.directory.AssignRoles(c.Context(), c.Params("id"), req.RoleIDs)
	h.notifyPolicyChange(c.Context())
	return h.respond(c, user, err)
}

func (h *DirectoryHandler) getUserPermissions(c fiber.Ctx) error {
	codes, err := h.directory.GetUserPermissions(c.Context(), c.Params("id"))
	if codes == nil {
		codes = []string{}
	}
	return h.respond(c, codes, err)
}

// ---------- roles ----------

func (h *DirectoryHandler) listRoles(c fiber.Ctx) error {
	limit, offset, query := pagination(c)
	page, err := h.directory.ListRoles(c.Context(), limit, offset, query)
	return h.respond(c, page, err)
}

func (h *DirectoryHandler) createRole(c fiber.Ctx) error {
	var req createRoleRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	role, err := h.directory.CreateRole(c.Context(), directory.CreateRoleInput{
		Name:          req.Name,
		Description:   req.Description,
		PermissionIDs: req.PermissionIDs,
	})
	h.notifyPolicyChange(c.Context())
	return h.respond(c, role, err)
}

func (h *DirectoryHandler) getRole(c fiber.Ctx) error {
	role, err := h.directory.GetRole(c.Context(), c.Params("id"))
	return h.respond(c, role, err)
}

func (h *DirectoryHandler) updateRole(c fiber.Ctx) error {
	var req updateNamedRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	role, err := h.directory.UpdateRole(c.Context(), directory.UpdateRoleInput{
		ID:          c.Params("id"),
		Name:        req.Name,
		Description: req.Description,
	})
	h.notifyPolicyChange(c.Context())
	return h.respond(c, role, err)
}

func (h *DirectoryHandler) deleteRole(c fiber.Ctx) error {
	_, err := h.directory.GetRole(c.Context(), c.Params("id"))
	h.notifyPolicyChange(c.Context())
	return h.respond(c, nil, err)
}

func (h *DirectoryHandler) getRolePermissions(c fiber.Ctx) error {
	permissions, err := h.directory.GetRolePermissions(c.Context(), c.Params("id"))
	return h.respond(c, permissions, err)
}

func (h *DirectoryHandler) setRolePermissions(c fiber.Ctx) error {
	return h.changeRolePermissions(c, h.directory.SetRolePermissions)
}

func (h *DirectoryHandler) addRolePermissions(c fiber.Ctx) error {
	err := h.changeRolePermissions(c, h.directory.AddRolePermissions)
	h.notifyPolicyChange(c.Context())
	return err
}

func (h *DirectoryHandler) removeRolePermissions(c fiber.Ctx) error {
	err := h.changeRolePermissions(c, h.directory.RemoveRolePermissions)
	h.notifyPolicyChange(c.Context())
	return err
}

func (h *DirectoryHandler) changeRolePermissions(
	c fiber.Ctx,
	fn func(ctx context.Context, roleID string, permissionIDs []string) ([]directory.Permission, error),
) error {
	var req rolePermissionsRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	permissions, err := fn(c.Context(), c.Params("id"), req.PermissionIDs)
	h.notifyPolicyChange(c.Context())
	return h.respond(c, permissions, err)
}

// ---------- permissions ----------

func (h *DirectoryHandler) listPermissions(c fiber.Ctx) error {
	limit, offset, query := pagination(c)
	page, err := h.directory.ListPermissions(c.Context(), limit, offset, query)
	return h.respond(c, page, err)
}

func (h *DirectoryHandler) createPermission(c fiber.Ctx) error {
	var req createPermissionRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	permission, err := h.directory.CreatePermission(c.Context(), directory.CreatePermissionInput{
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	})
	h.notifyPolicyChange(c.Context())
	return h.respond(c, permission, err)
}

func (h *DirectoryHandler) getPermission(c fiber.Ctx) error {
	permission, err := h.directory.GetPermission(c.Context(), c.Params("id"))
	return h.respond(c, permission, err)
}

func (h *DirectoryHandler) updatePermission(c fiber.Ctx) error {
	var req updatePermissionRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	permission, err := h.directory.UpdatePermission(c.Context(), directory.UpdatePermissionInput{
		ID:          c.Params("id"),
		Code:        req.Code,
		Name:        req.Name,
		Description: req.Description,
	})
	h.notifyPolicyChange(c.Context())
	return h.respond(c, permission, err)
}

func (h *DirectoryHandler) deletePermission(c fiber.Ctx) error {
	err := h.directory.DeletePermission(c.Context(), c.Params("id"))
	h.notifyPolicyChange(c.Context())
	return h.respond(c, nil, err)
}

// ---------- departments ----------

func (h *DirectoryHandler) listDepartments(c fiber.Ctx) error {
	limit, offset, query := pagination(c)
	page, err := h.directory.ListDepartments(c.Context(), limit, offset, query)
	return h.respond(c, page, err)
}

func (h *DirectoryHandler) createDepartment(c fiber.Ctx) error {
	var req createDepartmentRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	department, err := h.directory.CreateDepartment(c.Context(), directory.CreateDepartmentInput{
		Name:        req.Name,
		Description: req.Description,
	})
	return h.respond(c, department, err)
}

func (h *DirectoryHandler) getDepartment(c fiber.Ctx) error {
	department, err := h.directory.GetDepartment(c.Context(), c.Params("id"))
	return h.respond(c, department, err)
}

func (h *DirectoryHandler) updateDepartment(c fiber.Ctx) error {
	var req updateNamedRequest
	if err := c.Bind().JSON(&req); err != nil {
		return h.responder.Bad(c, err)
	}
	department, err := h.directory.UpdateDepartment(c.Context(), directory.UpdateDepartmentInput{
		ID:          c.Params("id"),
		Name:        req.Name,
		Description: req.Description,
	})
	return h.respond(c, department, err)
}

func (h *DirectoryHandler) deleteDepartment(c fiber.Ctx) error {
	return h.respond(c, nil, h.directory.DeleteDepartment(c.Context(), c.Params("id")))
}

// ---------- helpers ----------

// errSelfLockout stops the operator from removing their own super_admin access.
var errSelfLockout = errors.New("cannot delete, deactivate or drop super_admin from your own account")

func (h *DirectoryHandler) isSelf(c fiber.Ctx) bool {
	id := currentUserID(c)
	return id != "" && id == c.Params("id")
}

func (h *DirectoryHandler) respond(c fiber.Ctx, data any, err error) error {
	if err != nil {
		return h.responder.Bad(c, err)
	}
	return h.responder.Success(c, data)
}

// pagination reads ?limit, ?offset and the free-text ?q filter.
func pagination(c fiber.Ctx) (int, int, string) {
	return fiber.Query(c, "limit", 0), fiber.Query(c, "offset", 0), strings.TrimSpace(c.Query("q"))
}
