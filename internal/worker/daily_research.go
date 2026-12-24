package worker

import (
	"context"
	"sync"

	researchapp "competition-aggregation/application/research"
)

type DailyResearch struct {
	service *researchapp.Service
	active  sync.Map
}

func NewDailyResearch(service *researchapp.Service) *DailyResearch {
	return &DailyResearch{service: service}
}

func (w *DailyResearch) Start(runID string) {
	if _, loaded := w.active.LoadOrStore(runID, struct{}{}); loaded {
		return
	}
	go func() {
		defer w.active.Delete(runID)
		w.service.Execute(context.Background(), runID)
	}()
}
