package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"competition-aggregation/api/internal/httputil"
	model "competition-aggregation/api/model/competition"
	competitionapp "competition-aggregation/application/competition"
	domain "competition-aggregation/domain/competition"
	"competition-aggregation/types/errno"
)

type CompetitionHandler struct {
	service   *competitionapp.Service
	summaries *competitionapp.SummaryService
}

func NewCompetitionHandler(service *competitionapp.Service, summaries *competitionapp.SummaryService) *CompetitionHandler {
	return &CompetitionHandler{service: service, summaries: summaries}
}

func (h *CompetitionHandler) Home(w http.ResponseWriter, r *http.Request) {
	clone := r.Clone(r.Context())
	query := clone.URL.Query()
	if query.Get("sort") == "" {
		query.Set("sort", "last_seen_desc")
	}
	query.Set("page", "1")
	query.Set("page_size", "6")
	clone.URL.RawQuery = query.Encode()
	h.List(w, clone)
}

func (h *CompetitionHandler) List(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	page, err := parsePositive(query.Get("page"), 1)
	if err != nil {
		httputil.Error(w, 400, "invalid_parameter", "page must be a positive integer", nil)
		return
	}
	pageSize, err := parsePositive(query.Get("page_size"), 20)
	if err != nil || pageSize > 100 {
		httputil.Error(w, 400, "invalid_parameter", "page_size must be between 1 and 100", nil)
		return
	}
	result, err := h.service.List(r.Context(), domain.ListFilter{Keyword: query.Get("keyword"), Company: query.Get("company"), Organizer: query.Get("organizer"), CompetitionType: query.Get("competition_type"), Status: query.Get("status"), RegistrationDeadlineFrom: query.Get("registration_deadline_from"), RegistrationDeadlineTo: query.Get("registration_deadline_to"), Sort: query.Get("sort"), Page: page, PageSize: pageSize})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	response := model.ListResponse{}
	response.Items = make([]model.Item, 0, len(result.Items))
	response.Pagination.Page = result.Page
	response.Pagination.PageSize = result.PageSize
	response.Pagination.Total = result.Total
	response.Pagination.TotalPages = result.TotalPages
	for _, item := range result.Items {
		response.Items = append(response.Items, toItem(item))
	}
	httputil.JSON(w, http.StatusOK, response)
}

func (h *CompetitionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/competitions/")
	item, err := h.service.Get(r.Context(), id)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httputil.JSON(w, 200, toItem(item))
}
func (h *CompetitionHandler) Filters(w http.ResponseWriter, r *http.Request) {
	filters, err := h.service.Filters(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httputil.JSON(w, 200, filters)
}

func (h *CompetitionHandler) RefreshSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.Error(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
		return
	}
	id := strings.TrimPrefix(r.URL.Path, "/internal/competitions/")
	id = strings.TrimSuffix(id, "/summary")
	if h.summaries == nil {
		httputil.Error(w, http.StatusServiceUnavailable, "service_unavailable", "summary service is not configured", nil)
		return
	}
	go func() { _ = h.summaries.GenerateByID(context.Background(), id) }()
	httputil.JSON(w, http.StatusAccepted, map[string]string{"status": "accepted", "competition_id": id})
}

func parsePositive(value string, fallback int) (int, error) {
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed <= 0 {
		return 0, err
	}
	return parsed, nil
}
func toItem(item domain.Competition) model.Item {
	return model.Item{ID: item.ID, Title: item.Title, Organizer: item.Organizer, Company: item.Company, Summary: item.Summary, SummaryShort: item.SummaryShort, CompetitionType: string(item.CompetitionType), Status: string(item.Status), RegistrationDeadline: item.RegistrationDeadline, SubmissionDeadline: item.SubmissionDeadline, OfficialURL: item.OfficialURL, SourceURL: item.SourceURL, Confidence: item.Confidence, FirstSeenAt: item.FirstSeenAt, LastSeenAt: item.LastSeenAt, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt}
}
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errno.ErrCompetitionNotFound), errors.Is(err, errno.ErrResearchRunNotFound):
		httputil.Error(w, 404, "not_found", err.Error(), nil)
	case errors.Is(err, errno.ErrInvalidParameter):
		httputil.Error(w, 400, "invalid_parameter", err.Error(), nil)
	default:
		httputil.Error(w, 500, "internal_error", err.Error(), nil)
	}
}
