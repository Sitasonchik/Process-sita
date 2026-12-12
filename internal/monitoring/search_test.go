package monitoring

import "testing"

func TestSearchProcess(t *testing.T) {
	stats := ProcStatistic{prcses: []ProcessInfo{{Name: "Firefox"}, {Name: "terminal"}, {Name: "firefox-helper"}}}
	for _, tc := range []struct {
		query string
		want  int
	}{{"FIRE", 2}, {"terminal", 1}, {"missing", 0}, {"", 3}} {
		result := stats.SearchProcess(tc.query)
		if got := len(result.Processes()); got != tc.want {
			t.Errorf("search %q: got %d processes, want %d", tc.query, got, tc.want)
		}
	}
}
