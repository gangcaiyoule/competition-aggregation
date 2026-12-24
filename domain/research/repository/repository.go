package repository

import (
	"context"
	"time"

	domain "competition-aggregation/domain/research"
)

type Repository interface {
	GetOrCreate(ctx context.Context, runDate time.Time, runType string) (domain.Run, bool, error)
	GetByID(ctx context.Context, id string) (domain.Run, error)
	GetLatest(ctx context.Context) (domain.Run, error)
	ResetFailed(ctx context.Context, id string) error
	Claim(ctx context.Context, id string) (bool, error)
	Complete(ctx context.Context, id string, status domain.Status, stats domain.Stats, errorMessage *string) error
	SaveRawResult(ctx context.Context, runID string, raw []byte) error
}
