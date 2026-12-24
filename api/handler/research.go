package handler

import (
	"errors"
	"net/http"
	"strings"

	"competition-aggregation/api/internal/httputil"
	model "competition-aggregation/api/model/research"
	researchapp "competition-aggregation/application/research"
	domain "competition-aggregation/domain/research"
	"competition-aggregation/types/errno"
)

type ResearchHandler struct {
	service *researchapp.Service
	starter ResearchStarter
}
type ResearchStarter interface{ Start(runID string) }

func NewResearchHandler(service *researchapp.Service, starter ResearchStarter) *ResearchHandler {
	return &ResearchHandler{service: service, starter: starter}
}

func (h *ResearchHandler) Latest(w http.ResponseWriter, r *http.Request) {
	run, err := h.service.Latest(r.Context())
	if err != nil {
		writeResearchError(w, err)
		return
	}
	httputil.JSON(w, 200, toRun(run))
}
func (h *ResearchHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/research-runs/")
	run, err := h.service.Get(r.Context(), id)
	if err != nil {
		writeResearchError(w, err)
		return
	}
	httputil.JSON(w, 200, toRun(run))
}
func (h *ResearchHandler) StartDaily(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httputil.Error(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
		return
	}
	retry := r.URL.Query().Get("retry_failed") == "true"
	result, err := h.service.StartDaily(r.Context(), retry)
	if err != nil {
		if errors.Is(err, errno.ErrResearchRunConflict) {
			httputil.Error(w, 409, "conflict", err.Error(), nil)
			return
		}
		writeResearchError(w, err)
		return
	}
	if result.ShouldStart {
		h.starter.Start(result.Run.ID)
		httputil.JSON(w, 202, model.StartResponse{RunID: result.Run.ID, Status: "accepted"})
		return
	}
	httputil.JSON(w, 200, model.StartResponse{RunID: result.Run.ID, Status: "already_exists"})
}
func toRun(run domain.Run) model.Run {
	return model.Run{ID: run.ID, RunDate: run.RunDate, RunType: run.RunType, Status: string(run.Status), StartedAt: run.StartedAt, FinishedAt: run.FinishedAt, RawResultCount: run.RawResultCount, CreatedCount: run.CreatedCount, UpdatedCount: run.UpdatedCount, SkippedCount: run.SkippedCount, ErrorMessage: run.ErrorMessage}
}
func writeResearchError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errno.ErrResearchRunNotFound):
		httputil.Error(w, 404, "not_found", err.Error(), nil)
	case errors.Is(err, errno.ErrResearchRunConflict):
		httputil.Error(w, 409, "conflict", err.Error(), nil)
	default:
		httputil.Error(w, 500, "internal_error", err.Error(), nil)
	}
}
