package sprig

import "testing"

func TestDurationRoundExactUnitBoundaries(t *testing.T) {
	for _, tt := range []struct{ input, want string }{
		{"1s", "1s"},
		{"1m", "1m"},
		{"1h", "1h"},
		{"24h", "1d"},
		{"720h", "1mo"},
		{"8760h", "1y"},
		{"999ms", "0s"},
		{"59s", "59s"},
	} {
		if got := durationRound(tt.input); got != tt.want {
			t.Errorf("durationRound(%q) = %q, want %q", tt.input, got, tt.want)
		}
	}
}
