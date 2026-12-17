// Copyright The Prometheus Authors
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

package collector

import "github.com/prometheus/client_golang/prometheus"

// Manages histogram buckets and their values for Prometheus metrics,
// handling upper bounds, cumulative calculations, and artificial sum estimation.
type HistogramBuckets struct {
	upperBounds      []float64
	buckets          map[float64]uint64
	excludeLastBound bool
}

// Initializes and returns a map for storing bucket values keyed by their upper bounds.
func createBuckets(upperBounds []float64) map[float64]uint64 {
	return make(map[float64]uint64, len(upperBounds))
}

// Creates and returns a new HistogramBuckets instance with the specified upper bounds.
func NewHistogramBuckets(upperBounds []float64) *HistogramBuckets {
	return &HistogramBuckets{
		upperBounds,
		createBuckets(upperBounds),
		true,
	}
}

// Configures the histogram buckets to keep the last upper bound rather than excluding it.
func (hb *HistogramBuckets) KeepLastBound() *HistogramBuckets {
	hb.excludeLastBound = false
	return hb
}

// Sets the observation count value for a given bucket upper bound.
func (hb *HistogramBuckets) Set(bucket float64, value uint64) {
	hb.buckets[bucket] = value
}

// Returns the highest upper bound defined in the histogram buckets.
func (hb *HistogramBuckets) lastUpperBound() float64 {
	return hb.upperBounds[len(hb.upperBounds)-1]
}

// Calculates an estimated total sum of observations based on bucket bounds and counts.
//
// Because we only have bucket upper bounds and the count of samples in each bucket -meaning
// we do not have the exact individual value of every separate sample- we must artificially
// generate this total sum. We achieve this by assuming that every sample within a bucket
// has a value equal to the midpoint (average) of that bucket's lower and upper bounds,
// and multiplying that midpoint by the bucket's sample count.
func (hb *HistogramBuckets) artificialSum() float64 {
	lastUpperBound := hb.lastUpperBound()
	var prev, sum float64 = 0, 0
	for _, bound := range hb.upperBounds {
		var score float64
		if bound == lastUpperBound && hb.excludeLastBound {
			score = prev
		} else {
			score = (bound + prev) / 2.0
		}
		sum += score * float64(hb.buckets[bound])
		prev = bound
	}
	return sum
}

// Converts individual bucket counts into cumulative bucket counts.
//
// Prometheus histograms require cumulative counts (where each bucket contains the total
// count of observations less than or equal to its upper bound), so this method builds
// cumulative counts across all upper bounds.
func (hb *HistogramBuckets) makeCumulative() map[float64]uint64 {
	cumulative := createBuckets(hb.upperBounds)
	var sum uint64 = 0
	for _, bound := range hb.upperBounds {
		cumulative[bound] = sum + hb.buckets[bound]
		sum = cumulative[bound]
	}
	return cumulative
}

// Constructs and returns a Prometheus constant histogram metric from the accumulated bucket data.
func (hb *HistogramBuckets) Metric(desc *prometheus.Desc, labelValues ...string) prometheus.Metric {
	lastUpperBound := hb.lastUpperBound()
	sum := hb.artificialSum()
	cumulative := hb.makeCumulative()
	count := cumulative[lastUpperBound]
	if hb.excludeLastBound {
		delete(cumulative, lastUpperBound)
	}
	return prometheus.MustNewConstHistogram(desc, count, sum, cumulative, labelValues...)
}
