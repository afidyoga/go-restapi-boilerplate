package service

import (
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"

	"github.com/afidyoga/go-restapi-boilerplate/internal/config"
	"github.com/afidyoga/go-restapi-boilerplate/internal/domain"
)

// Repositories groups all repository interfaces.
type Repositories struct {
	Users    domain.UserRepository
	Products domain.ProductRepository
}

// Deps contains all external dependencies injected into services.
type Deps struct {
	Repos  *Repositories
	Redis  *redis.Client
	Config *config.Config
	Logger zerolog.Logger
}

// Services groups all application services.
type Services struct {
	Auth    AuthService
	Users   UserService
	Products ProductService
}

// NewServices wires up all services with their dependencies.
func NewServices(d Deps) *Services {
	return &Services{
		Auth:    NewAuthService(d),
		Users:   NewUserService(d),
		Products: NewProductService(d),
	}
}
