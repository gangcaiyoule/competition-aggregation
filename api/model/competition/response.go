package competition

import "time"

type Item struct {
	ID                   string     `json:"id"`
	Title                string     `json:"title"`
	Organizer            string     `json:"organizer,omitempty"`
	Company              string     `json:"company,omitempty"`
	Summary              string     `json:"summary"`
	SummaryShort         string     `json:"summary_short,omitempty"`
	CompetitionType      string     `json:"competition_type"`
	Status               string     `json:"status"`
	RegistrationDeadline *time.Time `json:"registration_deadline"`
	SubmissionDeadline   *time.Time `json:"submission_deadline"`
	OfficialURL          string     `json:"official_url,omitempty"`
	SourceURL            string     `json:"source_url,omitempty"`
	Confidence           *float64   `json:"confidence"`
	FirstSeenAt          time.Time  `json:"first_seen_at"`
	LastSeenAt           time.Time  `json:"last_seen_at"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
}

type ListResponse struct {
	Items      []Item `json:"items"`
	Pagination struct {
		Page       int   `json:"page"`
		PageSize   int   `json:"page_size"`
		Total      int64 `json:"total"`
		TotalPages int   `json:"total_pages"`
	} `json:"pagination"`
}
