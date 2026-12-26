package router

import (
	"net/http"

	"competition-aggregation/api/handler"
	"competition-aggregation/api/internal/middleware"
)

type Dependencies struct {
	Competition   *handler.CompetitionHandler
	Research      *handler.ResearchHandler
	InternalToken string
}

func Register(deps Dependencies) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handler.Health)
	mux.HandleFunc("GET /api/competitions/filters", deps.Competition.Filters)
	mux.HandleFunc("GET /api/competitions/home", deps.Competition.Home)
	mux.HandleFunc("GET /api/competitions", deps.Competition.List)
	mux.HandleFunc("GET /api/competitions/{id}", deps.Competition.Get)
	mux.HandleFunc("GET /api/research-runs/latest", deps.Research.Latest)
	mux.HandleFunc("GET /api/research-runs/{run_id}", deps.Research.Get)
	internal := http.HandlerFunc(deps.Research.StartDaily)
	mux.Handle("/internal/research/daily", middleware.InternalToken(deps.InternalToken)(internal))
	summary := http.HandlerFunc(deps.Competition.RefreshSummary)
	mux.Handle("/internal/competitions/{id}/summary", middleware.InternalToken(deps.InternalToken)(summary))
	return middleware.Logging(mux)
}
