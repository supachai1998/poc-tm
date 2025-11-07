package response

import (
	"github.com/gin-gonic/gin"
)

// ErrorCode represents standard error codes
type ErrorCode string

const (
	ErrValidation        ErrorCode = "VALIDATION_ERROR"
	ErrActivityNotFound  ErrorCode = "ACTIVITY_NOT_FOUND"
	ErrEventNotFound     ErrorCode = "EVENT_NOT_FOUND"
	ErrInvalidTransition ErrorCode = "INVALID_STATE_TRANSITION"
	ErrDatabaseError     ErrorCode = "DATABASE_ERROR"
	ErrConcurrentUpdate  ErrorCode = "CONCURRENT_UPDATE"
	ErrUnauthorized      ErrorCode = "UNAUTHORIZED"
	ErrForbidden         ErrorCode = "FORBIDDEN"
	ErrInternalServer    ErrorCode = "INTERNAL_SERVER_ERROR"
	ErrBadRequest        ErrorCode = "BAD_REQUEST"
	ErrNotFound          ErrorCode = "NOT_FOUND"
)

// Response represents a standard API response
type Response struct {
	Status string      `json:"status"`
	Data   interface{} `json:"data,omitempty"`
	Error  *ErrorDetail `json:"error,omitempty"`
}

// ErrorDetail represents detailed error information
type ErrorDetail struct {
	Code    ErrorCode              `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}

// Success sends a successful response with data
func Success(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, Response{
		Status: "success",
		Data:   data,
	})
}

// Error sends an error response
func Error(c *gin.Context, statusCode int, code ErrorCode, message string, details map[string]interface{}) {
	c.JSON(statusCode, Response{
		Status: "error",
		Error: &ErrorDetail{
			Code:    code,
			Message: message,
			Details: details,
		},
	})
}

// ValidationError sends a validation error response
func ValidationError(c *gin.Context, message string, details map[string]interface{}) {
	Error(c, 400, ErrValidation, message, details)
}

// NotFound sends a not found error response
func NotFound(c *gin.Context, message string) {
	Error(c, 404, ErrNotFound, message, nil)
}

// BadRequest sends a bad request error response
func BadRequest(c *gin.Context, message string) {
	Error(c, 400, ErrBadRequest, message, nil)
}

// Unauthorized sends an unauthorized error response
func Unauthorized(c *gin.Context, message string) {
	Error(c, 401, ErrUnauthorized, message, nil)
}

// InternalError sends an internal server error response
func InternalError(c *gin.Context, message string) {
	Error(c, 500, ErrInternalServer, message, nil)
}

// ConflictError sends a conflict error response (for concurrent updates)
func ConflictError(c *gin.Context, message string) {
	Error(c, 409, ErrConcurrentUpdate, message, nil)
}

// InvalidTransitionError sends an invalid state transition error
func InvalidTransitionError(c *gin.Context, message string, details map[string]interface{}) {
	Error(c, 400, ErrInvalidTransition, message, details)
}
