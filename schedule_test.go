package main

import (
	"testing"
	"time"
)

func TestPhone(t *testing.T) {
	for _, n := range []string{"8 (999) 000-11-22", "+7 999 000 11 22", "9990001122", "79990001122"} {
		if got := normalizePhone(n); got != "+79990001122" {
			t.Errorf("%q normalized to %q", n, got)
		}
	}
	for _, n := range []string{"", "+7", "xx9990001122", "999 000 11 2", "+7000000000000"} {
		if got := normalizePhone(n); got != "" {
			t.Errorf("accepted %q", n)
		}
	}
}

func TestSchedule(t *testing.T) {
	monday := time.Date(2030, 1, 7, 0, 0, 0, 0, moscow)
	s := schedule{Capacity: 2, Hours: []workday{{1, 570, 690}, {7, 1380, 1440}}}
	if err := s.validate(); err != nil {
		t.Fatal(err)
	}
	for _, minutes := range []int{-60, 570, 630} {
		if !s.includes(monday.Add(time.Duration(minutes) * time.Minute).UTC()) {
			t.Errorf("missing %d", minutes)
		}
	}
	for _, minutes := range []int{0, 540, 600, 690, 2010} {
		if s.includes(monday.Add(time.Duration(minutes) * time.Minute)) {
			t.Errorf("allowed %d", minutes)
		}
	}
	if s.includes(monday.Add(570*time.Minute + time.Nanosecond)) {
		t.Error("allowed sub-minute start")
	}
	for _, bad := range [][]workday{nil, {{1, 0, 60}, {1, 90, 150}}, {{0, 0, 60}}, {{3, 60, 90}}, {{3, -60, 0}}, {{2, 0, 1500}}, {{2, 5, 65}}} {
		s.Hours = bad
		if s.validate() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}
