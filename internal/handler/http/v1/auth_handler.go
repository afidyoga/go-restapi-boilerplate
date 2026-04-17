package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/afidyoga/go-restapi-boilerplate/internal/domain"
	"github.com/afidyoga/go-restapi-boilerplate/internal/middleware"
	"github.com/afidyoga/go-restapi-boilerplate/internal/service"
	"github.com/afidyoga/go-restapi-boilerplate/pkg/response"
	"github.com/afidyoga/go-restapi-boilerplate/pkg/validator"
)

type authHandler struct {
	authSvc service.AuthService
}

func newAuthHandler(svc service.AuthService) *authHandler {
	return &authHandler{authSvc: svc}
}

// Register godoc
// @Summary      Register a new user
// @Description  Create a new account with name, email, and password
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      service.RegisterInput  true  "Registration payload"
// @Success      201   {object}  response.Body{data=domain.User}
// @Failure      400   {object}  response.Body
// @Failure      409   {object}  response.Body
// @Router       /auth/register [post]
func (h *authHandler) register(c *gin.Context) {
	var in service.RegisterInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if errs := validator.Validate(in); len(errs) > 0 {
		response.ValidationError(c, errs)
		return
	}

	user, err := h.authSvc.Register(c.Request.Context(), in)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.Created(c, user)
}

// Login godoc
// @Summary      Authenticate user
// @Description  Returns JWT access and refresh tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      service.LoginInput  true  "Credentials"
// @Success      200   {object}  response.Body{data=domain.TokenPair}
// @Failure      400   {object}  response.Body
// @Failure      401   {object}  response.Body
// @Router       /auth/login [post]
func (h *authHandler) login(c *gin.Context) {
	var in service.LoginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if errs := validator.Validate(in); len(errs) > 0 {
		response.ValidationError(c, errs)
		return
	}

	pair, err := h.authSvc.Login(c.Request.Context(), in)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.OK(c, pair)
}

// Refresh godoc
// @Summary      Refresh access token
// @Description  Exchange a valid refresh token for a new token pair
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      service.RefreshInput  true  "Refresh token"
// @Success      200   {object}  response.Body{data=domain.TokenPair}
// @Failure      401   {object}  response.Body
// @Router       /auth/refresh [post]
func (h *authHandler) refresh(c *gin.Context) {
	var in service.RefreshInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	pair, err := h.authSvc.Refresh(c.Request.Context(), in)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.OK(c, pair)
}

// Logout godoc
// @Summary      Logout current user
// @Description  Invalidate all tokens for the authenticated user
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.Body
// @Failure      401  {object}  response.Body
// @Router       /auth/logout [post]
func (h *authHandler) logout(c *gin.Context) {
	userID := middleware.CurrentUserID(c)
	if err := h.authSvc.Logout(c.Request.Context(), userID); err != nil {
		response.InternalServerError(c, "logout failed")
		return
	}
	c.JSON(http.StatusOK, response.Body{
		Success: true, Message: "logged out successfully",
	})
}

// Me godoc
// @Summary      Get current user profile
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  response.Body{data=map[string]interface{}}
// @Router       /auth/me [get]
func (h *authHandler) me(c *gin.Context) {
	c.JSON(http.StatusOK, response.Body{
		Success: true,
		Data: gin.H{
			"user_id": middleware.CurrentUserID(c),
			"email":   c.GetString(middleware.CtxEmail),
			"role":    c.GetString(middleware.CtxRole),
		},
	})
}

// ── error mapper ───────────────────────────────────────────────────────────

func handleServiceError(c *gin.Context, err error) {
	switch err {
	case domain.ErrNotFound:
		response.NotFound(c, err.Error())
	case domain.ErrConflict:
		response.Conflict(c, err.Error())
	case domain.ErrUnauthorized, domain.ErrInvalidCredentials, domain.ErrTokenExpired, domain.ErrTokenInvalid:
		response.Unauthorized(c, err.Error())
	case domain.ErrForbidden:
		response.Forbidden(c, err.Error())
	case domain.ErrBadRequest:
		response.BadRequest(c, err.Error())
	default:
		response.InternalServerError(c, "internal server error")
	}
}
