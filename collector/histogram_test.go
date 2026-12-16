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

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	dto "github.com/prometheus/client_model/go"
)

func TestHistogramNewBuckets(t *testing.T) {
	bounds := []float64{10, 50, 100}
	hb := NewHistogramBuckets(bounds)
	if hb == nil {
		t.Fatal("expected non-nil HistogramBuckets")
	}
	if !hb.excludeLastBound {
		t.Error("expected excludeLastBound to be true by default")
	}
	if len(hb.upperBounds) != 3 || hb.upperBounds[0] != 10 || hb.upperBounds[1] != 50 || hb.upperBounds[2] != 100 {
		t.Errorf("unexpected upperBounds: %v", hb.upperBounds)
	}
	if hb.buckets == nil {
		t.Error("expected buckets map to be initialized")
	}
}

func TestHistogramKeepLastBound(t *testing.T) {
	bounds := []float64{10, 50}
	hb := NewHistogramBuckets(bounds)
	if !hb.excludeLastBound {
		t.Error("expected excludeLastBound to be true initially")
	}
	hb.KeepLastBound()
	if hb.excludeLastBound {
		t.Error("expected excludeLastBound to be false after KeepLastBound()")
	}
}

func TestHistogramSetAndLastUpperBound(t *testing.T) {
	bounds := []float64{10, 50, 100}
	hb := NewHistogramBuckets(bounds)
	hb.Set(10, 5)
	hb.Set(50, 15)
	hb.Set(100, 20)

	if got := hb.buckets[10]; got != 5 {
		t.Errorf("bucket 10: got %d, want 5", got)
	}
	if got := hb.buckets[50]; got != 15 {
		t.Errorf("bucket 50: got %d, want 15", got)
	}
	if got := hb.buckets[100]; got != 20 {
		t.Errorf("bucket 100: got %d, want 20", got)
	}

	if got := hb.lastUpperBound(); got != 100 {
		t.Errorf("lastUpperBound: got %f, want 100", got)
	}
}

func TestHistogramArtificialSum(t *testing.T) {
	bounds := []float64{10, 50, 100}

	hbTrue := NewHistogramBuckets(bounds)
	hbTrue.Set(10, 2)
	hbTrue.Set(50, 3)
	hbTrue.Set(100, 5)

	if got := hbTrue.artificialSum(); got != 350 {
		t.Errorf("artificialSum (excludeLastBound=true): got %f, want 350", got)
	}

	hbFalse := NewHistogramBuckets(bounds).KeepLastBound()
	hbFalse.Set(10, 2)
	hbFalse.Set(50, 3)
	hbFalse.Set(100, 5)

	if got := hbFalse.artificialSum(); got != 475 {
		t.Errorf("artificialSum (excludeLastBound=false): got %f, want 475", got)
	}
}

func TestHistogramMakeCumulative(t *testing.T) {
	bounds := []float64{10, 50, 100}
	hb := NewHistogramBuckets(bounds)
	hb.Set(10, 2)
	hb.Set(50, 3)
	hb.Set(100, 5)

	cumulative := hb.makeCumulative()
	if got := cumulative[10]; got != 2 {
		t.Errorf("cumulative[10]: got %d, want 2", got)
	}
	if got := cumulative[50]; got != 5 {
		t.Errorf("cumulative[50]: got %d, want 5", got)
	}
	if got := cumulative[100]; got != 10 {
		t.Errorf("cumulative[100]: got %d, want 10", got)
	}
}

func TestHistogramMetric(t *testing.T) {
	bounds := []float64{10, 50, 100}
	hb := NewHistogramBuckets(bounds)
	hb.Set(10, 2)
	hb.Set(50, 3)
	hb.Set(100, 5)

	desc := prometheus.NewDesc("test_histogram_seconds", "Test histogram description", nil, nil)
	metric := hb.Metric(desc)

	pb := &dto.Metric{}
	metric.Write(pb)

	if pb.Histogram == nil {
		t.Fatal("expected histogram metric DTO")
	}
	if got := pb.Histogram.GetSampleCount(); got != 10 {
		t.Errorf("sample count: got %d, want 10", got)
	}
	if got := pb.Histogram.GetSampleSum(); got != 350 {
		t.Errorf("sample sum: got %f, want 350", got)
	}

	buckets := pb.Histogram.GetBucket()
	expectedBucketsExclude := []struct {
		upperBound      float64
		cumulativeCount uint64
	}{
		{10, 2},
		{50, 5},
	}

	if len(buckets) != len(expectedBucketsExclude) {
		Fatalf := t.Fatalf
		Fatalf("expected %d buckets, got %d", len(expectedBucketsExclude), len(buckets))
	}

	for i, b := range buckets {
		want := expectedBucketsExclude[i]
		if b.GetUpperBound() != want.upperBound {
			t.Errorf("bucket[%d] upper bound: got %f, want %f", i, b.GetUpperBound(), want.upperBound)
		}
		if b.GetCumulativeCount() != want.cumulativeCount {
			t.Errorf("bucket[%d] cumulative count: got %d, want %d", i, b.GetCumulativeCount(), want.cumulativeCount)
		}
	}

	hb2 := NewHistogramBuckets(bounds).KeepLastBound()
	hb2.Set(10, 2)
	hb2.Set(50, 3)
	hb2.Set(100, 5)

	metric2 := hb2.Metric(desc)
	pb2 := &dto.Metric{}
	metric2.Write(pb2)

	if pb2.Histogram == nil {
		t.Fatal("expected histogram metric DTO for hb2")
	}

	buckets2 := pb2.Histogram.GetBucket()
	expectedBucketsInclude := []struct {
		upperBound      float64
		cumulativeCount uint64
	}{
		{10, 2},
		{50, 5},
		{100, 10},
	}

	if len(buckets2) != len(expectedBucketsInclude) {
		t.Fatalf("expected %d buckets, got %d", len(expectedBucketsInclude), len(buckets2))
	}

	for i, b := range buckets2 {
		want := expectedBucketsInclude[i]
		if b.GetUpperBound() != want.upperBound {
			t.Errorf("hb2 bucket[%d] upper bound: got %f, want %f", i, b.GetUpperBound(), want.upperBound)
		}
		if b.GetCumulativeCount() != want.cumulativeCount {
			t.Errorf("hb2 bucket[%d] cumulative count: got %d, want %d", i, b.GetCumulativeCount(), want.cumulativeCount)
		}
	}
}
