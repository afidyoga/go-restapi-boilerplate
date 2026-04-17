package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"

	"github.com/afidyoga/go-restapi-boilerplate/internal/domain"
)

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, u *domain.User) error {
	query := `
		INSERT INTO users (id, name, email, password_hash, role, is_active, avatar, created_at, updated_at)
		VALUES (:id, :name, :email, :password_hash, :role, :is_active, :avatar, NOW(), NOW())`
	_, err := r.db.NamedExecContext(ctx, query, u)
	if err != nil {
		if isUniqueViolation(err) {
			return domain.ErrConflict
		}
		return fmt.Errorf("db create user: %w", err)
	}
	return nil
}

func (r *userRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	var u domain.User
	err := r.db.GetContext(ctx, &u,
		`SELECT * FROM users WHERE id=$1 AND deleted_at IS NULL`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("db get user by id: %w", err)
	}
	return &u, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	var u domain.User
	err := r.db.GetContext(ctx, &u,
		`SELECT * FROM users WHERE email=$1 AND deleted_at IS NULL`, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("db get user by email: %w", err)
	}
	return &u, nil
}

func (r *userRepository) Update(ctx context.Context, u *domain.User) error {
	u.UpdatedAt = time.Now()
	query := `
		UPDATE users SET name=:name, avatar=:avatar, is_active=:is_active, updated_at=:updated_at
		WHERE id=:id AND deleted_at IS NULL`
	res, err := r.db.NamedExecContext(ctx, query, u)
	if err != nil {
		return fmt.Errorf("db update user: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE users SET deleted_at=NOW() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err != nil {
		return fmt.Errorf("db soft-delete user: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *userRepository) List(ctx context.Context, p domain.PaginationParams) (*domain.PaginatedResult[domain.User], error) {
	args := []any{}
	where := []string{"deleted_at IS NULL"}
	i := 1

	if p.Search != "" {
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR email ILIKE $%d)", i, i+1))
		like := "%" + p.Search + "%"
		args = append(args, like, like)
		i += 2
	}

	whereClause := "WHERE " + strings.Join(where, " AND ")

	var total int64
	if err := r.db.GetContext(ctx, &total,
		"SELECT COUNT(*) FROM users "+whereClause, args...); err != nil {
		return nil, err
	}

	orderBy := "created_at DESC"
	if p.SortBy != "" {
		dir := "ASC"
		if strings.ToUpper(p.SortDir) == "DESC" {
			dir = "DESC"
		}
		orderBy = fmt.Sprintf("%s %s", sanitizeColumn(p.SortBy), dir)
	}

	args = append(args, p.Limit(), p.Offset())
	query := fmt.Sprintf(
		"SELECT * FROM users %s ORDER BY %s LIMIT $%d OFFSET $%d",
		whereClause, orderBy, i, i+1,
	)

	var users []domain.User
	if err := r.db.SelectContext(ctx, &users, query, args...); err != nil {
		return nil, fmt.Errorf("db list users: %w", err)
	}

	totalPages := int(total) / p.Limit()
	if int(total)%p.Limit() != 0 {
		totalPages++
	}

	return &domain.PaginatedResult[domain.User]{
		Data: users, Total: total,
		Page: p.Page, PageSize: p.Limit(), TotalPages: totalPages,
	}, nil
}

func (r *userRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists,
		`SELECT EXISTS(SELECT 1 FROM users WHERE email=$1 AND deleted_at IS NULL)`, email)
	return exists, err
}

// ── helpers ────────────────────────────────────────────────────────────────

var allowedColumns = map[string]bool{
	"name": true, "email": true, "created_at": true, "updated_at": true,
}

func sanitizeColumn(col string) string {
	if allowedColumns[col] {
		return col
	}
	return "created_at"
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "unique")
}
