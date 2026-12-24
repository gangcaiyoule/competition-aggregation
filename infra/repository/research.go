package repository

import (
	"context"
	"errors"
	"time"

	domain "competition-aggregation/domain/research"
	"competition-aggregation/types/dbmodel"
	"competition-aggregation/types/errno"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ResearchRepository struct{ db *pgxpool.Pool }

func NewResearchRepository(db *pgxpool.Pool) *ResearchRepository { return &ResearchRepository{db: db} }

func (r *ResearchRepository) GetOrCreate(ctx context.Context, runDate time.Time, runType string) (domain.Run, bool, error) {
	id := runDate.Format("20060102") + "-" + runType
	var model dbmodel.ResearchRun
	err := r.db.QueryRow(ctx, `INSERT INTO research_runs (id,run_date,run_type,status,raw_result_count,created_count,updated_count,skipped_count,created_at,updated_at) VALUES ($1,$2,$3,'pending',0,0,0,0,NOW(),NOW()) ON CONFLICT (run_date,run_type) DO NOTHING RETURNING id,run_date,run_type,status,started_at,finished_at,raw_result_count,created_count,updated_count,skipped_count,error_message,created_at,updated_at`, id, runDate, runType).Scan(&model.ID, &model.RunDate, &model.RunType, &model.Status, &model.StartedAt, &model.FinishedAt, &model.RawResultCount, &model.CreatedCount, &model.UpdatedCount, &model.SkippedCount, &model.ErrorMessage, &model.CreatedAt, &model.UpdatedAt)
	if err == nil {
		return toRun(model), true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return domain.Run{}, false, err
	}
	run, err := r.get(ctx, `WHERE run_date=$1 AND run_type=$2`, runDate, runType)
	return run, false, err
}

func (r *ResearchRepository) GetByID(ctx context.Context, id string) (domain.Run, error) {
	run, err := r.get(ctx, `WHERE id=$1`, id)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Run{}, errno.ErrResearchRunNotFound
	}
	return run, err
}

func (r *ResearchRepository) GetLatest(ctx context.Context) (domain.Run, error) {
	run, err := r.get(ctx, `ORDER BY run_date DESC, created_at DESC LIMIT 1`)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Run{}, errno.ErrResearchRunNotFound
	}
	return run, err
}

func (r *ResearchRepository) ResetFailed(ctx context.Context, id string) error {
	result, err := r.db.Exec(ctx, `UPDATE research_runs SET status='pending',started_at=NULL,finished_at=NULL,error_message=NULL,raw_result_count=0,created_count=0,updated_count=0,skipped_count=0,updated_at=NOW() WHERE id=$1 AND status='failed'`, id)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return errno.ErrResearchRunConflict
	}
	return nil
}

func (r *ResearchRepository) Claim(ctx context.Context, id string) (bool, error) {
	result, err := r.db.Exec(ctx, `UPDATE research_runs SET status='running',started_at=NOW(),finished_at=NULL,updated_at=NOW() WHERE id=$1 AND status='pending'`, id)
	return result.RowsAffected() == 1, err
}

func (r *ResearchRepository) Complete(ctx context.Context, id string, status domain.Status, stats domain.Stats, errorMessage *string) error {
	_, err := r.db.Exec(ctx, `UPDATE research_runs SET status=$2,finished_at=NOW(),raw_result_count=$3,created_count=$4,updated_count=$5,skipped_count=$6,error_message=$7,updated_at=NOW() WHERE id=$1`, id, status, stats.RawResultCount, stats.CreatedCount, stats.UpdatedCount, stats.SkippedCount, errorMessage)
	return err
}

func (r *ResearchRepository) SaveRawResult(ctx context.Context, runID string, raw []byte) error {
	_, err := r.db.Exec(ctx, `INSERT INTO research_results (id,run_id,raw_json,created_at) VALUES (gen_random_uuid(),$1,$2::jsonb,NOW())`, runID, raw)
	return err
}

func (r *ResearchRepository) get(ctx context.Context, suffix string, args ...any) (domain.Run, error) {
	var model dbmodel.ResearchRun
	err := r.db.QueryRow(ctx, `SELECT id,run_date,run_type,status,started_at,finished_at,raw_result_count,created_count,updated_count,skipped_count,error_message,created_at,updated_at FROM research_runs `+suffix, args...).Scan(&model.ID, &model.RunDate, &model.RunType, &model.Status, &model.StartedAt, &model.FinishedAt, &model.RawResultCount, &model.CreatedCount, &model.UpdatedCount, &model.SkippedCount, &model.ErrorMessage, &model.CreatedAt, &model.UpdatedAt)
	return toRun(model), err
}

func toRun(item dbmodel.ResearchRun) domain.Run {
	return domain.Run{ID: item.ID, RunDate: item.RunDate, RunType: item.RunType, Status: domain.Status(item.Status), StartedAt: item.StartedAt, FinishedAt: item.FinishedAt, RawResultCount: item.RawResultCount, CreatedCount: item.CreatedCount, UpdatedCount: item.UpdatedCount, SkippedCount: item.SkippedCount, ErrorMessage: item.ErrorMessage, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
