package main

import "testing"

func TestParseRateBP(t *testing.T) {
	for in, want := range map[string]int{"2.65": 265, "0": 0, "4": 400, "3.005": 301} {
		got, err := parseRateBP(in)
		if err != nil || got != want {
			t.Errorf("%q: got %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "abc", "-1", "51"} {
		if _, err := parseRateBP(in); err == nil {
			t.Errorf("%q devia falhar", in)
		}
	}
}
