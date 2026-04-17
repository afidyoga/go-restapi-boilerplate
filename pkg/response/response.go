// Package response provides standardized JSON response helpers for Gin handlers.
package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Body is the standard API response envelope.
type Body struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

// ValidationErrorDetail describes a single field validation failure.
type ValidationErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func json(c *gin.Context, status int, body Body) {
	c.JSON(status, body)
}

// OK sends a 200 response with data.
func OK(c *gin.Context, data interface{}) {
	json(c, http.StatusOK, Body{Success: true, Data: data})
}

// Created sends a 201 response with data.
func Created(c *gin.Context, data interface{}) {
	json(c, http.StatusCreated, Body{Success: true, Data: data})
}

// NoContent sends a 204 response.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
}

// BadRequest sends a 400 response.
func BadRequest(c *gin.Context, msg string) {
	json(c, http.StatusBadRequest, Body{Success: false, Message: msg})
}

// ValidationError sends a 422 response with field-level errors.
func ValidationError(c *gin.Context, errs []ValidationErrorDetail) {
	json(c, http.StatusUnprocessableEntity, Body{
		Success: false,
		Message: "validation failed",
		Errors:  errs,
	})
}

// Unauthorized sends a 401 response.
func Unauthorized(c *gin.Context, msg string) {
	json(c, http.StatusUnauthorized, Body{Success: false, Message: msg})
}

// Forbidden sends a 403 response.
func Forbidden(c *gin.Context, msg string) {
	json(c, http.StatusForbidden, Body{Success: false, Message: msg})
}

// NotFound sends a 404 response.
func NotFound(c *gin.Context, msg string) {
	json(c, http.StatusNotFound, Body{Success: false, Message: msg})
}

// Conflict sends a 409 response.
func Conflict(c *gin.Context, msg string) {
	json(c, http.StatusConflict, Body{Success: false, Message: msg})
}

// InternalServerError sends a 500 response.
func InternalServerError(c *gin.Context, msg string) {
	json(c, http.StatusInternalServerError, Body{Success: false, Message: msg})
}
