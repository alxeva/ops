package apperr

import (
	"errors"
	"fmt"
	"net/http"
)

// AppError 业务错误：业务码 + HTTP 状态 + 面向用户的提示。
type AppError struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
	HTTP    int         `json:"-"`
}

func (e *AppError) Error() string { return fmt.Sprintf("%d:%s", e.Code, e.Message) }

func New(httpStatus, code int, message string) *AppError {
	return &AppError{HTTP: httpStatus, Code: code, Message: message}
}

func Newf(httpStatus, code int, format string, args ...interface{}) *AppError {
	return New(httpStatus, code, fmt.Sprintf(format, args...))
}

func WithDetails(e *AppError, details interface{}) *AppError {
	e.Details = details
	return e
}

func BadRequest(message string) *AppError  { return New(http.StatusBadRequest, 40001, message) }
func Invalid(message string) *AppError     { return New(http.StatusBadRequest, 40002, message) }
func Unauthorized(message string) *AppError { return New(http.StatusUnauthorized, 40101, message) }
func Forbidden(message string) *AppError   { return New(http.StatusForbidden, 40301, message) }
func DataForbidden(message string) *AppError {
	return New(http.StatusForbidden, 40302, message)
}
func NotFound(message string) *AppError { return New(http.StatusNotFound, 40401, message) }
func Conflict(message string) *AppError  { return New(http.StatusConflict, 40901, message) }
func VersionConflict(message string) *AppError {
	return New(http.StatusConflict, 40902, message)
}
func Duplicate(message string) *AppError {
	return New(http.StatusConflict, 40903, message)
}
func Rule(message string) *AppError {
	return New(http.StatusUnprocessableEntity, 42201, message)
}
func Rulef(format string, args ...interface{}) *AppError {
	return New(http.StatusUnprocessableEntity, 42201, fmt.Sprintf(format, args...))
}
func Internal(message string) *AppError {
	return New(http.StatusInternalServerError, 50001, message)
}

func As(err error) *AppError {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae
	}
	return Internal("服务内部错误")
}
