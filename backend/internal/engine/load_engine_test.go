package engine

import "testing"

func TestPercentileReturnsExpectedNearestRankValue(t *testing.T) {
	values := []int64{10, 20, 30, 40, 50}
	tests := []struct {
		name string
		p    int
		want int64
	}{
		{name: "median", p: 50, want: 30},
		{name: "p90", p: 90, want: 50},
		{name: "p95", p: 95, want: 50},
		{name: "p99", p: 99, want: 50},
		{name: "p100 clamps to last value", p: 100, want: 50},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := percentile(values, tt.p); got != tt.want {
				t.Fatalf("percentile(%v, %d) = %d, want %d", values, tt.p, got, tt.want)
			}
		})
	}
}

func TestPercentileReturnsZeroForEmptyValues(t *testing.T) {
	if got := percentile(nil, 90); got != 0 {
		t.Fatalf("percentile(nil, 90) = %d, want 0", got)
	}
}
