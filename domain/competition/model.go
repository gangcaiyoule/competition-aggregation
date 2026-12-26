package competition

import (
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode"
)

type Status string

const (
	StatusAnnounced        Status = "announced"
	StatusRegistrationOpen Status = "registration_open"
	StatusSubmissionOpen   Status = "submission_open"
	StatusFinished         Status = "finished"
	StatusUnknown          Status = "unknown"
)

type Type string

const (
	TypeHackathon        Type = "hackathon"
	TypeAIChallenge      Type = "ai_challenge"
	TypeDeveloperContest Type = "developer_contest"
	TypeInnovation       Type = "innovation_competition"
	TypeOther            Type = "other"
)

type Competition struct {
	ID                   string
	Title                string
	NormalizedTitle      string
	Organizer            string
	Company              string
	Summary              string
	SummaryShort         string
	CompetitionType      Type
	Status               Status
	RegistrationDeadline *time.Time
	SubmissionDeadline   *time.Time
	OfficialURL          string
	SourceURL            string
	Confidence           *float64
	FirstSeenAt          time.Time
	LastSeenAt           time.Time
	CreatedAt            time.Time
	UpdatedAt            time.Time
}
type Input struct {
	Title                string
	Organizer            string
	Company              string
	Summary              string
	CompetitionType      Type
	Status               Status
	RegistrationDeadline *time.Time
	SubmissionDeadline   *time.Time
	OfficialURL          string
	SourceURL            string
	Confidence           *float64
}
type MatchKey struct {
	NormalizedTitle      string
	Company              string
	Organizer            string
	RegistrationDeadline *time.Time
	SubmissionDeadline   *time.Time
}
type ListFilter struct {
	Keyword                  string
	Company                  string
	Organizer                string
	CompetitionType          string
	Status                   string
	RegistrationDeadlineFrom string
	RegistrationDeadlineTo   string
	Sort                     string
	Page                     int
	PageSize                 int
}

var whitespace = regexp.MustCompile(`\s+`)

func NormalizeTitle(value string) string {
	value = strings.TrimSpace(value)
	value = strings.ReplaceAll(value, "报名入口", "")
	value = strings.ReplaceAll(value, "官方通知", "")
	value = strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) || unicode.IsPunct(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, value)
	return whitespace.ReplaceAllString(value, "")
}
func NormalizeURL(value string) string {
	value = strings.TrimSpace(value)
	parsed, err := url.Parse(value)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		return strings.TrimRight(value, "/")
	}
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	query := parsed.Query()
	for key := range query {
		if strings.HasPrefix(strings.ToLower(key), "utm_") || key == "from" || key == "share" || key == "source" {
			query.Del(key)
		}
	}
	parsed.RawQuery = query.Encode()
	parsed.Fragment = ""
	return strings.TrimRight(parsed.String(), "/")
}
func (c Input) MatchKey() MatchKey {
	return MatchKey{NormalizedTitle: NormalizeTitle(c.Title), Company: c.Company, Organizer: c.Organizer, RegistrationDeadline: c.RegistrationDeadline, SubmissionDeadline: c.SubmissionDeadline}
}
func (c Input) Valid() bool {
	return strings.TrimSpace(c.Title) != "" && c.CompetitionType != "" && c.Status != ""
}
func ParseDate(value string) (*time.Time, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil {
		return nil, err
	}
	return &parsed, nil
}
