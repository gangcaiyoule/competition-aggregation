package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type ChangeRepository struct{ db *pgxpool.Pool }

func NewChangeRepository(db *pgxpool.Pool) *ChangeRepository { return &ChangeRepository{db: db} }
func (r *ChangeRepository) Record(ctx context.Context, competitionID, fieldName string, oldValue, newValue *string) error {
	_, err := r.db.Exec(ctx, `INSERT INTO competition_changes (id,competition_id,field_name,old_value,new_value,detected_at) VALUES (gen_random_uuid(),$1,$2,$3,$4,$5)`, competitionID, fieldName, oldValue, newValue, time.Now().UTC())
	return err
}
