package unit_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"golang.org/x/crypto/bcrypt"

	"github.com/yourusername/go-restapi-boilerplate/internal/domain"
	"github.com/yourusername/go-restapi-boilerplate/internal/service"
)

// ── Mock UserRepository ────────────────────────────────────────────────────

type mockUserRepo struct{ mock.Mock }

func (m *mockUserRepo) Create(ctx context.Context, u *domain.User) error {
	return m.Called(ctx, u).Error(0)
}
func (m *mockUserRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}
func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}
func (m *mockUserRepo) Update(ctx context.Context, u *domain.User) error {
	return m.Called(ctx, u).Error(0)
}
func (m *mockUserRepo) Delete(ctx context.Context, id uuid.UUID) error {
	return m.Called(ctx, id).Error(0)
}
func (m *mockUserRepo) List(ctx context.Context, p domain.PaginationParams) (*domain.PaginatedResult[domain.User], error) {
	args := m.Called(ctx, p)
	return args.Get(0).(*domain.PaginatedResult[domain.User]), args.Error(1)
}
func (m *mockUserRepo) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	args := m.Called(ctx, email)
	return args.Bool(0), args.Error(1)
}

// ── Tests ──────────────────────────────────────────────────────────────────

func TestUserService_GetByID(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := &mockUserRepo{}
		svc := service.NewUserService(service.Deps{
			Repos: &service.Repositories{Users: repo},
		})

		expected := &domain.User{ID: uuid.New(), Name: "Alice", Email: "alice@example.com"}
		repo.On("GetByID", mock.Anything, expected.ID).Return(expected, nil)

		user, err := svc.GetByID(context.Background(), expected.ID)
		assert.NoError(t, err)
		assert.Equal(t, expected.Name, user.Name)
		repo.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		repo := &mockUserRepo{}
		svc := service.NewUserService(service.Deps{
			Repos: &service.Repositories{Users: repo},
		})

		id := uuid.New()
		repo.On("GetByID", mock.Anything, id).Return(nil, domain.ErrNotFound)

		_, err := svc.GetByID(context.Background(), id)
		assert.ErrorContains(t, err, "not found")
		repo.AssertExpectations(t)
	})
}

func TestUserService_Update(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := &mockUserRepo{}
		svc := service.NewUserService(service.Deps{
			Repos: &service.Repositories{Users: repo},
		})

		userID := uuid.New()
		existing := &domain.User{ID: userID, Name: "Old Name", Email: "user@example.com"}
		newName := "New Name"

		repo.On("GetByID", mock.Anything, userID).Return(existing, nil)
		repo.On("Update", mock.Anything, mock.MatchedBy(func(u *domain.User) bool {
			return u.Name == newName
		})).Return(nil)

		updated, err := svc.Update(context.Background(), userID, service.UpdateUserInput{
			Name: &newName,
		})
		assert.NoError(t, err)
		assert.Equal(t, newName, updated.Name)
		repo.AssertExpectations(t)
	})
}

func TestUserService_Delete(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		repo := &mockUserRepo{}
		svc := service.NewUserService(service.Deps{
			Repos: &service.Repositories{Users: repo},
		})

		userID := uuid.New()
		repo.On("GetByID", mock.Anything, userID).
			Return(&domain.User{ID: userID}, nil)
		repo.On("Delete", mock.Anything, userID).Return(nil)

		err := svc.Delete(context.Background(), userID)
		assert.NoError(t, err)
		repo.AssertExpectations(t)
	})

	t.Run("not found", func(t *testing.T) {
		repo := &mockUserRepo{}
		svc := service.NewUserService(service.Deps{
			Repos: &service.Repositories{Users: repo},
		})

		id := uuid.New()
		repo.On("GetByID", mock.Anything, id).Return(nil, domain.ErrNotFound)

		err := svc.Delete(context.Background(), id)
		assert.Error(t, err)
		repo.AssertExpectations(t)
	})
}

// ── Password hashing helper ─────────────────────────────────────────────

func hashPassword(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return string(hash)
}
