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

type productRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db *sqlx.DB) domain.ProductRepository {
	return &productRepository{db: db}
}

func (r *productRepository) Create(ctx context.Context, p *domain.Product) error {
	query := `
		INSERT INTO products (id, name, description, price, stock, category, image_url, created_by, created_at, updated_at)
		VALUES (:id, :name, :description, :price, :stock, :category, :image_url, :created_by, NOW(), NOW())`
	_, err := r.db.NamedExecContext(ctx, query, p)
	return err
}

func (r *productRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Product, error) {
	var p domain.Product
	err := r.db.GetContext(ctx, &p,
		`SELECT * FROM products WHERE id=$1 AND deleted_at IS NULL`, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrNotFound
		}
		return nil, fmt.Errorf("db get product: %w", err)
	}
	return &p, nil
}

func (r *productRepository) Update(ctx context.Context, p *domain.Product) error {
	p.UpdatedAt = time.Now()
	query := `
		UPDATE products
		SET name=:name, description=:description, price=:price, stock=:stock,
		    category=:category, image_url=:image_url, updated_at=:updated_at
		WHERE id=:id AND deleted_at IS NULL`
	res, err := r.db.NamedExecContext(ctx, query, p)
	if err != nil {
		return fmt.Errorf("db update product: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *productRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE products SET deleted_at=NOW() WHERE id=$1 AND deleted_at IS NULL`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *productRepository) List(ctx context.Context, p domain.PaginationParams) (*domain.PaginatedResult[domain.Product], error) {
	args := []any{}
	where := []string{"deleted_at IS NULL"}
	i := 1

	if p.Search != "" {
		where = append(where, fmt.Sprintf("(name ILIKE $%d OR category ILIKE $%d)", i, i+1))
		like := "%" + p.Search + "%"
		args = append(args, like, like)
		i += 2
	}

	whereClause := "WHERE " + strings.Join(where, " AND ")

	var total int64
	if err := r.db.GetContext(ctx, &total,
		"SELECT COUNT(*) FROM products "+whereClause, args...); err != nil {
		return nil, err
	}

	args = append(args, p.Limit(), p.Offset())
	query := fmt.Sprintf(
		"SELECT * FROM products %s ORDER BY created_at DESC LIMIT $%d OFFSET $%d",
		whereClause, i, i+1,
	)

	var products []domain.Product
	if err := r.db.SelectContext(ctx, &products, query, args...); err != nil {
		return nil, fmt.Errorf("db list products: %w", err)
	}

	totalPages := int(total) / p.Limit()
	if int(total)%p.Limit() != 0 {
		totalPages++
	}

	return &domain.PaginatedResult[domain.Product]{
		Data: products, Total: total,
		Page: p.Page, PageSize: p.Limit(), TotalPages: totalPages,
	}, nil
}
