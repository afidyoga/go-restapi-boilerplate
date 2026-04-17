// Package domain contains enterprise business rules and entities.
// It has no outward dependencies — only standard library types.
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// ── Errors ─────────────────────────────────────────────────────────────────

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource already exists")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrBadRequest        = errors.New("bad request")
	ErrInternalServer    = errors.New("internal server error")
	ErrTokenExpired      = errors.New("token expired")
	ErrTokenInvalid      = errors.New("token invalid")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

// ── Role ───────────────────────────────────────────────────────────────────

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
)

// ── User ───────────────────────────────────────────────────────────────────

// User is the core user entity.
type User struct {
	ID           uuid.UUID  `db:"id"            json:"id"`
	Name         string     `db:"name"          json:"name"`
	Email        string     `db:"email"         json:"email"`
	PasswordHash string     `db:"password_hash" json:"-"`
	Role         Role       `db:"role"          json:"role"`
	IsActive     bool       `db:"is_active"     json:"is_active"`
	Avatar       string     `db:"avatar"        json:"avatar,omitempty"`
	CreatedAt    time.Time  `db:"created_at"    json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"    json:"updated_at"`
	DeletedAt    *time.Time `db:"deleted_at"    json:"deleted_at,omitempty"`
}

// ── Product ────────────────────────────────────────────────────────────────

// Product represents a product entity.
type Product struct {
	ID          uuid.UUID  `db:"id"          json:"id"`
	Name        string     `db:"name"        json:"name"`
	Description string     `db:"description" json:"description"`
	Price       float64    `db:"price"       json:"price"`
	Stock       int        `db:"stock"       json:"stock"`
	Category    string     `db:"category"    json:"category"`
	ImageURL    string     `db:"image_url"   json:"image_url,omitempty"`
	CreatedBy   uuid.UUID  `db:"created_by"  json:"created_by"`
	CreatedAt   time.Time  `db:"created_at"  json:"created_at"`
	UpdatedAt   time.Time  `db:"updated_at"  json:"updated_at"`
	DeletedAt   *time.Time `db:"deleted_at"  json:"deleted_at,omitempty"`
}

// ── Pagination ─────────────────────────────────────────────────────────────

// PaginationParams carries common list query parameters.
type PaginationParams struct {
	Page     int    `form:"page"      json:"page"`
	PageSize int    `form:"page_size" json:"page_size"`
	Search   string `form:"search"    json:"search,omitempty"`
	SortBy   string `form:"sort_by"   json:"sort_by,omitempty"`
	SortDir  string `form:"sort_dir"  json:"sort_dir,omitempty"`
}

// Offset returns the SQL OFFSET value.
func (p PaginationParams) Offset() int {
	if p.Page <= 0 {
		return 0
	}
	return (p.Page - 1) * p.Limit()
}

// Limit returns the SQL LIMIT value (capped at 100).
func (p PaginationParams) Limit() int {
	switch {
	case p.PageSize <= 0:
		return 10
	case p.PageSize > 100:
		return 100
	default:
		return p.PageSize
	}
}

// PaginatedResult wraps a list response with pagination metadata.
type PaginatedResult[T any] struct {
	Data       []T   `json:"data"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	TotalPages int   `json:"total_pages"`
}

// ── Auth tokens ────────────────────────────────────────────────────────────

// TokenPair holds the access and refresh JWT strings.
type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

// Claims is the JWT claims payload.
type Claims struct {
	UserID uuid.UUID `json:"user_id"`
	Email  string    `json:"email"`
	Role   Role      `json:"role"`
}
