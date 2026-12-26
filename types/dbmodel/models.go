package dbmodel

import "time"

type Competition struct {
	ID                   string
	Title                string
	NormalizedTitle      string
	Organizer            *string
	Company              *string
	Summary              string
	SummaryShort         string
	CompetitionType      string
	Status               string
	RegistrationDeadline *time.Time
	SubmissionDeadline   *time.Time
	OfficialURL          *string
	SourceURL            *string
	Confidence           *float64
	FirstSeenAt          time.Time
	LastSeenAt           time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
type CompetitionChange struct {
	ID            string
	CompetitionID string
	FieldName     string
	OldValue      *string
	NewValue      *string
	DetectedAt    time.Time
}
type ResearchRun struct {
	ID             string
	RunDate        time.Time
	RunType        string
	Status         string
	StartedAt      *time.Time
	FinishedAt     *time.Time
	RawResultCount int
	CreatedCount   int
	UpdatedCount   int
	SkippedCount   int
	ErrorMessage   *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}
