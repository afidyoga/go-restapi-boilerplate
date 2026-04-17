package domain

import (
	"context"

	"github.com/google/uuid"
)

// UserRepository defines the data access contract for User.
// The concrete implementation lives in repository/postgres.
//
//go:generate mockgen -destination=../../tests/mocks/user_repo_mock.go -package=mocks . UserRepository
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, params PaginationParams) (*PaginatedResult[User], error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

// ProductRepository defines the data access contract for Product.
//
//go:generate mockgen -destination=../../tests/mocks/product_repo_mock.go -package=mocks . ProductRepository
type ProductRepository interface {
	Create(ctx context.Context, product *Product) error
	GetByID(ctx context.Context, id uuid.UUID) (*Product, error)
	Update(ctx context.Context, product *Product) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, params PaginationParams) (*PaginatedResult[Product], error)
}
