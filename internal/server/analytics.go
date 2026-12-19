package server

import (
	"log"
	"sync"
	"time"

	"github.com/Hopetree/izone/internal/store"
)

const (
	analyticsBufferSize  = 8192
	analyticsBatchSize   = 128
	analyticsFlushPeriod = 500 * time.Millisecond
)

// analyticsRecorder decouples request handling from SQLite analytics writes.
// Events are queued in memory and flushed in aggregated transactions by a
// single background worker, so page views never add multiple DB writes to the
// user-facing request path.
type analyticsRecorder struct {
	store  *store.Store
	ch     chan store.AnalyticsEvent
	done   chan struct{}
	mu     sync.RWMutex
	closed bool
}

func newAnalyticsRecorder(st *store.Store) *analyticsRecorder {
	a := &analyticsRecorder{
		store: st,
		ch:    make(chan store.AnalyticsEvent, analyticsBufferSize),
		done:  make(chan struct{}),
	}
	go a.run()
	return a
}

func (a *analyticsRecorder) Record(ev store.AnalyticsEvent) bool {
	a.mu.RLock()
	if a.closed {
		a.mu.RUnlock()
		return false
	}
	select {
	case a.ch <- ev:
		a.mu.RUnlock()
		return true
	default:
		a.mu.RUnlock()
	}
	// Extremely rare: queue is full. Preserve accuracy by writing this event
	// directly instead of dropping it; normal traffic never takes this path.
	if err := a.store.RecordAnalyticsBatch([]store.AnalyticsEvent{ev}); err != nil {
		log.Printf("analytics direct write failed: %v", err)
		return false
	}
	return true
}

func (a *analyticsRecorder) run() {
	defer close(a.done)
	ticker := time.NewTicker(analyticsFlushPeriod)
	defer ticker.Stop()
	batch := make([]store.AnalyticsEvent, 0, analyticsBatchSize)
	flush := func() bool {
		if len(batch) == 0 {
			return true
		}
		if err := a.store.RecordAnalyticsBatch(batch); err != nil {
			log.Printf("analytics batch write failed (%d events): %v", len(batch), err)
			return false
		}
		batch = batch[:0]
		return true
	}
	for {
		select {
		case ev, ok := <-a.ch:
			if !ok {
				// Graceful shutdown: drain and retry a few times so the final
				// queued events are not lost if SQLite is momentarily busy.
				for attempt := 0; len(batch) > 0 && attempt < 3; attempt++ {
					if err := a.store.RecordAnalyticsBatch(batch); err == nil {
						batch = batch[:0]
						break
					} else {
						log.Printf("analytics final flush failed (%d events, attempt %d): %v", len(batch), attempt+1, err)
					}
					time.Sleep(100 * time.Millisecond)
				}
				return
			}
			batch = append(batch, ev)
			if len(batch) >= analyticsBatchSize {
				flush()
			}
		case <-ticker.C:
			flush()
		}
	}
}

func (a *analyticsRecorder) Close() {
	a.mu.Lock()
	if a.closed {
		a.mu.Unlock()
		return
	}
	a.closed = true
	close(a.ch)
	a.mu.Unlock()
	<-a.done
}
