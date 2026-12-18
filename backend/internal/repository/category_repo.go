package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mejaqr/backend/internal/model"
)

type CategoryRepository struct {
	pool *pgxpool.Pool
}

func NewCategoryRepository(pool *pgxpool.Pool) *CategoryRepository {
	return &CategoryRepository{pool: pool}
}

func (r *CategoryRepository) ListPublicByCafe(ctx context.Context, cafeID string) ([]model.Category, error) {
	const q = `
		SELECT id::text, name, slug, sort_order
		FROM categories
		WHERE cafe_id = $1::uuid AND is_active = TRUE
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.pool.Query(ctx, q, cafeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.Category, 0)
	for rows.Next() {
		var cat model.Category
		if err := rows.Scan(&cat.ID, &cat.Name, &cat.Slug, &cat.SortOrder); err != nil {
			return nil, err
		}
		categories = append(categories, cat)
	}
	return categories, rows.Err()
}

func (r *CategoryRepository) ListByCafe(ctx context.Context, cafeID string) ([]model.Category, error) {
	const q = `
		SELECT id::text, cafe_id::text, name, slug, sort_order, is_active
		FROM categories
		WHERE cafe_id = $1::uuid
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.pool.Query(ctx, q, cafeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	categories := make([]model.Category, 0)
	for rows.Next() {
		var cat model.Category
		var active bool
		if err := rows.Scan(&cat.ID, &cat.CafeID, &cat.Name, &cat.Slug, &cat.SortOrder, &active); err != nil {
			return nil, err
		}
		cat.IsActive = &active
		categories = append(categories, cat)
	}
	return categories, rows.Err()
}

func (r *CategoryRepository) Create(ctx context.Context, cafeID, name, slug string, sortOrder int) (*model.Category, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const q = `
		INSERT INTO categories (cafe_id, name, slug, sort_order)
		VALUES ($1::uuid, $2, $3, $4)
		RETURNING id::text, cafe_id::text, name, slug, sort_order, is_active
	`
	var cat model.Category
	var active bool
	err = tx.QueryRow(ctx, q, cafeID, name, slug, sortOrder).Scan(
		&cat.ID, &cat.CafeID, &cat.Name, &cat.Slug, &cat.SortOrder, &active,
	)
	if err != nil {
		return nil, err
	}
	cat.IsActive = &active

	if _, err := tx.Exec(ctx, `UPDATE cafes SET menu_version = menu_version + 1 WHERE id = $1::uuid`, cafeID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *CategoryRepository) Update(ctx context.Context, cafeID, categoryID string, name, slug *string, sortOrder *int, isActive *bool) (*model.Category, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	const q = `
		UPDATE categories
		SET name       = COALESCE($3, name),
		    slug       = COALESCE($4, slug),
		    sort_order = COALESCE($5, sort_order),
		    is_active  = COALESCE($6, is_active)
		WHERE id = $1::uuid AND cafe_id = $2::uuid
		RETURNING id::text, cafe_id::text, name, slug, sort_order, is_active
	`
	var cat model.Category
	var active bool
	err = tx.QueryRow(ctx, q, categoryID, cafeID, name, slug, sortOrder, isActive).Scan(
		&cat.ID, &cat.CafeID, &cat.Name, &cat.Slug, &cat.SortOrder, &active,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	cat.IsActive = &active

	if _, err := tx.Exec(ctx, `UPDATE cafes SET menu_version = menu_version + 1 WHERE id = $1::uuid`, cafeID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &cat, nil
}

func (r *CategoryRepository) Delete(ctx context.Context, cafeID, categoryID string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx, `DELETE FROM categories WHERE id = $1::uuid AND cafe_id = $2::uuid`, categoryID, cafeID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}

	if _, err := tx.Exec(ctx, `UPDATE cafes SET menu_version = menu_version + 1 WHERE id = $1::uuid`, cafeID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}
