package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/afidyoga/go-restapi-boilerplate/docs" // generated swagger docs
	"github.com/afidyoga/go-restapi-boilerplate/internal/config"
	"github.com/afidyoga/go-restapi-boilerplate/internal/domain"
	"github.com/afidyoga/go-restapi-boilerplate/internal/middleware"
	"github.com/afidyoga/go-restapi-boilerplate/internal/service"
)

// NewRouter builds the Gin engine with all routes registered.
func NewRouter(svc *service.Services, cfg *config.Config, log zerolog.Logger) *gin.Engine {
	if cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()

	// ── Global middleware ──────────────────────────────────────────
	r.Use(middleware.Recovery(log))
	r.Use(middleware.Logger(log))
	r.Use(middleware.RequestID())
	r.Use(middleware.CORS())

	// ── Health & readiness ─────────────────────────────────────────
	r.GET("/health", healthCheck)
	r.GET("/ready",  healthCheck)

	// ── Swagger UI ─────────────────────────────────────────────────
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// ── API v1 ─────────────────────────────────────────────────────
	v1 := r.Group("/api/v1")
	{
		auth := newAuthHandler(svc.Auth)
		authGroup := v1.Group("/auth")
		{
			authGroup.POST("/register", auth.register)
			authGroup.POST("/login",    auth.login)
			authGroup.POST("/refresh",  auth.refresh)
			// Protected auth routes
			authGroup.Use(middleware.Auth(svc.Auth))
			authGroup.POST("/logout", auth.logout)
			authGroup.GET("/me",      auth.me)
		}

		users := newUserHandler(svc.Users)
		usersGroup := v1.Group("/users")
		usersGroup.Use(middleware.Auth(svc.Auth))
		{
			usersGroup.GET("",
				middleware.RequireRole(domain.RoleAdmin),
				users.list,
			)
			usersGroup.GET("/:id",    users.getByID)
			usersGroup.PATCH("/:id",  users.update)
			usersGroup.DELETE("/:id",
				middleware.RequireRole(domain.RoleAdmin),
				users.delete,
			)
		}

		products := newProductHandler(svc.Products)
		productsGroup := v1.Group("/products")
		{
			// Public routes
			productsGroup.GET("",     products.list)
			productsGroup.GET("/:id", products.getByID)

			// Authenticated routes
			productsGroup.Use(middleware.Auth(svc.Auth))
			productsGroup.POST("",       products.create)
			productsGroup.PATCH("/:id",  products.update)
			productsGroup.DELETE("/:id", products.delete)
		}
	}

	// 404 handler
	r.NoRoute(func(c *gin.Context) {
		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": "route not found",
		})
	})

	return r
}

func healthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "ok",
		"service": "go-restapi-boilerplate",
	})
}
