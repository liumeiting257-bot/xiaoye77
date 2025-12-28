package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrorCode 错误码类型
type ErrorCode string

// 定义错误码常量
const (
	// 认证相关错误
	ErrUserNotFound      ErrorCode = "USER_NOT_FOUND"
	ErrIncorrectPassword ErrorCode = "INCORRECT_PASSWORD"
	ErrInvalidToken      ErrorCode = "INVALID_TOKEN"
	ErrTokenExpired      ErrorCode = "TOKEN_EXPIRED"

	// 注册相关错误
	ErrEmailAlreadyExists    ErrorCode = "EMAIL_ALREADY_EXISTS"
	ErrUsernameAlreadyExists ErrorCode = "USERNAME_ALREADY_EXISTS"
	ErrInvalidEmail          ErrorCode = "INVALID_EMAIL"
	ErrPasswordTooShort      ErrorCode = "PASSWORD_TOO_SHORT"
	ErrInvalidInput          ErrorCode = "INVALID_INPUT"

	// 资源相关错误
	ErrResourceNotFound ErrorCode = "RESOURCE_NOT_FOUND"
	ErrUnauthorized     ErrorCode = "UNAUTHORIZED"
	ErrForbidden        ErrorCode = "FORBIDDEN"

	// 服务器相关错误
	ErrInternalServer  ErrorCode = "INTERNAL_SERVER_ERROR"
	ErrDatabaseError   ErrorCode = "DATABASE_ERROR"
	ErrPasswordSetFail ErrorCode = "PASSWORD_SET_FAIL"
	ErrTokenGeneration ErrorCode = "TOKEN_GENERATION_FAIL"
)

// ErrorResponse 统一的错误响应结构
type ErrorResponse struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details string    `json:"details,omitempty"`
}

// NewErrorResponse 创建错误响应
func NewErrorResponse(code ErrorCode, message string, details ...string) ErrorResponse {
	resp := ErrorResponse{
		Code:    code,
		Message: message,
	}
	if len(details) > 0 {
		resp.Details = details[0]
	}
	return resp
}

// GetHTTPStatus 根据错误码返回 HTTP 状态码
func (e ErrorResponse) GetHTTPStatus() int {
	switch e.Code {
	case ErrUserNotFound, ErrResourceNotFound:
		return http.StatusNotFound
	case ErrIncorrectPassword, ErrInvalidToken, ErrTokenExpired, ErrUnauthorized:
		return http.StatusUnauthorized
	case ErrForbidden:
		return http.StatusForbidden
	case ErrEmailAlreadyExists, ErrUsernameAlreadyExists:
		return http.StatusConflict
	case ErrInvalidEmail, ErrPasswordTooShort, ErrInvalidInput:
		return http.StatusBadRequest
	case ErrInternalServer, ErrDatabaseError, ErrPasswordSetFail, ErrTokenGeneration:
		return http.StatusInternalServerError
	default:
		return http.StatusInternalServerError
	}
}

// 预定义的常用错误响应
var (
	ErrResponseUserNotFound = ErrorResponse{
		Code:    ErrUserNotFound,
		Message: "用户不存在",
	}

	ErrResponseIncorrectPassword = ErrorResponse{
		Code:    ErrIncorrectPassword,
		Message: "密码错误",
	}

	ErrResponseEmailExists = ErrorResponse{
		Code:    ErrEmailAlreadyExists,
		Message: "该邮箱已被注册",
	}

	ErrResponseUsernameExists = ErrorResponse{
		Code:    ErrUsernameAlreadyExists,
		Message: "该用户名已被使用",
	}

	ErrResponseInvalidToken = ErrorResponse{
		Code:    ErrInvalidToken,
		Message: "无效的访问令牌",
	}

	ErrResponseTokenExpired = ErrorResponse{
		Code:    ErrTokenExpired,
		Message: "访问令牌已过期",
	}

	ErrResponseInternalServer = ErrorResponse{
		Code:    ErrInternalServer,
		Message: "服务器内部错误",
	}

	ErrResponseResourceNotFound = ErrorResponse{
		Code:    ErrResourceNotFound,
		Message: "请求的资源不存在",
	}

	ErrResponseUnauthorized = ErrorResponse{
		Code:    ErrUnauthorized,
		Message: "未授权访问",
	}

	ErrResponseForbidden = ErrorResponse{
		Code:    ErrForbidden,
		Message: "禁止访问",
	}
)

// CheckUserAuthorization 检查用户权限并返回错误响应
// 如果当前用户无权访问目标资源，直接在响应中返回错误并返回 false
// 如果有权限，返回 true
func CheckUserAuthorization(c *gin.Context, currentUserID, targetUserID string) bool {
	if currentUserID != targetUserID {
		errResp := NewErrorResponse(ErrUnauthorized, "无权访问其他用户信息", "")
		c.JSON(http.StatusForbidden, errResp)
		return false
	}
	return true
}
