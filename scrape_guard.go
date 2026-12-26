// Copyright 2026 The Prometheus Authors
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
// http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package main

import (
	"log/slog"
	"net/http"
	"sync"
)

// scrapeGuard tracks which targets currently have a scrape in flight so that a
// second scrape of the same target can be rejected instead of piling more
// queries onto a database that is already slow.
type scrapeGuard struct {
	mu       sync.Mutex
	inFlight map[string]struct{}
}

func newScrapeGuard() *scrapeGuard {
	return &scrapeGuard{inFlight: map[string]struct{}{}}
}

// acquire marks key as in flight. It returns false if a scrape for key is
// already running.
func (g *scrapeGuard) acquire(key string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if _, busy := g.inFlight[key]; busy {
		return false
	}
	g.inFlight[key] = struct{}{}
	return true
}

func (g *scrapeGuard) release(key string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.inFlight, key)
}

// wrap returns a handler that answers 503 with a Retry-After header when a
// scrape for the same target is already in flight. A nil guard disables the
// check and returns next unchanged.
func (g *scrapeGuard) wrap(next http.HandlerFunc, logger *slog.Logger) http.HandlerFunc {
	if g == nil {
		return next
	}
	return func(w http.ResponseWriter, r *http.Request) {
		key := r.URL.Query().Get("target")
		if !g.acquire(key) {
			logger.Warn("Rejecting scrape because a previous scrape of the same target is still running", "target", key)
			w.Header().Set("Retry-After", "1")
			http.Error(w, "A scrape of this target is already in progress", http.StatusServiceUnavailable)
			return
		}
		defer g.release(key)
		next(w, r)
	}
}
