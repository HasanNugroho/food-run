package handler

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/yourusername/go-boilerplate/internal/iam/entity"
	"github.com/yourusername/go-boilerplate/internal/iam/usecase"
	"github.com/yourusername/go-boilerplate/internal/shared/apperror"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
	"github.com/yourusername/go-boilerplate/internal/shared/response"
	"github.com/yourusername/go-boilerplate/internal/shared/validator"
)

type AuthHandler struct {
	uc        usecase.AuthUsecase
	accessTTL time.Duration
}

func NewAuthHandler(uc usecase.AuthUsecase, accessTTL time.Duration) *AuthHandler {
	return &AuthHandler{uc: uc, accessTTL: accessTTL}
}

type registerRequest struct {
	Name     string `json:"name"     validate:"required,min=2,max=100"`
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type loginRequest struct {
	Email    string `json:"email"    validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type forgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type resetPasswordRequest struct {
	Token    string `json:"token"    validate:"required"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type logoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

// Register godoc
// @Summary      Register a new account
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      registerRequest  true  "Register payload"
// @Success      201   {object}  response.Response[entity.TokenPair]
// @Failure      400   {object}  response.Response[any]
// @Failure      409   {object}  response.Response[any]
// @Router       /auth/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req registerRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	pair, err := h.uc.Register(c.Request.Context(), entity.RegisterInput{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if apperror.IsCode(err, "ALREADY_EXISTS") {
			response.Conflict(c, "email already registered")
			return
		}
		response.InternalError(c, "registration failed")
		return
	}

	response.Created(c, "registration successful", pair)
}

// Login godoc
// @Summary      Login with email and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      loginRequest  true  "Login payload"
// @Success      200   {object}  response.Response[entity.TokenPair]
// @Failure      400   {object}  response.Response[any]
// @Failure      401   {object}  response.Response[any]
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	pair, err := h.uc.Login(c.Request.Context(), entity.LoginInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		if apperror.IsCode(err, "UNAUTHORIZED") {
			response.Unauthorized(c, "invalid email or password")
			return
		}
		response.InternalError(c, "login failed")
		return
	}

	response.OK(c, "login successful", pair)
}

// Logout godoc
// @Summary      Logout and revoke tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      logoutRequest  false  "Optional refresh token to revoke"
// @Success      200   {object}  response.Response[any]
// @Security     BearerAuth
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req logoutRequest
	_ = c.ShouldBindJSON(&req)

	remaining := time.Until(claims.ExpiresAt.Time)

	if err := h.uc.Logout(c.Request.Context(), claims.UserID, claims.JTI, remaining, req.RefreshToken); err != nil {
		response.InternalError(c, "logout failed")
		return
	}

	response.NoContent(c, "logged out successfully")
}

// RefreshToken godoc
// @Summary      Refresh access token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      refreshRequest  true  "Refresh token payload"
// @Success      200   {object}  response.Response[entity.TokenPair]
// @Failure      400   {object}  response.Response[any]
// @Failure      401   {object}  response.Response[any]
// @Router       /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req refreshRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	pair, err := h.uc.RefreshToken(c.Request.Context(), entity.RefreshInput{
		RefreshToken: req.RefreshToken,
	})
	if err != nil {
		if apperror.IsCode(err, "UNAUTHORIZED") {
			response.Unauthorized(c, "invalid or expired refresh token")
			return
		}
		response.InternalError(c, "token refresh failed")
		return
	}

	response.OK(c, "token refreshed", pair)
}

// ForgotPassword godoc
// @Summary      Request a password reset token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      forgotPasswordRequest  true  "Email payload"
// @Success      200   {object}  response.Response[any]
// @Failure      400   {object}  response.Response[any]
// @Router       /auth/forgot-password [post]
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	var req forgotPasswordRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	resetToken, err := h.uc.ForgotPassword(c.Request.Context(), entity.ForgotPasswordInput{Email: req.Email})
	if err != nil {
		response.InternalError(c, "failed to process request")
		return
	}

	data := gin.H{}
	if resetToken != "" {
		// In production: remove this and deliver via email instead
		data["reset_token"] = resetToken
		data["note"] = "in production, this token is delivered via email"
	}
	response.OK(c, "if the email exists, a reset link has been sent", data)
}

// ResetPassword godoc
// @Summary      Reset password using a reset token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      resetPasswordRequest  true  "Reset password payload"
// @Success      200   {object}  response.Response[any]
// @Failure      400   {object}  response.Response[any]
// @Failure      401   {object}  response.Response[any]
// @Router       /auth/reset-password [post]
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var req resetPasswordRequest
	if !validator.BindAndValidate(c, &req) {
		return
	}

	if err := h.uc.ResetPassword(c.Request.Context(), entity.ResetPasswordInput{
		Token:    req.Token,
		Password: req.Password,
	}); err != nil {
		if apperror.IsCode(err, "UNAUTHORIZED") {
			response.Unauthorized(c, "invalid or expired reset token")
			return
		}
		response.InternalError(c, "password reset failed")
		return
	}

	response.NoContent(c, "password reset successful")
}
