package repository

import (
	"context"
	"time"

	domain "competition-aggregation/domain/competition"
)

type Repository interface {
	List(ctx context.Context, filter domain.ListFilter) ([]domain.Competition, int64, error)
	GetByID(ctx context.Context, id string) (domain.Competition, error)
	FindByOfficialURL(ctx context.Context, normalizedURL string) (*domain.Competition, error)
	FindByMatchKey(ctx context.Context, key domain.MatchKey) (*domain.Competition, error)
	Create(ctx context.Context, competition domain.Competition) error
	Update(ctx context.Context, competition domain.Competition) error
	TouchLastSeen(ctx context.Context, id string, seenAt time.Time) error

	UpdateSummaryShort(ctx context.Context, id, summary string) error
}
