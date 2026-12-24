package research

import "time"

type Status string

const (
	StatusPending        Status = "pending"
	StatusRunning        Status = "running"
	StatusSucceeded      Status = "succeeded"
	StatusPartialSuccess Status = "partial_success"
	StatusFailed         Status = "failed"
)

type Run struct {
	ID             string
	RunDate        time.Time
	RunType        string
	Status         Status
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

type Stats struct {
	RawResultCount int
	CreatedCount   int
	UpdatedCount   int
	SkippedCount   int
}
