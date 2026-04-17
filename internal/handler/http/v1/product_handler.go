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

type productHandler struct {
	productSvc service.ProductService
}

func newProductHandler(svc service.ProductService) *productHandler {
	return &productHandler{productSvc: svc}
}

// CreateProduct godoc
// @Summary      Create a product
// @Tags         products
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      service.CreateProductInput  true  "Product data"
// @Success      201   {object}  response.Body{data=domain.Product}
// @Router       /products [post]
func (h *productHandler) create(c *gin.Context) {
	var in service.CreateProductInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if errs := validator.Validate(in); len(errs) > 0 {
		response.ValidationError(c, errs)
		return
	}
	p, err := h.productSvc.Create(c.Request.Context(), middleware.CurrentUserID(c), in)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.Created(c, p)
}

// ListProducts godoc
// @Summary      List products
// @Tags         products
// @Produce      json
// @Param        page      query  int     false  "Page"      default(1)
// @Param        page_size query  int     false  "Page size" default(10)
// @Param        search    query  string  false  "Search"
// @Success      200  {object}  response.Body{data=domain.PaginatedResult[domain.Product]}
// @Router       /products [get]
func (h *productHandler) list(c *gin.Context) {
	var params domain.PaginationParams
	if err := c.ShouldBindQuery(&params); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	result, err := h.productSvc.List(c.Request.Context(), params)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.OK(c, result)
}

// GetProduct godoc
// @Summary      Get product by ID
// @Tags         products
// @Produce      json
// @Param        id   path      string  true  "Product UUID"
// @Success      200  {object}  response.Body{data=domain.Product}
// @Router       /products/{id} [get]
func (h *productHandler) getByID(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	p, err := h.productSvc.GetByID(c.Request.Context(), id)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.OK(c, p)
}

// UpdateProduct godoc
// @Summary      Update a product
// @Tags         products
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                      true  "Product UUID"
// @Param        body  body      service.UpdateProductInput  true  "Update payload"
// @Success      200   {object}  response.Body{data=domain.Product}
// @Router       /products/{id} [patch]
func (h *productHandler) update(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	var in service.UpdateProductInput
	if err := c.ShouldBindJSON(&in); err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	if errs := validator.Validate(in); len(errs) > 0 {
		response.ValidationError(c, errs)
		return
	}
	p, err := h.productSvc.Update(c.Request.Context(), id, middleware.CurrentUserID(c), in)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.OK(c, p)
}

// DeleteProduct godoc
// @Summary      Delete a product
// @Tags         products
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Product UUID"
// @Success      204  {object}  response.Body
// @Router       /products/{id} [delete]
func (h *productHandler) delete(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.BadRequest(c, "invalid product id")
		return
	}
	err = h.productSvc.Delete(
		c.Request.Context(), id,
		middleware.CurrentUserID(c),
		middleware.CurrentRole(c),
	)
	if err != nil {
		handleServiceError(c, err)
		return
	}
	response.NoContent(c)
}
