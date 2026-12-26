package research

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	competitionapp "competition-aggregation/application/competition"
	competitiondomain "competition-aggregation/domain/competition"
	domain "competition-aggregation/domain/research"
	"competition-aggregation/domain/research/repository"
	"competition-aggregation/infra/agent"
	"competition-aggregation/types/errno"
)

type Service struct {
	runs         repository.Repository
	competitions *competitionapp.Service
	runner       agent.Runner
	summaries    *competitionapp.SummaryService
	timeout      time.Duration
}

func NewService(runs repository.Repository, competitions *competitionapp.Service, runner agent.Runner, summaries *competitionapp.SummaryService, timeout time.Duration) *Service {
	return &Service{runs: runs, competitions: competitions, runner: runner, summaries: summaries, timeout: timeout}
}

type StartResult struct {
	Run           domain.Run
	ShouldStart   bool
	AlreadyExists bool
}

func (s *Service) StartDaily(ctx context.Context, retryFailed bool) (StartResult, error) {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	run, created, err := s.runs.GetOrCreate(ctx, today, "daily")
	if err != nil {
		return StartResult{}, err
	}
	if !created && run.Status == domain.StatusFailed {
		if !retryFailed {
			return StartResult{}, errno.ErrResearchRunConflict
		}
		if err := s.runs.ResetFailed(ctx, run.ID); err != nil {
			return StartResult{}, err
		}
		run.Status = domain.StatusPending
		return StartResult{Run: run, ShouldStart: true, AlreadyExists: true}, nil
	}
	shouldStart := created || run.Status == domain.StatusPending
	return StartResult{Run: run, ShouldStart: shouldStart, AlreadyExists: !created}, nil
}

func (s *Service) Get(ctx context.Context, id string) (domain.Run, error) {
	return s.runs.GetByID(ctx, id)
}
func (s *Service) Latest(ctx context.Context) (domain.Run, error) { return s.runs.GetLatest(ctx) }

func (s *Service) Execute(ctx context.Context, runID string) {
	if s.timeout <= 0 {
		s.timeout = 5 * time.Minute
	}
	runCtx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()
	claimed, err := s.runs.Claim(runCtx, runID)
	if err != nil || !claimed {
		return
	}

	raw, err := s.runner.Run(runCtx)
	if err != nil {
		message := err.Error()
		_ = s.runs.Complete(context.Background(), runID, domain.StatusFailed, domain.Stats{}, &message)
		return
	}
	if err := s.runs.SaveRawResult(runCtx, runID, raw); err != nil {
		message := err.Error()
		_ = s.runs.Complete(context.Background(), runID, domain.StatusFailed, domain.Stats{}, &message)
		return
	}
	inputs, err := parseResults(raw)
	if err != nil {
		message := err.Error()
		_ = s.runs.Complete(context.Background(), runID, domain.StatusFailed, domain.Stats{RawResultCount: len(inputs)}, &message)
		return
	}
	stats := domain.Stats{RawResultCount: len(inputs)}
	for _, input := range inputs {
		result, err := s.competitions.UpsertWithResult(runCtx, input)
		if err != nil {
			continue
		}
		if result.SummaryChanged && s.summaries != nil {
			competitionID := result.CompetitionID
			go func() { _ = s.summaries.GenerateByID(context.Background(), competitionID) }()
		}
		switch result.Action {
		case "created":
			stats.CreatedCount++
		case "updated":
			stats.UpdatedCount++
		case "skipped":
			stats.SkippedCount++
		}
	}
	status := domain.StatusSucceeded
	if stats.CreatedCount+stats.UpdatedCount+stats.SkippedCount < stats.RawResultCount {
		status = domain.StatusPartialSuccess
	}
	_ = s.runs.Complete(context.Background(), runID, status, stats, nil)
}

type agentCompetition struct {
	Title                string   `json:"title"`
	Organizer            string   `json:"organizer"`
	Company              string   `json:"company"`
	Summary              string   `json:"summary"`
	CompetitionType      string   `json:"competition_type"`
	Status               string   `json:"status"`
	RegistrationDeadline *string  `json:"registration_deadline"`
	SubmissionDeadline   *string  `json:"submission_deadline"`
	OfficialURL          string   `json:"official_url"`
	SourceURL            string   `json:"source_url"`
	Confidence           *float64 `json:"confidence"`
}

func parseResults(raw []byte) ([]competitiondomain.Input, error) {
	var items []agentCompetition
	if err := json.Unmarshal(raw, &items); err != nil {
		return nil, fmt.Errorf("parse agent result: %w", err)
	}
	result := make([]competitiondomain.Input, 0, len(items))
	for _, item := range items {
		registration, err := parseOptionalDate(item.RegistrationDeadline)
		if err != nil {
			continue
		}
		submission, err := parseOptionalDate(item.SubmissionDeadline)
		if err != nil {
			continue
		}
		result = append(result, competitiondomain.Input{
			Title: item.Title, Organizer: item.Organizer, Company: item.Company, Summary: item.Summary,
			CompetitionType: competitiondomain.Type(item.CompetitionType), Status: competitiondomain.Status(item.Status),
			RegistrationDeadline: registration, SubmissionDeadline: submission, OfficialURL: item.OfficialURL,
			SourceURL: item.SourceURL, Confidence: item.Confidence,
		})
	}
	return result, nil
}

func parseOptionalDate(value *string) (*time.Time, error) {
	if value == nil {
		return nil, nil
	}
	return competitiondomain.ParseDate(*value)
}
