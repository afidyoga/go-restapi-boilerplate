package postgres

import (
	"github.com/jmoiron/sqlx"

	"github.com/afidyoga/go-restapi-boilerplate/internal/service"
)

// NewRepositories wires up all concrete repository implementations.
func NewRepositories(db *sqlx.DB) *service.Repositories {
	return &service.Repositories{
		Users:    NewUserRepository(db),
		Products: NewProductRepository(db),
	}
}
