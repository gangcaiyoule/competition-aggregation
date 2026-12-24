package research

import "time"

type Run struct {
	ID             string     `json:"id"`
	RunDate        time.Time  `json:"run_date"`
	RunType        string     `json:"run_type"`
	Status         string     `json:"status"`
	StartedAt      *time.Time `json:"started_at"`
	FinishedAt     *time.Time `json:"finished_at"`
	RawResultCount int        `json:"raw_result_count"`
	CreatedCount   int        `json:"created_count"`
	UpdatedCount   int        `json:"updated_count"`
	SkippedCount   int        `json:"skipped_count"`
	ErrorMessage   *string    `json:"error_message"`
}

type StartResponse struct {
	RunID  string `json:"run_id"`
	Status string `json:"status"`
}
