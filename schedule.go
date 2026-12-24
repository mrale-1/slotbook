package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

const horizon = 60

var moscow = time.FixedZone("MSK", 3*60*60)

// Day is ISO weekday (Monday = 1), Start and End are minutes since midnight.
type workday struct {
	Day   int `json:"day"`
	Start int `json:"start"`
	End   int `json:"end"`
}

type schedule struct {
	Business string    `json:"business"`
	Capacity int       `json:"capacity"`
	Hours    []workday `json:"hours"`
}

type calendar struct {
	Slug string `json:"slug"`
	schedule
}

func (s schedule) validateAndSort() error {
	if utf8.RuneCountInString(s.Business) > 90 {
		return problem{400, "Сократите название до 90 символов."}
	}
	if s.Capacity < 1 || s.Capacity > 100 {
		return problem{400, "Допустимо от 1 до 100 мест."}
	}
	if len(s.Hours) == 0 {
		return problem{400, "Выберите хотя бы один рабочий день."}
	}
	slices.SortFunc(s.Hours, func(a, b workday) int {
		return cmp.Or(cmp.Compare(a.Day, b.Day), cmp.Compare(a.Start, b.Start))
	})
	for i, h := range s.Hours {
		if h.Day < 1 || h.Day > 7 {
			return problem{400, "Проверьте день недели."}
		}
		if h.Start < 0 || h.Start >= 1440 || h.End > 1440 || h.End <= h.Start || h.Start%30 != 0 || (h.End-h.Start)%60 != 0 {
			return problem{400, "Рабочий интервал должен состоять из целых часов."}
		}
		if i > 0 && h.Day == s.Hours[i-1].Day && h.Start < s.Hours[i-1].End {
			return problem{400, "Рабочие интервалы одного дня пересекаются."}
		}
	}
	return nil
}

func midnight(t time.Time) time.Time {
	year, month, day := t.In(moscow).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, moscow)
}

func (s schedule) starts(day time.Time) []time.Time {
	weekday := (int(day.Weekday())+6)%7 + 1
	var slots []time.Time
	for _, h := range s.Hours {
		if h.Day != weekday {
			continue
		}
		for t := h.Start; t+60 <= h.End; t += 60 {
			slots = append(slots, day.Add(time.Duration(t)*time.Minute))
		}
	}
	return slots
}

func (s schedule) includes(t time.Time) bool {
	for _, start := range s.starts(midnight(t)) {
		if start.Equal(t) {
			return true
		}
	}
	return false
}

func (s *server) saveSchedule(w http.ResponseWriter, r *http.Request, u user) error {
	var in schedule
	if err := decode(r, &in); err != nil {
		return err
	}
	in.Business = strings.TrimSpace(in.Business)
	if err := in.validateAndSort(); err != nil {
		return err
	}

	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// The upsert takes the same row lock as book. A conflict rolls back the edit.
	var id int64
	var slug string
	err = tx.QueryRow(ctx, `INSERT INTO calendars(owner_id,business,capacity,hours)
        VALUES ($1,$2,$3,$4) ON CONFLICT(owner_id) DO UPDATE SET
        business=excluded.business, capacity=excluded.capacity, hours=excluded.hours
        RETURNING id,slug`, u.ID, in.Business, in.Capacity, in.Hours).Scan(&id, &slug)
	if err != nil {
		return err
	}
	counts, err := occupied(ctx, tx, id, time.Now())
	if err != nil {
		return err
	}
	for t, count := range counts {
		if !in.includes(t) || count > in.Capacity {
			return problem{409, fmt.Sprintf("На %s уже есть запись. Сохраните этот час и достаточно мест.", t.In(moscow).Format("02.01 в 15:04"))}
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	reply(w, 200, calendar{slug, in})
	return nil
}

type slot struct {
	StartsAt  time.Time `json:"startsAt"`
	Remaining int       `json:"remaining"`
}

// One aggregate query for the entire calendar, shared by reads and edits.
func occupied(ctx context.Context, db interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}, id int64, after time.Time) (map[time.Time]int, error) {
	rows, err := db.Query(ctx, `SELECT starts_at, count(*) FROM bookings
        WHERE calendar_id=$1 AND starts_at>$2 AND cancelled_at IS NULL GROUP BY starts_at`, id, after)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	counts := map[time.Time]int{}
	for rows.Next() {
		var t time.Time
		var n int
		if err := rows.Scan(&t, &n); err != nil {
			return nil, err
		}
		counts[t.UTC()] = n
	}
	return counts, rows.Err()
}

func (s *server) availability(w http.ResponseWriter, r *http.Request) error {
	var id int64
	var name string
	var c schedule
	ctx := r.Context()
	err := s.db.QueryRow(ctx, `SELECT c.id, u.first_name || ' ' || u.last_name, c.business,c.capacity,c.hours
        FROM calendars c JOIN users u ON u.id=c.owner_id WHERE c.slug=$1`, r.PathValue("slug")).
		Scan(&id, &name, &c.Business, &c.Capacity, &c.Hours)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && len(c.Hours) == 0) {
		return problem{404, "Календарь не найден или ещё не опубликован."}
	}
	if err != nil {
		return err
	}
	now := time.Now()
	counts, err := occupied(ctx, s.db, id, now)
	if err != nil {
		return err
	}
	today := midnight(now)
	slots := []slot{}
	for d := 0; d < horizon; d++ {
		for _, t := range c.starts(today.AddDate(0, 0, d)) {
			remaining := c.Capacity - counts[t.UTC()]
			if t.After(now) && remaining > 0 {
				slots = append(slots, slot{t, remaining})
			}
		}
	}
	reply(w, 200, map[string]any{"name": name, "business": c.Business, "capacity": c.Capacity,
		"today": today.Format(time.DateOnly), "slots": slots})
	return nil
}
