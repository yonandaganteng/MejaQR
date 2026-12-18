package repository

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mejaqr/backend/internal/model"
)

type ReviewRepository struct {
	pool *pgxpool.Pool
}

func NewReviewRepository(pool *pgxpool.Pool) *ReviewRepository {
	return &ReviewRepository{pool: pool}
}

func (r *ReviewRepository) Create(ctx context.Context, cafeID string, rating int, comment, customerName, customerContact string) (string, error) {
	const q = `
		INSERT INTO internal_reviews (cafe_id, rating, comment, customer_name, customer_contact)
		VALUES ($1::uuid, $2, $3, $4, $5)
		RETURNING id::text
	`
	var id string
	err := r.pool.QueryRow(ctx, q, cafeID, rating, comment, customerName, customerContact).Scan(&id)
	return id, err
}

func (r *ReviewRepository) ListByCafe(ctx context.Context, cafeID string, resolvedFilter *bool) ([]model.InternalReview, error) {
	const q = `
		SELECT id::text, cafe_id::text, rating, comment, customer_name, customer_contact, is_resolved, created_at
		FROM internal_reviews
		WHERE cafe_id = $1::uuid
		  AND ($2::boolean IS NULL OR is_resolved = $2)
		ORDER BY created_at DESC
		LIMIT 100
	`
	rows, err := r.pool.Query(ctx, q, cafeID, resolvedFilter)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reviews := make([]model.InternalReview, 0)
	for rows.Next() {
		var rev model.InternalReview
		if err := rows.Scan(
			&rev.ID, &rev.CafeID, &rev.Rating, &rev.Comment,
			&rev.CustomerName, &rev.CustomerContact, &rev.IsResolved, &rev.CreatedAt,
		); err != nil {
			return nil, err
		}
		reviews = append(reviews, rev)
	}
	return reviews, rows.Err()
}

func (r *ReviewRepository) SetResolved(ctx context.Context, cafeID, reviewID string, resolved bool) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE internal_reviews SET is_resolved = $3 WHERE id = $1::uuid AND cafe_id = $2::uuid`,
		reviewID, cafeID, resolved,
	)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}
