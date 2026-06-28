package validator

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/yourusername/go-boilerplate/internal/shared/response"
)

// ValidationError maps field -> message
type ValidationError map[string]string

// BindAndValidate binds JSON body and validates it.
// Returns false if binding or validation failed (response already written).
func BindAndValidate(c *gin.Context, req any) bool {
	if err := c.ShouldBindJSON(req); err != nil {
		var ve validator.ValidationErrors
		if ok := isValidationErrors(err, &ve); ok {
			response.BadRequest(c, "validation failed", formatErrors(ve))
			return false
		}
		response.BadRequest(c, "invalid request body", nil)
		return false
	}
	return true
}

func isValidationErrors(err error, ve *validator.ValidationErrors) bool {
	// ShouldBindJSON uses validator under the hood
	if e, ok := err.(validator.ValidationErrors); ok {
		*ve = e
		return true
	}
	return false
}

func formatErrors(ve validator.ValidationErrors) ValidationError {
	out := make(ValidationError, len(ve))
	for _, fe := range ve {
		field := toSnakeCase(fe.Field())
		out[field] = fieldMessage(fe)
	}
	return out
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return "field is required"
	case "email":
		return "invalid email format"
	case "min":
		return fmt.Sprintf("minimum length is %s", fe.Param())
	case "max":
		return fmt.Sprintf("maximum length is %s", fe.Param())
	case "gte":
		return fmt.Sprintf("must be greater than or equal to %s", fe.Param())
	case "lte":
		return fmt.Sprintf("must be less than or equal to %s", fe.Param())
	case "oneof":
		return fmt.Sprintf("must be one of: %s", fe.Param())
	case "uuid":
		return "invalid UUID format"
	default:
		return fmt.Sprintf("failed validation: %s", fe.Tag())
	}
}

// toSnakeCase converts "FieldName" to "field_name"
func toSnakeCase(s string) string {
	var result strings.Builder
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			result.WriteByte('_')
		}
		result.WriteRune(r)
	}
	return strings.ToLower(result.String())
}
