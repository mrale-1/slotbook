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
	if err := s.validateAndSort(); err != nil {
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
	for _, bad := range [][]workday{
		nil, {{1, 0, 60}, {1, 30, 90}}, {{1, 60, 120}, {1, 0, 180}},
		{{1, 0, 60}, {1, 0, 60}}, {{0, 0, 60}}, {{3, 60, 90}},
		{{3, -60, 0}}, {{2, 0, 1500}}, {{2, 5, 65}},
	} {
		s.Hours = bad
		if s.validateAndSort() == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}

func TestSplitDay(t *testing.T) {
	monday := time.Date(2030, 1, 7, 0, 0, 0, 0, moscow)
	s := schedule{Capacity: 1, Hours: []workday{{1, 960, 1200}, {2, 540, 840}, {1, 540, 840}}}
	if err := s.validateAndSort(); err != nil {
		t.Fatal(err)
	}
	starts := s.starts(monday)
	want := []int{9, 10, 11, 12, 13, 16, 17, 18, 19}
	if len(starts) != len(want) {
		t.Fatalf("got %v", starts)
	}
	for i, hour := range want {
		if !starts[i].Equal(monday.Add(time.Duration(hour) * time.Hour)) {
			t.Errorf("wrong start %s", starts[i])
		}
	}
	s.Hours = []workday{{1, 0, 60}, {1, 60, 120}, {1, 150, 210}}
	if err := s.validateAndSort(); err != nil {
		t.Fatal(err)
	}
	if len(s.starts(monday)) != 3 {
		t.Error("expected three starts")
	}
}
