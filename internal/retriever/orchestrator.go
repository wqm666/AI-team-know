package retriever

import (
	"context"
	"sync"
	"time"

	"github.com/wqm666/AI-team-know/internal/logger"
	"github.com/wqm666/AI-team-know/internal/model"
)

type Orchestrator struct {
	retrievers []Retriever
	merger     ResultMerger
	timeout    time.Duration
}

func NewOrchestrator(retrievers []Retriever, merger ResultMerger) *Orchestrator {
	return &Orchestrator{
		retrievers: retrievers,
		merger:     merger,
		timeout:    30 * time.Second,
	}
}

func (o *Orchestrator) Search(query model.SearchQuery) (*model.SearchResult, error) {
	var (
		allHits  []model.SearchHit
		warnings []string
		mu       sync.Mutex
		wg       sync.WaitGroup
	)

	ctx, cancel := context.WithTimeout(context.Background(), o.timeout)
	defer cancel()

	for _, r := range o.retrievers {
		if !r.CanHandle(query) {
			continue
		}
		wg.Add(1)
		go func(ret Retriever) {
			defer wg.Done()

			done := make(chan struct{})
			var hits []model.SearchHit
			var err error

			go func() {
				hits, err = ret.Search(query)
				close(done)
			}()

			select {
			case <-done:
				if err != nil {
					logger.Warn("orchestrator", "retriever error", "retriever", ret.Name(), "err", err)
					mu.Lock()
					warnings = append(warnings, ret.Name()+": "+err.Error())
					mu.Unlock()
					return
				}
				mu.Lock()
				allHits = append(allHits, hits...)
				mu.Unlock()
			case <-ctx.Done():
				logger.Warn("orchestrator", "retriever timed out", "retriever", ret.Name(), "timeout", o.timeout)
				mu.Lock()
				warnings = append(warnings, ret.Name()+": timeout")
				mu.Unlock()
			}
		}(r)
	}
	wg.Wait()

	if len(warnings) > 0 {
		logger.Warn("orchestrator", "search completed with warnings", "query", query.Text, "warnings", len(warnings))
	}

	merged := o.merger.Merge(allHits, query)
	return &model.SearchResult{Items: merged}, nil
}
