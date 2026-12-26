package competition

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"sort"
	"strings"
	"time"

	domain "competition-aggregation/domain/competition"
	"competition-aggregation/domain/competition/repository"
	"competition-aggregation/types/errno"
)

type Service struct {
	repo repository.Repository
	now  func() time.Time
}

func NewService(repo repository.Repository) *Service {
	return &Service{repo: repo, now: time.Now}
}

type UpsertResult struct {
	Action         string
	CompetitionID  string
	SummaryChanged bool
}

type ListResult struct {
	Items      []domain.Competition
	Total      int64
	Page       int
	PageSize   int
	TotalPages int
}

func (s *Service) List(ctx context.Context, filter domain.ListFilter) (ListResult, error) {
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 20
	}
	if filter.PageSize > 100 {
		return ListResult{}, errno.ErrInvalidParameter
	}
	items, total, err := s.repo.List(ctx, filter)
	if err != nil {
		return ListResult{}, err
	}
	totalPages := int(total) / filter.PageSize
	if total%int64(filter.PageSize) != 0 {
		totalPages++
	}
	return ListResult{Items: items, Total: total, Page: filter.Page, PageSize: filter.PageSize, TotalPages: totalPages}, nil
}

func (s *Service) Get(ctx context.Context, id string) (domain.Competition, error) {
	item, err := s.repo.GetByID(ctx, id)
	if errors.Is(err, errno.ErrCompetitionNotFound) {
		return domain.Competition{}, err
	}
	return item, err
}

func (s *Service) Filters(ctx context.Context) (Filters, error) {
	items, _, err := s.repo.List(ctx, domain.ListFilter{Page: 1, PageSize: 10000, Sort: "updated_at_desc"})
	if err != nil {
		return Filters{}, err
	}
	companies := uniqueSorted(items, func(c domain.Competition) string { return c.Company })
	organizers := uniqueSorted(items, func(c domain.Competition) string { return c.Organizer })
	return Filters{
		Companies:  companies,
		Organizers: organizers,
		CompetitionTypes: []Option{
			{Value: string(domain.TypeHackathon), Label: "黑客松"},
			{Value: string(domain.TypeAIChallenge), Label: "AI 挑战赛"},
			{Value: string(domain.TypeDeveloperContest), Label: "开发者大赛"},
			{Value: string(domain.TypeInnovation), Label: "创新类比赛"},
			{Value: string(domain.TypeOther), Label: "其他"},
		},
		Statuses: []Option{
			{Value: string(domain.StatusAnnounced), Label: "已发布"},
			{Value: string(domain.StatusRegistrationOpen), Label: "报名中"},
			{Value: string(domain.StatusSubmissionOpen), Label: "提交作品中"},
			{Value: string(domain.StatusFinished), Label: "已结束"},
			{Value: string(domain.StatusUnknown), Label: "状态未知"},
		},
	}, nil
}

type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

type Filters struct {
	Companies        []string `json:"companies"`
	Organizers       []string `json:"organizers"`
	CompetitionTypes []Option `json:"competition_types"`
	Statuses         []Option `json:"statuses"`
}

