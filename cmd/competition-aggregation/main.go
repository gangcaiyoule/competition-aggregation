package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"competition-aggregation/api/handler"
	"competition-aggregation/api/router"
	competitionapp "competition-aggregation/application/competition"
	researchapp "competition-aggregation/application/research"
	"competition-aggregation/config"
	"competition-aggregation/infra/agent"
	"competition-aggregation/infra/migration"
	"competition-aggregation/infra/orm"
	"competition-aggregation/infra/repository"
	"competition-aggregation/internal/worker"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	pool, err := orm.NewPostgres(ctx, cfg.Postgres.URL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := migration.Run(ctx, pool); err != nil {
		log.Fatal(err)
	}

	competitionRepo := repository.NewCompetitionRepository(pool)
	competitionService := competitionapp.NewService(competitionRepo)
	researchRepo := repository.NewResearchRepository(pool)
	researchRunner := agent.NewClaudeAgentRunner(cfg.Research.AgentScript, cfg.Research.BaseURL, cfg.Research.APIKey, cfg.Research.Model, cfg.Research.MaxTurns)
	summaryService := competitionapp.NewSummaryService(competitionRepo, researchRunner)
	researchService := researchapp.NewService(researchRepo, competitionService, researchRunner, summaryService, time.Duration(cfg.Research.TimeoutSeconds)*time.Second)
	researchWorker := worker.NewDailyResearch(researchService)

	server := &http.Server{Addr: cfg.HTTP.Addr, Handler: router.Register(router.Dependencies{Competition: handler.NewCompetitionHandler(competitionService, summaryService), Research: handler.NewResearchHandler(researchService, researchWorker), InternalToken: cfg.Internal.Token}), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		log.Printf("http server listening on %s", cfg.HTTP.Addr)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("http server stopped: %v", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}
