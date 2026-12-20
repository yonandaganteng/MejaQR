package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mejaqr/backend/pkg/model"
)

type MenuRepository struct {
	pool *pgxpool.Pool
}

func NewMenuRepository(pool *pgxpool.Pool) *MenuRepository {
	return &MenuRepository{pool: pool}
}

func (r *MenuRepository) ListPublicByCafe(ctx context.Context, cafeID string) ([]model.MenuItem, error) {
	const q = `
		SELECT m.id::text, m.category_id::text, m.name, m.description, m.price, m.image_url,
		       m.is_best_seller, m.is_sold_out, m.sort_order
		FROM menu_items m
		LEFT JOIN categories c ON c.id = m.category_id AND c.cafe_id = m.cafe_id
		WHERE m.cafe_id = $1::uuid
		  AND m.is_available = TRUE
		  AND (m.category_id IS NULL OR c.is_active = TRUE)
		ORDER BY m.is_sold_out ASC, m.sort_order ASC, m.created_at ASC
	`
	rows, err := r.pool.Query(ctx, q, cafeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.MenuItem, 0)
	for rows.Next() {
		var item model.MenuItem
		if err := rows.Scan(
			&item.ID, &item.CategoryID, &item.Name, &item.Description, &item.Price,
			&item.ImageURL, &item.IsBestSeller, &item.IsSoldOut, &item.SortOrder,
		); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *MenuRepository) ListByCafe(ctx context.Context, cafeID string) ([]model.MenuItem, error) {
	const q = `
		SELECT id::text, cafe_id::text, category_id::text, name, description, price, image_url,
		       is_best_seller, is_sold_out, is_available, sort_order
		FROM menu_items
		WHERE cafe_id = $1::uuid
		ORDER BY sort_order ASC, created_at ASC
	`
	rows, err := r.pool.Query(ctx, q, cafeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := make([]model.MenuItem, 0)
	for rows.Next() {
		var item model.MenuItem
		var available bool
		if err := rows.Scan(
			&item.ID, &item.CafeID, &item.CategoryID, &item.Name, &item.Description,
			&item.Price, &item.ImageURL, &item.IsBestSeller, &item.IsSoldOut, &available, &item.SortOrder,
		); err != nil {
			return nil, err
		}
		item.IsAvailable = &available
		items = append(items, item)
	}
	return items, rows.Err()
}

type CreateMenuItemParams struct {
	CafeID       string
	CategoryID   *string
	Name         string
	Description  string
	Price        int
	ImageURL     string
	IsBestSeller bool
	IsSoldOut    bool
	SortOrder    int
}

func ensureCategoryBelongsToCafe(ctx context.Context, tx pgx.Tx, cafeID, categoryID string) error {
	var ok string
	err := tx.QueryRow(
		ctx,
		`SELECT id::text FROM categories WHERE id = $1::uuid AND cafe_id = $2::uuid`,
		categoryID, cafeID,
	).Scan(&ok)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrCategoryNotFound
	}
	return err
}

func (r *MenuRepository) Create(ctx context.Context, p CreateMenuItemParams) (*model.MenuItem, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if p.CategoryID != nil && *p.CategoryID != "" {
		if err := ensureCategoryBelongsToCafe(ctx, tx, p.CafeID, *p.CategoryID); err != nil {
			return nil, err
		}
	}

	const q = `
		INSERT INTO menu_items (
			cafe_id, category_id, name, description, price, image_url, is_best_seller, is_sold_out, sort_order
		)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id::text, cafe_id::text, category_id::text, name, description, price, image_url,
		          is_best_seller, is_sold_out, is_available, sort_order
	`
	var item model.MenuItem
	var available bool
	err = tx.QueryRow(ctx, q,
		p.CafeID, p.CategoryID, p.Name, p.Description, p.Price, p.ImageURL,
		p.IsBestSeller, p.IsSoldOut, p.SortOrder,
	).Scan(
		&item.ID, &item.CafeID, &item.CategoryID, &item.Name, &item.Description,
		&item.Price, &item.ImageURL, &item.IsBestSeller, &item.IsSoldOut, &available, &item.SortOrder,
	)
	if err != nil {
		return nil, err
	}
	item.IsAvailable = &available

	if _, err := tx.Exec(ctx, `UPDATE cafes SET menu_version = menu_version + 1 WHERE id = $1::uuid`, p.CafeID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

type UpdateMenuItemParams struct {
	CategoryID    *string
	SetCategory   bool
	Name          *string
	Description   *string
	Price         *int
	ImageURL      *string
	IsBestSeller  *bool
	IsSoldOut     *bool
	IsAvailable   *bool
	SortOrder     *int
}

func (r *MenuRepository) Update(ctx context.Context, cafeID, itemID string, p UpdateMenuItemParams) (*model.MenuItem, string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldImageURL string
	err = tx.QueryRow(
		ctx,
		`SELECT image_url FROM menu_items WHERE id = $1::uuid AND cafe_id = $2::uuid FOR UPDATE`,
		itemID, cafeID,
	).Scan(&oldImageURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}

	if p.SetCategory && p.CategoryID != nil && *p.CategoryID != "" {
		if err := ensureCategoryBelongsToCafe(ctx, tx, cafeID, *p.CategoryID); err != nil {
			return nil, "", err
		}
	}

	const q = `
		UPDATE menu_items
		SET category_id    = CASE WHEN $3 THEN $4::uuid ELSE category_id END,
		    name           = COALESCE($5, name),
		    description    = COALESCE($6, description),
		    price          = COALESCE($7, price),
		    image_url      = COALESCE($8, image_url),
		    is_best_seller = COALESCE($9, is_best_seller),
		    is_sold_out    = COALESCE($10, is_sold_out),
		    is_available   = COALESCE($11, is_available),
		    sort_order     = COALESCE($12, sort_order)
		WHERE id = $1::uuid AND cafe_id = $2::uuid
		RETURNING id::text, cafe_id::text, category_id::text, name, description, price, image_url,
		          is_best_seller, is_sold_out, is_available, sort_order
	`
	var item model.MenuItem
	var available bool
	err = tx.QueryRow(ctx, q,
		itemID, cafeID, p.SetCategory, p.CategoryID, p.Name, p.Description,
		p.Price, p.ImageURL, p.IsBestSeller, p.IsSoldOut, p.IsAvailable, p.SortOrder,
	).Scan(
		&item.ID, &item.CafeID, &item.CategoryID, &item.Name, &item.Description,
		&item.Price, &item.ImageURL, &item.IsBestSeller, &item.IsSoldOut, &available, &item.SortOrder,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	item.IsAvailable = &available

	if _, err := tx.Exec(ctx, `UPDATE cafes SET menu_version = menu_version + 1 WHERE id = $1::uuid`, cafeID); err != nil {
		return nil, "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, "", err
	}
	return &item, oldImageURL, nil
}

func (r *MenuRepository) SetSoldOut(ctx context.Context, cafeID, itemID string, soldOut bool) (int64, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	tag, err := tx.Exec(ctx,
		`UPDATE menu_items SET is_sold_out = $3 WHERE id = $1::uuid AND cafe_id = $2::uuid`,
		itemID, cafeID, soldOut,
	)
	if err != nil {
		return 0, err
	}
	if tag.RowsAffected() == 0 {
		return 0, ErrNotFound
	}

	var menuVersion int64
	if err := tx.QueryRow(ctx,
		`UPDATE cafes SET menu_version = menu_version + 1 WHERE id = $1::uuid RETURNING menu_version`,
		cafeID,
	).Scan(&menuVersion); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return menuVersion, nil
}

func (r *MenuRepository) Delete(ctx context.Context, cafeID, itemID string) (string, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldImageURL string
	err = tx.QueryRow(
		ctx,
		`DELETE FROM menu_items WHERE id = $1::uuid AND cafe_id = $2::uuid RETURNING image_url`,
		itemID, cafeID,
	).Scan(&oldImageURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}

	if _, err := tx.Exec(ctx, `UPDATE cafes SET menu_version = menu_version + 1 WHERE id = $1::uuid`, cafeID); err != nil {
		return "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return "", err
	}
	return oldImageURL, nil
}
