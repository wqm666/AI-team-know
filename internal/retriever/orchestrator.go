package retriever

import (
	"context"
	"sync"
	"time"

	"github.com/team/team-know/internal/logger"
	"github.com/team/team-know/internal/model"
)

const defaultRetrieverTimeout = 30 * time.Second

type Orchestrator struct {
	retrievers []Retriever
	merger     ResultMerger
	timeout    time.Duration
}

func NewOrchestrator(retrievers []Retriever, merger ResultMerger) *Orchestrator {
	return &Orchestrator{
		retrievers: retrievers,
		merger:     merger,
		timeout:    defaultRetrieverTimeout,
	}
}

func (o *Orchestrator) Search(ctx context.Context, query model.SearchQuery) (*model.SearchResult, error) {
	var (
		allHits  []model.SearchHit
		warnings []string
		mu       sync.Mutex
		wg       sync.WaitGroup
	)

	ctx, cancel := context.WithTimeout(ctx, o.timeout)
	defer cancel()

	for _, r := range o.retrievers {
		if !r.CanHandle(query) {
			continue
		}
		wg.Add(1)
		go func(ret Retriever) {
			defer wg.Done()

			type result struct {
				hits []model.SearchHit
				err  error
			}
			ch := make(chan result, 1)

			go func() {
				hits, err := ret.Search(query)
				ch <- result{hits, err}
			}()

			select {
			case res := <-ch:
				if res.err != nil {
					logger.Warn("orchestrator", "retriever error", "retriever", ret.Name(), "err", res.err)
					mu.Lock()
					warnings = append(warnings, ret.Name()+": "+res.err.Error())
					mu.Unlock()
					return
				}
				mu.Lock()
				allHits = append(allHits, res.hits...)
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
