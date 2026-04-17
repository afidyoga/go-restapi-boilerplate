package unit_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/yourusername/go-restapi-boilerplate/internal/domain"
	"github.com/yourusername/go-restapi-boilerplate/internal/service"
)

// ── Mock ProductRepository ─────────────────────────────────────────────────

type mockProductRepo struct{ mock.Mock }

func (m *mockProductRepo) Create(ctx context.Context, p *domain.Product) error {
	return m.Called(ctx, p).Error(0)
}
func (m *mockProductRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Product), args.Error(1)
}
func (m *mockProductRepo) Update(ctx context.Context, p *domain.Product) error {
	return m.Called(ctx, p).Error(0)
}
func (m *mockProductRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockProductRepo) List(ctx context.Context, params domain.PaginationParams) (*domain.PaginatedResult[domain.Product], error) {
	args := m.Called(ctx, params)
	return args.Get(0).(*domain.PaginatedResult[domain.Product]), args.Error(1)
}

// ── Tests ──────────────────────────────────────────────────────────────────

func TestProductService_Create(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := &mockProductRepo{}
		svc := service.NewProductService(service.Deps{
			Repos: &service.Repositories{Products: repo},
		})

		ownerID := uuid.New()
		repo.On("Create", mock.Anything, mock.AnythingOfType("*domain.Product")).Return(nil)

		p, err := svc.Create(context.Background(), ownerID, service.CreateProductInput{
			Name:        "Widget Pro",
			Description: "Best widget ever",
			Price:       99.99,
			Stock:       50,
			Category:    "electronics",
		})

		assert.NoError(t, err)
		assert.Equal(t, "Widget Pro", p.Name)
		assert.Equal(t, ownerID, p.CreatedBy)
		repo.AssertExpectations(t)
	})
}

func TestProductService_Update_ForbiddenForNonOwner(t *testing.T) {
	repo := &mockProductRepo{}
	svc := service.NewProductService(service.Deps{
		Repos: &service.Repositories{Products: repo},
	})

	ownerID := uuid.New()
	otherID := uuid.New()
	productID := uuid.New()

	existing := &domain.Product{
		ID:        productID,
		CreatedBy: ownerID,
		Name:      "Widget",
		Price:     10.0,
	}
	repo.On("GetByID", mock.Anything, productID).Return(existing, nil)

	newName := "Hacked Widget"
	_, err := svc.Update(context.Background(), productID, otherID, service.UpdateProductInput{
		Name: &newName,
	})

	assert.ErrorIs(t, err, domain.ErrForbidden)
	repo.AssertExpectations(t)
}

func TestProductService_Delete_AdminCanDeleteAny(t *testing.T) {
	repo := &mockProductRepo{}
	svc := service.NewProductService(service.Deps{
		Repos: &service.Repositories{Products: repo},
	})

	ownerID := uuid.New()
	adminID := uuid.New()
	productID := uuid.New()

	existing := &domain.Product{ID: productID, CreatedBy: ownerID}
	repo.On("GetByID", mock.Anything, productID).Return(existing, nil)
	repo.On("Delete", mock.Anything, productID).Return(nil)

	err := svc.Delete(context.Background(), productID, adminID, domain.RoleAdmin)
	assert.NoError(t, err)
	repo.AssertExpectations(t)
}

func TestProductService_List(t *testing.T) {
	repo := &mockProductRepo{}
	svc := service.NewProductService(service.Deps{
		Repos: &service.Repositories{Products: repo},
	})

	params := domain.PaginationParams{Page: 1, PageSize: 10}
	expected := &domain.PaginatedResult[domain.Product]{
		Data:  []domain.Product{{Name: "Widget"}},
		Total: 1,
	}
	repo.On("List", mock.Anything, params).Return(expected, nil)

	result, err := svc.List(context.Background(), params)
	assert.NoError(t, err)
	assert.Equal(t, int64(1), result.Total)
	repo.AssertExpectations(t)
}
