package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	domain "competition-aggregation/domain/competition"
	"competition-aggregation/types/dbmodel"
	"competition-aggregation/types/errno"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CompetitionRepository struct{ db *pgxpool.Pool }

func NewCompetitionRepository(db *pgxpool.Pool) *CompetitionRepository {
	return &CompetitionRepository{db: db}
}

func (r *CompetitionRepository) List(ctx context.Context, filter domain.ListFilter) ([]domain.Competition, int64, error) {
	where := []string{"1=1"}
	args := make([]any, 0)
	add := func(expression string, value any) {
		args = append(args, value)
		where = append(where, fmt.Sprintf(expression, len(args)))
	}
	if filter.Keyword != "" {
		like := "%" + filter.Keyword + "%"
		args = append(args, like, like, like, like)
		where = append(where, fmt.Sprintf("(title ILIKE $%d OR summary ILIKE $%d OR organizer ILIKE $%d OR company ILIKE $%d)", len(args)-3, len(args)-2, len(args)-1, len(args)))
	}
	if filter.Company != "" {
		add("company = $%d", filter.Company)
	}
	if filter.Organizer != "" {
		add("organizer = $%d", filter.Organizer)
	}
	if filter.CompetitionType != "" {
		add("competition_type = $%d", filter.CompetitionType)
	}
	if filter.Status != "" {
		add("status = $%d", filter.Status)
	}
	if filter.RegistrationDeadlineFrom != "" {
		add("registration_deadline >= $%d", filter.RegistrationDeadlineFrom)
	}
	if filter.RegistrationDeadlineTo != "" {
		add("registration_deadline <= $%d", filter.RegistrationDeadlineTo)
	}

	base := "FROM competitions WHERE " + strings.Join(where, " AND ")
	var total int64
	if err := r.db.QueryRow(ctx, "SELECT COUNT(*) "+base, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	sort := "updated_at DESC"
	switch filter.Sort {
	case "updated_at_asc":
		sort = "updated_at ASC"
	case "registration_deadline_asc":
		sort = "registration_deadline ASC NULLS LAST"
	case "registration_deadline_desc":
		sort = "registration_deadline DESC NULLS LAST"
	case "last_seen_desc":
		sort = "last_seen_at DESC"
	}
	page := filter.Page
	if page <= 0 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	queryArgs := append([]any{}, args...)
	queryArgs = append(queryArgs, pageSize, (page-1)*pageSize)
	query := "SELECT id,title,normalized_title,organizer,company,summary,summary_short,competition_type,status,registration_deadline,submission_deadline,official_url,source_url,confidence,first_seen_at,last_seen_at,created_at,updated_at " + base + " ORDER BY " + sort + fmt.Sprintf(" LIMIT $%d OFFSET $%d", len(queryArgs)-1, len(queryArgs))
	rows, err := r.db.Query(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := make([]domain.Competition, 0)
	for rows.Next() {
		item, err := scanCompetition(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *CompetitionRepository) GetByID(ctx context.Context, id string) (domain.Competition, error) {
	item, err := scanCompetition(r.db.QueryRow(ctx, competitionSelect+" WHERE id=$1", id))
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Competition{}, errno.ErrCompetitionNotFound
	}
	return item, err
}

func (r *CompetitionRepository) FindByOfficialURL(ctx context.Context, normalizedURL string) (*domain.Competition, error) {
	if normalizedURL == "" {
		return nil, nil
	}
	item, err := scanCompetition(r.db.QueryRow(ctx, competitionSelect+" WHERE normalized_official_url=$1", normalizedURL))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CompetitionRepository) FindByMatchKey(ctx context.Context, key domain.MatchKey) (*domain.Competition, error) {
	item, err := scanCompetition(r.db.QueryRow(ctx, competitionSelect+" WHERE normalized_title=$1 AND COALESCE(company,'')=$2 AND COALESCE(organizer,'')=$3 AND registration_deadline IS NOT DISTINCT FROM $4::date AND submission_deadline IS NOT DISTINCT FROM $5::date LIMIT 1", key.NormalizedTitle, key.Company, key.Organizer, key.RegistrationDeadline, key.SubmissionDeadline))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CompetitionRepository) Create(ctx context.Context, item domain.Competition) error {
	_, err := r.db.Exec(ctx, `INSERT INTO competitions (id,title,normalized_title,organizer,company,summary,summary_short,competition_type,status,registration_deadline,submission_deadline,official_url,normalized_official_url,source_url,confidence,first_seen_at,last_seen_at,created_at,updated_at) VALUES ($1,$2,$3,NULLIF($4,''),NULLIF($5,''),$6,NULLIF($7,''),$8,$9,$10,$11,NULLIF($12,''),NULLIF($13,''),NULLIF($14,''),$15,$16,$17,$18,$19)`, item.ID, item.Title, item.NormalizedTitle, item.Organizer, item.Company, item.Summary, item.SummaryShort, item.CompetitionType, item.Status, item.RegistrationDeadline, item.SubmissionDeadline, item.OfficialURL, domain.NormalizeURL(item.OfficialURL), item.SourceURL, item.Confidence, item.FirstSeenAt, item.LastSeenAt, item.CreatedAt, item.UpdatedAt)
	return err
}

func (r *CompetitionRepository) TouchLastSeen(ctx context.Context, id string, seenAt time.Time) error {
	_, err := r.db.Exec(ctx, `UPDATE competitions SET last_seen_at=$2 WHERE id=$1`, id, seenAt)
	return err
}
func (r *CompetitionRepository) Update(ctx context.Context, item domain.Competition) error {
	_, err := r.db.Exec(ctx, `UPDATE competitions SET title=$2,normalized_title=$3,organizer=NULLIF($4,''),company=NULLIF($5,''),summary=$6,summary_short=NULLIF($7,''),competition_type=$8,status=$9,registration_deadline=$10,submission_deadline=$11,official_url=NULLIF($12,''),normalized_official_url=NULLIF($13,''),source_url=NULLIF($14,''),confidence=$15,last_seen_at=$16,updated_at=$17 WHERE id=$1`, item.ID, item.Title, item.NormalizedTitle, item.Organizer, item.Company, item.Summary, item.SummaryShort, item.CompetitionType, item.Status, item.RegistrationDeadline, item.SubmissionDeadline, item.OfficialURL, domain.NormalizeURL(item.OfficialURL), item.SourceURL, item.Confidence, item.LastSeenAt, item.UpdatedAt)
	return err
}

func (r *CompetitionRepository) UpdateSummaryShort(ctx context.Context, id, summary string) error {
	_, err := r.db.Exec(ctx, `UPDATE competitions SET summary_short=$2,updated_at=NOW() WHERE id=$1`, id, summary)
	return err
}

const competitionSelect = `SELECT id,title,normalized_title,organizer,company,summary,summary_short,competition_type,status,registration_deadline,submission_deadline,official_url,source_url,confidence,first_seen_at,last_seen_at,created_at,updated_at FROM competitions`

type rowScanner interface{ Scan(dest ...any) error }

func scanCompetition(row rowScanner) (domain.Competition, error) {
	var item dbmodel.Competition
	err := row.Scan(&item.ID, &item.Title, &item.NormalizedTitle, &item.Organizer, &item.Company, &item.Summary, &item.SummaryShort, &item.CompetitionType, &item.Status, &item.RegistrationDeadline, &item.SubmissionDeadline, &item.OfficialURL, &item.SourceURL, &item.Confidence, &item.FirstSeenAt, &item.LastSeenAt, &item.CreatedAt, &item.UpdatedAt)
	return toDomain(item), err
}

func toDomain(item dbmodel.Competition) domain.Competition {
	return domain.Competition{ID: item.ID, Title: item.Title, NormalizedTitle: item.NormalizedTitle, Organizer: value(item.Organizer), Company: value(item.Company), Summary: item.Summary, SummaryShort: item.SummaryShort, CompetitionType: domain.Type(item.CompetitionType), Status: domain.Status(item.Status), RegistrationDeadline: item.RegistrationDeadline, SubmissionDeadline: item.SubmissionDeadline, OfficialURL: value(item.OfficialURL), SourceURL: value(item.SourceURL), Confidence: item.Confidence, FirstSeenAt: item.FirstSeenAt, LastSeenAt: item.LastSeenAt, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}

func value(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
