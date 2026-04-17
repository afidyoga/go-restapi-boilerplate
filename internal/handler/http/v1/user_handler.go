package v1

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/afidyoga/go-restapi-boilerplate/internal/domain"
	"github.com/afidyoga/go-restapi-boilerplate/internal/middleware"
	"github.com/afidyoga/go-restapi-boilerplate/internal/service"
	"github.com/afidyoga/go-restapi-boilerplate/pkg/response"
	"github.com/afidyoga/go-restapi-boilerplate/pkg/validator"
)

type userHandler struct {
	userSvc service.UserService
}

func newUserHandler(svc service.UserService) *userHandler {
	return &userHandler{userSvc: svc}
}

// ListUsers godoc
// @Summary      List users (admin only)
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        page      query  int     false  "Page number"       default(1)
// @Param        page_size query  int     false  "Items per page"    default(10)
// @Param        search    query  string  false  "Search by name/email"
// @Success      200  {object}  response.Body{data=domain.PaginatedResult[domain.User]}
// @Router       /users [get]
func (h *userHandler) list(c *gin.Context) {
	var params domain.PaginationParams
	if err := c.ShouldBindQuery(&params); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	result, err := h.userSvc.List(c.Request.Context(), params)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.OK(c, result)
}

// GetUser godoc
// @Summary      Get user by ID
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "User UUID"
// @Success      200  {object}  response.Body{data=domain.User}
// @Failure      404  {object}  response.Body
// @Router       /users/{id} [get]
func (h *userHandler) getByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}
	user, err := h.userSvc.GetByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.OK(c, user)
}

// UpdateUser godoc
// @Summary      Update own profile
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                   true  "User UUID"
// @Param        body  body      service.UpdateUserInput  true  "Update payload"
// @Success      200   {object}  response.Body{data=domain.User}
// @Router       /users/{id} [patch]
func (h *userHandler) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	// Users can only update themselves unless admin
	callerID := middleware.CurrentUserID(c)
	callerRole := middleware.CurrentRole(c)
	if callerID != id && callerRole != domain.RoleAdmin {
		response.Forbidden(c, "cannot modify another user")
		return
	}

	var in service.UpdateUserInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if errs := validator.Validate(in); len(errs) > 0 {
		response.ValidationError(c, errs)
		return
	}

	user, err := h.userSvc.Update(c.Request.Context(), id, in)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.OK(c, user)
}

// DeleteUser godoc
// @Summary      Delete a user (admin only)
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "User UUID"
// @Success      204  {object}  response.Body
// @Router       /users/{id} [delete]
func (h *userHandler) delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}
	if err := h.userSvc.Delete(c.Request.Context(), id); err != nil {
		handleServiceError(c, err)
		return
	}
	response.NoContent(c)
}
