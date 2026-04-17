package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/afidyoga/go-restapi-boilerplate/internal/domain"
)

// ── DTOs ───────────────────────────────────────────────────────────────────

type CreateProductInput struct {
	Name        string  `json:"name"        validate:"required,min=2,max=200"`
	Description string  `json:"description" validate:"required"`
	Price       float64 `json:"price"       validate:"required,gt=0"`
	Stock       int     `json:"stock"       validate:"gte=0"`
	Category    string  `json:"category"    validate:"required"`
	ImageURL    string  `json:"image_url"   validate:"omitempty,url"`
}

type UpdateProductInput struct {
	Name        *string  `json:"name"        validate:"omitempty,min=2,max=200"`
	Description *string  `json:"description" validate:"omitempty"`
	Price       *float64 `json:"price"       validate:"omitempty,gt=0"`
	Stock       *int     `json:"stock"       validate:"omitempty,gte=0"`
	Category    *string  `json:"category"    validate:"omitempty"`
	ImageURL    *string  `json:"image_url"   validate:"omitempty,url"`
}

// ── Interface ──────────────────────────────────────────────────────────────

//go:generate mockgen -destination=../../tests/mocks/product_service_mock.go -package=mocks . ProductService
type ProductService interface {
	Create(ctx context.Context, userID uuid.UUID, in CreateProductInput) (*domain.Product, error)
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error)
	Update(ctx context.Context, id uuid.UUID, userID uuid.UUID, in UpdateProductInput) (*domain.Product, error)
	Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID, role domain.Role) error
	List(ctx context.Context, params domain.PaginationParams) (*domain.PaginatedResult[domain.Product], error)
}

// ── Implementation ─────────────────────────────────────────────────────────

type productService struct {
	productRepo domain.ProductRepository
	deps        Deps
}

func NewProductService(d Deps) ProductService {
	return &productService{productRepo: d.Repos.Products, deps: d}
}

func (s *productService) Create(ctx context.Context, userID uuid.UUID, in CreateProductInput) (*domain.Product, error) {
	p := &domain.Product{
		ID:          uuid.New(),
		Name:        in.Name,
		Description: in.Description,
		Price:       in.Price,
		Stock:       in.Stock,
		Category:    in.Category,
		ImageURL:    in.ImageURL,
		CreatedBy:   userID,
	}
	if err := s.productRepo.Create(ctx, p); err != nil {
		return nil, fmt.Errorf("create product: %w", err)
	}
	return p, nil
}

func (s *productService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	return s.productRepo.GetByID(ctx, id)
}

func (s *productService) Update(ctx context.Context, id uuid.UUID, userID uuid.UUID, in UpdateProductInput) (*domain.Product, error) {
	p, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	// Only owner or admin can update
	if p.CreatedBy != userID {
		return nil, domain.ErrForbidden
	}
	if in.Name != nil        { p.Name        = *in.Name }
	if in.Description != nil { p.Description = *in.Description }
	if in.Price != nil       { p.Price       = *in.Price }
	if in.Stock != nil       { p.Stock       = *in.Stock }
	if in.Category != nil    { p.Category    = *in.Category }
	if in.ImageURL != nil    { p.ImageURL    = *in.ImageURL }

	if err := s.productRepo.Update(ctx, p); err != nil {
		return nil, fmt.Errorf("update product: %w", err)
	}
	return p, nil
}

func (s *productService) Delete(ctx context.Context, id uuid.UUID, userID uuid.UUID, role domain.Role) error {
	p, err := s.productRepo.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if p.CreatedBy != userID && role != domain.RoleAdmin {
		return domain.ErrForbidden
	}
	return s.productRepo.Delete(ctx, id)
}

func (s *productService) List(ctx context.Context, params domain.PaginationParams) (*domain.PaginatedResult[domain.Product], error) {
	return s.productRepo.List(ctx, params)
}
