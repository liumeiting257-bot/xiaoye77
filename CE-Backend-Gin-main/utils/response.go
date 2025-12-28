package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// Response is the unified API response payload.
type Response struct {
	Code      int         `json:"code"`
	Message   string      `json:"message"`
	Data      interface{} `json:"data,omitempty"`
	TraceID   string      `json:"trace_id,omitempty"`
	ErrorCode string      `json:"error_code,omitempty"`
}

// ensureTraceID tries to reuse an existing trace/request id or generates a new one.
func ensureTraceID(c *gin.Context) string {
	if v := c.GetString("trace_id"); v != "" {
		return v
	}
	if v := c.GetString("request_id"); v != "" {
		c.Set("trace_id", v)
		return v
	}
	if v := c.GetHeader("X-Request-ID"); v != "" {
		c.Set("trace_id", v)
		return v
	}
	id := uuid.NewString()
	c.Set("trace_id", id)
	return id
}

func success(c *gin.Context, status int, message string, data interface{}) {
	traceID := ensureTraceID(c)
	c.JSON(status, Response{
		Code:    status,
		Message: message,
		Data:    data,
		TraceID: traceID,
	})
}

// OK writes a 200 success response with data.
func OK(c *gin.Context, data interface{}) {
	success(c, http.StatusOK, "success", data)
}

// Created writes a 201 success response with data.
func Created(c *gin.Context, data interface{}) {
	success(c, http.StatusCreated, "success", data)
}

// Message writes a response with a custom status and message but no payload.
func Message(c *gin.Context, status int, message string) {
	success(c, status, message, nil)
}

// Error writes an error response with HTTP status, business error code, message, and optional details payload.
func Error(c *gin.Context, status int, code ErrorCode, message string, details interface{}) {
	traceID := ensureTraceID(c)
	c.JSON(status, Response{
		Code:      status,
		Message:   message,
		Data:      details,
		TraceID:   traceID,
		ErrorCode: string(code),
	})
}

// ErrorFrom converts an ErrorResponse to the unified Response shape.
func ErrorFrom(c *gin.Context, errResp ErrorResponse) {
	var details interface{}
	if errResp.Details != "" {
		details = errResp.Details
	}
	Error(c, errResp.GetHTTPStatus(), errResp.Code, errResp.Message, details)
}
