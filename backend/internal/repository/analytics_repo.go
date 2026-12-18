package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mejaqr/backend/internal/model"
)

type AnalyticsRepository struct {
	pool *pgxpool.Pool
}

func NewAnalyticsRepository(pool *pgxpool.Pool) *AnalyticsRepository {
	return &AnalyticsRepository{pool: pool}
}

func (r *AnalyticsRepository) RecordEvent(ctx context.Context, cafeID, eventType string, metadata map[string]any) error {
	metaBytes := []byte("{}")
	if len(metadata) > 0 {
		if encoded, err := json.Marshal(metadata); err == nil {
			metaBytes = encoded
		}
	}

	const q = `
		INSERT INTO analytics_events (cafe_id, event_type, metadata)
		VALUES ($1::uuid, $2, $3::jsonb)
	`
	_, err := r.pool.Exec(ctx, q, cafeID, eventType, string(metaBytes))
	return err
}

func (r *AnalyticsRepository) Summary(ctx context.Context, cafeID string, days int) (*model.AnalyticsSummary, error) {
	const q = `
		SELECT
			COALESCE(COUNT(*) FILTER (WHERE event_type = 'page_view'), 0)::int,
			COALESCE(COUNT(*) FILTER (WHERE event_type = 'gmaps_click'), 0)::int,
			COALESCE(COUNT(*) FILTER (WHERE event_type = 'review_redirect'), 0)::int,
			COALESCE(COUNT(*) FILTER (WHERE event_type = 'internal_review'), 0)::int
		FROM analytics_events
		WHERE cafe_id = $1::uuid
		  AND created_at >= NOW() - ($2 * INTERVAL '1 day')
	`
	summary := &model.AnalyticsSummary{Days: days}
	err := r.pool.QueryRow(ctx, q, cafeID, days).Scan(
		&summary.PageViews,
		&summary.GmapsClicks,
		&summary.ReviewRedirects,
		&summary.InternalReviews,
	)
	return summary, err
}