func (s *Service) UpsertWithResult(ctx context.Context, input domain.Input) (UpsertResult, error) {
	if !input.Valid() {
		return UpsertResult{}, errno.ErrInvalidParameter
	}
	input.Title = strings.TrimSpace(input.Title)
	input.OfficialURL = domain.NormalizeURL(input.OfficialURL)
	input.SourceURL = domain.NormalizeURL(input.SourceURL)
	input.CompetitionType = normalizeType(input.CompetitionType)
	input.Status = normalizeStatus(input.Status)

	var existing *domain.Competition
	var err error
	if input.OfficialURL != "" {
		existing, err = s.repo.FindByOfficialURL(ctx, input.OfficialURL)
		if err != nil {
			return UpsertResult{}, err
		}
	}
	if existing == nil {
		existing, err = s.repo.FindByMatchKey(ctx, input.MatchKey())
		if err != nil {
			return UpsertResult{}, err
		}
	}
	if existing == nil {
		now := s.now()
		item := domain.Competition{
			ID: newID(), Title: input.Title, NormalizedTitle: domain.NormalizeTitle(input.Title),
			Organizer: input.Organizer, Company: input.Company, Summary: input.Summary,
			CompetitionType: input.CompetitionType, Status: input.Status,
			RegistrationDeadline: input.RegistrationDeadline, SubmissionDeadline: input.SubmissionDeadline,
			OfficialURL: input.OfficialURL, SourceURL: input.SourceURL, Confidence: input.Confidence,
			FirstSeenAt: now, LastSeenAt: now, CreatedAt: now, UpdatedAt: now,
		}
		if err := s.repo.Create(ctx, item); err != nil {
			return UpsertResult{}, err
		}
		return UpsertResult{Action: "created", CompetitionID: item.ID, SummaryChanged: true}, nil
	}

	changed := false
	updateString := func(current *string, incoming string) string {
		if incoming != "" && (current == nil || *current != incoming) {
			changed = true
			return incoming
		}
		if current != nil {
			return *current
		}
		return ""
	}
	item := *existing
	if item.Title != input.Title {
		item.Title = input.Title
		changed = true
	}
	normalizedTitle := domain.NormalizeTitle(input.Title)
	if item.NormalizedTitle != normalizedTitle {
		item.NormalizedTitle = normalizedTitle
		changed = true
	}
	item.Organizer = updateString(pointer(existing.Organizer), input.Organizer)
	item.Company = updateString(pointer(existing.Company), input.Company)
	if input.Summary != "" && item.Summary != input.Summary {
		item.Summary = input.Summary
		changed = true
	}
	if input.CompetitionType != "" && item.CompetitionType != input.CompetitionType {
		item.CompetitionType = input.CompetitionType
		changed = true
	}
	if input.Status != "" && item.Status != input.Status {
		item.Status = input.Status
		changed = true
	}
	if input.RegistrationDeadline != nil && !sameDate(item.RegistrationDeadline, input.RegistrationDeadline) {
		item.RegistrationDeadline = input.RegistrationDeadline
		changed = true
	}
	if input.SubmissionDeadline != nil && !sameDate(item.SubmissionDeadline, input.SubmissionDeadline) {
		item.SubmissionDeadline = input.SubmissionDeadline
		changed = true
	}
	if input.OfficialURL != "" && item.OfficialURL != input.OfficialURL {
		item.OfficialURL = input.OfficialURL
		changed = true
	}
	if input.SourceURL != "" && item.SourceURL != input.SourceURL {
		item.SourceURL = input.SourceURL
		changed = true
	}
	if input.Confidence != nil && (item.Confidence == nil || *item.Confidence != *input.Confidence) {
		item.Confidence = input.Confidence
		changed = true
	}
	item.LastSeenAt = s.now()
	if !changed {
		if err := s.repo.TouchLastSeen(ctx, item.ID, item.LastSeenAt); err != nil {
			return UpsertResult{}, err
		}
		return UpsertResult{Action: "skipped", CompetitionID: item.ID}, nil
	}
	item.UpdatedAt = s.now()
	if err := s.repo.Update(ctx, item); err != nil {
		return UpsertResult{}, err
	}
	return UpsertResult{Action: "updated", CompetitionID: item.ID, SummaryChanged: true}, nil
}

func (s *Service) Upsert(ctx context.Context, input domain.Input) (string, error) {
	result, err := s.UpsertWithResult(ctx, input)
	return result.Action, err
}

func normalizeType(value domain.Type) domain.Type {
	switch value {
	case domain.TypeHackathon, domain.TypeAIChallenge, domain.TypeDeveloperContest, domain.TypeInnovation, domain.TypeOther:
		return value
	default:
		return domain.TypeOther
	}
}
func normalizeStatus(value domain.Status) domain.Status {
	switch value {
	case domain.StatusAnnounced, domain.StatusRegistrationOpen, domain.StatusSubmissionOpen, domain.StatusFinished, domain.StatusUnknown:
		return value
	default:
		return domain.StatusUnknown
	}
}
func pointer(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
func sameDate(a, b *time.Time) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return a.Equal(*b)
}
func newID() string {
	buffer := make([]byte, 16)
	if _, err := rand.Read(buffer); err != nil {
		return time.Now().UTC().Format("20060102T150405.000000000Z07:00")
	}
	return hex.EncodeToString(buffer)
}

func uniqueSorted(items []domain.Competition, get func(domain.Competition) string) []string {
	seen := map[string]bool{}
	values := make([]string, 0)
	for _, item := range items {
		value := strings.TrimSpace(get(item))
		if value != "" && !seen[value] {
			seen[value] = true
			values = append(values, value)
		}
	}
	sort.Strings(values)
	return values
}
