package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Meta holds pagination metadata
type Meta struct {
	Page      int   `json:"page"`
	Limit     int   `json:"limit"`
	Total     int64 `json:"total"`
	TotalPage int   `json:"total_page"`
}

// Response is the unified API response envelope
type Response[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    T      `json:"data,omitempty"`
	Meta    *Meta  `json:"meta,omitempty"`
	Errors  any    `json:"errors,omitempty"`
}

// OK returns a single-item success response
func OK[T any](c *gin.Context, message string, data T) {
	c.JSON(http.StatusOK, Response[T]{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Created returns a 201 created response
func Created[T any](c *gin.Context, message string, data T) {
	c.JSON(http.StatusCreated, Response[T]{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// List returns a paginated list response
func List[T any](c *gin.Context, message string, data T, meta Meta) {
	c.JSON(http.StatusOK, Response[T]{
		Success: true,
		Message: message,
		Data:    data,
		Meta:    &meta,
	})
}

// NoContent returns a success response without data (for delete/update)
func NoContent(c *gin.Context, message string) {
	c.JSON(http.StatusOK, Response[any]{
		Success: true,
		Message: message,
	})
}

// BadRequest returns a 400 with validation errors
func BadRequest(c *gin.Context, message string, errors any) {
	c.JSON(http.StatusBadRequest, Response[any]{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}

// NotFound returns a 404 response
func NotFound(c *gin.Context, message string) {
	c.JSON(http.StatusNotFound, Response[any]{
		Success: false,
		Message: message,
	})
}

// Unauthorized returns a 401 response
func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response[any]{
		Success: false,
		Message: message,
	})
}

// Forbidden returns a 403 response
func Forbidden(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, Response[any]{
		Success: false,
		Message: message,
	})
}

// InternalError returns a 500 response
func InternalError(c *gin.Context, message string) {
	c.JSON(http.StatusInternalServerError, Response[any]{
		Success: false,
		Message: message,
	})
}

// Conflict returns a 409 response
func Conflict(c *gin.Context, message string) {
	c.JSON(http.StatusConflict, Response[any]{
		Success: false,
		Message: message,
	})
}

// TooManyRequests returns a 429 response
func TooManyRequests(c *gin.Context, message string) {
	c.JSON(http.StatusTooManyRequests, Response[any]{
		Success: false,
		Message: message,
	})
}
