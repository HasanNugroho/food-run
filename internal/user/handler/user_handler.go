package handler

import (
	"math"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/shared/response"
	"github.com/yourusername/go-boilerplate/internal/shared/validator"
	"github.com/yourusername/go-boilerplate/internal/user/entity"
	"github.com/yourusername/go-boilerplate/internal/user/usecase"
)

type UserHandler struct {
	uc usecase.UserUsecase
}

func NewUserHandler(uc usecase.UserUsecase) *UserHandler {
	return &UserHandler{uc: uc}
}

// --- Request/Response DTOs ---

type createUserRequest struct {
	Name     string `json:"name"     validate:"required,min=2,max=100"`
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
	Role     string `json:"role"     validate:"omitempty,oneof=admin user"`
}

type updateUserRequest struct {
	Name string `json:"name" validate:"required,min=2,max=100"`
}

type listQuery struct {
	Page  int    `form:"page"  binding:"omitempty,min=1"`
	Limit int    `form:"limit" binding:"omitempty,min=1,max=100"`
	Role  string `form:"role"  binding:"omitempty,oneof=admin user"`
}

// GetAll godoc
// @Summary      List all users
// @Tags         users
// @Produce      json
// @Param        page   query    int     false  "Page number"    default(1)
// @Param        limit  query    int     false  "Items per page" default(10)
// @Param        role   query    string  false  "Filter by role" Enums(admin, user)
// @Success      200    {object} response.Response[[]entity.User]
// @Security     BearerAuth
// @Router       /users [get]
func (h *UserHandler) GetAll(c *gin.Context) {
	var q listQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		response.BadRequest(c, "invalid query parameters", nil)
		return
	}

	if q.Page == 0 {
		q.Page = 1
	}
	if q.Limit == 0 {
		q.Limit = 10
	}

	filter := entity.UserFilter{Page: q.Page, Limit: q.Limit, Role: q.Role}
	users, total, err := h.uc.GetAll(c.Request.Context(), filter)
	if err != nil {
		response.InternalError(c, "failed to fetch users")
		return
	}

	totalPage := int(math.Ceil(float64(total) / float64(q.Limit)))
	response.List(c, "users fetched successfully", users, response.Meta{
		Page:      q.Page,
		Limit:     q.Limit,
		Total:     total,
		TotalPage: totalPage,
	})
}

// GetByID godoc
// @Summary      Get user by ID
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {object}  response.Response[entity.User]
// @Failure      404  {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /users/{id} [get]
func (h *UserHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	user, err := h.uc.GetByID(c.Request.Context(), id)
	if err != nil {
		if apperror.IsCode(err, "NOT_FOUND") {
			response.NotFound(c, "user not found")
			return
		}
		response.InternalError(c, "failed to fetch user")
		return
	}
	response.OK(c, "user fetched successfully", user)
}

// Create godoc
// @Summary      Create a new user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body      createUserRequest  true  "Create user payload"
// @Success      201   {object}  response.Response[entity.User]
// @Failure      400   {object}  response.Response[any]
// @Failure      409   {object}  response.Response[any]
// @Router       /users [post]
func (h *UserHandler) Create(c *gin.Context) {
	var req createUserRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	user, err := h.uc.Create(c.Request.Context(), entity.CreateUserInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	})
	if err != nil {
		if apperror.IsCode(err, "ALREADY_EXISTS") {
			response.Conflict(c, "email already registered")
			return
		}
		response.InternalError(c, "failed to create user")
		return
	}

	response.Created(c, "user created successfully", user)
}

// Update godoc
// @Summary      Update a user
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id    path      string             true  "User ID"
// @Param        body  body      updateUserRequest  true  "Update user payload"
// @Success      200   {object}  response.Response[entity.User]
// @Failure      400   {object}  response.Response[any]
// @Failure      404   {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /users/{id} [put]
func (h *UserHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req updateUserRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	user, err := h.uc.Update(c.Request.Context(), entity.UpdateUserInput{
		ID:   id,
		Name: req.Name,
	})
	if err != nil {
		if apperror.IsCode(err, "NOT_FOUND") {
			response.NotFound(c, "user not found")
			return
		}
		response.InternalError(c, "failed to update user")
		return
	}

	response.OK(c, "user updated successfully", user)
}

// Delete godoc
// @Summary      Delete a user
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "User ID"
// @Success      200  {object}  response.Response[any]
// @Failure      404  {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /users/{id} [delete]
func (h *UserHandler) Delete(c *gin.Context) {
	id := c.Param("id")
	if err := h.uc.Delete(c.Request.Context(), id); err != nil {
		if apperror.IsCode(err, "NOT_FOUND") {
			response.NotFound(c, "user not found")
			return
		}
		response.InternalError(c, "failed to delete user")
		return
	}
	response.NoContent(c, "user deleted successfully")
}
