package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yourusername/go-boilerplate/internal/role/entity"
	"github.com/yourusername/go-boilerplate/internal/role/usecase"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
	"github.com/yourusername/go-boilerplate/internal/shared/response"
	"github.com/yourusername/go-boilerplate/internal/shared/validator"
)

type RoleHandler struct {
	uc  usecase.RoleUsecase
	rdb *redis.Client
}

func NewRoleHandler(uc usecase.RoleUsecase, rdb *redis.Client) *RoleHandler {
	return &RoleHandler{uc: uc, rdb: rdb}
}

type createRoleRequest struct {
	Name        string   `json:"name"        validate:"required,min=2,max=50"`
	Permissions []string `json:"permissions" validate:"required"`
}

type updateRoleRequest struct {
	Name        string   `json:"name"        validate:"required,min=2,max=50"`
	Permissions []string `json:"permissions" validate:"required"`
}

// GetAll godoc
// @Summary      List all roles
// @Tags         roles
// @Produce      json
// @Success      200  {object}  response.Response[[]entity.Role]
// @Security     BearerAuth
// @Router       /roles [get]
func (h *RoleHandler) GetAll(c *gin.Context) {
	roles, err := h.uc.GetAll(c.Request.Context())
	if err != nil {
		response.InternalError(c, "failed to fetch roles")
		return
	}
	response.OK(c, "roles fetched successfully", roles)
}

// GetByID godoc
// @Summary      Get a role by ID
// @Tags         roles
// @Produce      json
// @Param        id   path      string  true  "Role ID"
// @Success      200  {object}  response.Response[entity.Role]
// @Failure      404  {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /roles/{id} [get]
func (h *RoleHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	role, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		if apperror.IsCode(err, "NOT_FOUND") {
			response.NotFound(c, "role not found")
			return
		}
		response.InternalError(c, "failed to fetch role")
		return
	}
	response.OK(c, "role fetched successfully", role)
}

// Create godoc
// @Summary      Create a new role
// @Tags         roles
// @Accept       json
// @Produce      json
// @Param        body  body      createRoleRequest  true  "Create role payload"
// @Success      201   {object}  response.Response[entity.Role]
// @Failure      400   {object}  response.Response[any]
// @Failure      409   {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /roles [post]
func (h *RoleHandler) Create(c *gin.Context) {
	var req createRoleRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	role, err := h.uc.Create(c.Request.Context(), entity.CreateRoleInput{
		Name:        req.Name,
		Permissions: req.Permissions,
	})
	if err != nil {
		if apperror.IsCode(err, "ALREADY_EXISTS") {
			response.Conflict(c, "role name already exists")
			return
		}
		response.InternalError(c, "failed to create role")
		return
	}
	response.Created(c, "role created successfully", role)
}

// Update godoc
// @Summary      Update a role (replaces full permissions array)
// @Tags         roles
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "Role ID"
// @Param        body  body      updateRoleRequest  true  "Update role payload"
// @Success      200   {object}  response.Response[entity.Role]
// @Failure      400   {object}  response.Response[any]
// @Failure      404   {object}  response.Response[any]
// @Failure      409   {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /roles/{id} [put]
func (h *RoleHandler) Update(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

	var req updateRoleRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	// Capture affected users before the update so we can invalidate their caches.
	affectedUserIDs, _ := h.uc.GetUserIDsByRoleID(ctx, id)

	role, err := h.uc.Update(ctx, entity.UpdateRoleInput{
		ID:          id,
		Name:        req.Name,
		Permissions: req.Permissions,
	})
	if err != nil {
		switch {
		case apperror.IsCode(err, "NOT_FOUND"):
			response.NotFound(c, "role not found")
		case apperror.IsCode(err, "ALREADY_EXISTS"):
			response.Conflict(c, "role name already exists")
		default:
			response.InternalError(c, "failed to update role")
		}
		return
	}

	for _, uid := range affectedUserIDs {
		_ = middleware.InvalidatePermissionCache(ctx, h.rdb, uid)
	}

	response.OK(c, "role updated successfully", role)
}

// Delete godoc
// @Summary      Delete a role by ID
// @Tags         roles
// @Produce      json
// @Param        id   path      string  true  "Role ID"
// @Success      200  {object}  response.Response[any]
// @Failure      403  {object}  response.Response[any]
// @Failure      404  {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /roles/{id} [delete]
func (h *RoleHandler) Delete(c *gin.Context) {
	ctx := c.Request.Context()
	id := c.Param("id")

	affectedUserIDs, _ := h.uc.GetUserIDsByRoleID(ctx, id)

	if err := h.uc.Delete(ctx, id); err != nil {
		switch {
		case apperror.IsCode(err, "NOT_FOUND"):
			response.NotFound(c, "role not found")
		case apperror.IsCode(err, "FORBIDDEN"):
			response.Forbidden(c, err.Error())
		default:
			response.InternalError(c, "failed to delete role")
		}
		return
	}

	for _, uid := range affectedUserIDs {
		_ = middleware.InvalidatePermissionCache(ctx, h.rdb, uid)
	}

	response.NoContent(c, "role deleted successfully")
}

// GetUserRoles godoc
// @Summary      Get all roles assigned to a user
// @Tags         roles
// @Produce      json
// @Param        user_id  path      string  true  "User ID"
// @Success      200      {object}  response.Response[[]entity.Role]
// @Security     BearerAuth
// @Router       /roles/users/{user_id} [get]
func (h *RoleHandler) GetUserRoles(c *gin.Context) {
	userID := c.Param("user_id")
	roles, err := h.uc.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		response.InternalError(c, "failed to fetch user roles")
		return
	}
	response.OK(c, "user roles fetched successfully", roles)
}

// AssignToUser godoc
// @Summary      Assign a role to a user
// @Tags         roles
// @Produce      json
// @Param        id       path      string  true  "Role ID"
// @Param        user_id  path      string  true  "User ID"
// @Success      200      {object}  response.Response[any]
// @Failure      404      {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /roles/{id}/users/{user_id} [post]
func (h *RoleHandler) AssignToUser(c *gin.Context) {
	ctx := c.Request.Context()
	roleID := c.Param("id")
	userID := c.Param("user_id")

	if err := h.uc.AssignToUser(ctx, userID, roleID); err != nil {
		if apperror.IsCode(err, "NOT_FOUND") {
			response.NotFound(c, "role not found")
			return
		}
		response.InternalError(c, "failed to assign role")
		return
	}

	_ = middleware.InvalidatePermissionCache(ctx, h.rdb, userID)

	response.NoContent(c, "role assigned successfully")
}

// RevokeFromUser godoc
// @Summary      Revoke a role from a user
// @Tags         roles
// @Produce      json
// @Param        id       path      string  true  "Role ID"
// @Param        user_id  path      string  true  "User ID"
// @Success      200      {object}  response.Response[any]
// @Failure      404      {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /roles/{id}/users/{user_id} [delete]
func (h *RoleHandler) RevokeFromUser(c *gin.Context) {
	ctx := c.Request.Context()
	roleID := c.Param("id")
	userID := c.Param("user_id")

	if err := h.uc.RevokeFromUser(ctx, userID, roleID); err != nil {
		if apperror.IsCode(err, "NOT_FOUND") {
			response.NotFound(c, "assignment not found")
			return
		}
		response.InternalError(c, "failed to revoke role")
		return
	}

	_ = middleware.InvalidatePermissionCache(ctx, h.rdb, userID)

	response.NoContent(c, "role revoked successfully")
}
