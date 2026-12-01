package update

import "testing"

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		latest, current string
		want            bool
	}{
		{"0.12.0", "0.11.0", true},
		{"v0.11.1", "0.11.0", true},
		{"1.0.0", "0.99.9", true},
		{"0.10.0", "0.9.4", true},
		{"0.11.0", "0.11.0", false},
		{"0.11.0", "0.12.0", false},
		{"0.9.4", "0.10.0", false},
		{"0.12.0", "dev", false},
		{"", "0.11.0", false},
		{"0.12.0", "0.11.0-1", true},
	} {
		if got := Newer(c.latest, c.current); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
}
