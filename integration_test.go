package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Each test owns a fresh schema, including when tests share a database in CI.
func testServer(t *testing.T) *server {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set TEST_DATABASE_URL to run with PostgreSQL")
	}
	ctx := t.Context()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("slotbook_test_%d", time.Now().UnixNano())
	cfg.ConnConfig.RuntimeParams["search_path"] = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if _, err = pool.Exec(ctx, "CREATE SCHEMA "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(context.Background(), "DROP SCHEMA "+name+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if _, err = pool.Exec(ctx, schema); err != nil {
		t.Fatal(err)
	}
	return &server{db: pool}
}

func request(h http.Handler, cookie *http.Cookie, method, path string, body any) *httptest.ResponseRecorder {
	data, err := json.Marshal(body)
	if err != nil {
		panic(err)
	}
	req := httptest.NewRequest(method, path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		req.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	return w
}

func check(t *testing.T, w *httptest.ResponseRecorder, want int, out any) {
	t.Helper()
	if w.Code != want {
		t.Fatalf("expected %d, got %d: %s", want, w.Code, w.Body.String())
	}
	if out != nil {
		if err := json.Unmarshal(w.Body.Bytes(), out); err != nil {
			t.Fatal(err)
		}
	}
}

func login(t *testing.T, h http.Handler, i int) *http.Cookie {
	t.Helper()
	w := request(h, nil, "POST", "/api/session", map[string]any{
		"firstName": "Анна", "lastName": "Соколова", "phone": fmt.Sprintf("+7999000%04d", i),
		"code": "0000", "admin": i < 10,
	})
	check(t, w, 204, nil)
	return w.Result().Cookies()[0]
}

func publish(t *testing.T, h http.Handler, admin *http.Cookie, capacity int) (string, time.Time) {
	t.Helper()
	tomorrow := midnight(time.Now()).AddDate(0, 0, 1)
	day := (int(tomorrow.Weekday())+6)%7 + 1
	s := schedule{Business: "Студия", Capacity: capacity, Hours: []workday{{day, 540, 660}}}
	var c calendar
	check(t, request(h, admin, "PUT", "/api/schedule", s), 200, &c)
	if c.Slug == "" {
		t.Fatal("missing public link")
	}
	return "/api/calendars/" + c.Slug, tomorrow.Add(9 * time.Hour)
}

func TestLoginCheck(t *testing.T) {
	h := testServer(t).routes()
	checkPhone := func(phone string, status int) {
		t.Helper()
		w := request(h, nil, "POST", "/api/session/check", map[string]string{"phone": phone})
		check(t, w, status, nil)
		if len(w.Result().Cookies()) != 0 {
			t.Fatal("check must not create a session")
		}
	}
	checkPhone("123", 400)
	checkPhone("+7 (999) 000-00-10", 404)
	login(t, h, 10)
	checkPhone("8 999 000 00 10", 204)
	checkPhone("+7 (999) 000-00-10", 204)
	check(t, request(h, nil, "GET", "/api/bookings", nil), 401, nil)
}

func TestSplitCalendar(t *testing.T) {
	h := testServer(t).routes()
	owner, client := login(t, h, 1), login(t, h, 10)
	path, at := publish(t, h, owner, 1)
	day := (int(at.Weekday())+6)%7 + 1
	week := schedule{Capacity: 1, Hours: []workday{{day, 960, 1200}, {day, 540, 840}}}
	check(t, request(h, owner, "PUT", "/api/schedule", week), 200, nil)
	var me struct{ Calendar calendar }
	check(t, request(h, owner, "GET", "/api/me", nil), 200, &me)
	if len(me.Calendar.Hours) != 2 || me.Calendar.Hours[0].Start != 540 {
		t.Fatal("wrong saved intervals")
	}
	var public struct{ Slots []slot }
	check(t, request(h, nil, "GET", path, nil), 200, &public)
	if len(public.Slots) < 9 || !public.Slots[5].StartsAt.Equal(at.Add(7*time.Hour)) {
		t.Fatal("wrong public intervals")
	}
	for _, shift := range []int{5, 6, 11} {
		check(t, request(h, client, "POST", path+"/bookings", map[string]any{"startsAt": at.Add(time.Duration(shift) * time.Hour)}), 409, nil)
	}
	check(t, request(h, client, "POST", path+"/bookings", map[string]any{"startsAt": at.Add(7 * time.Hour)}), 201, nil)
	week.Hours = []workday{{day, 540, 840}, {day, 780, 1080}}
	check(t, request(h, owner, "PUT", "/api/schedule", week), 400, nil)
	week.Hours = week.Hours[:1]
	check(t, request(h, owner, "PUT", "/api/schedule", week), 409, nil)
	check(t, request(h, owner, "GET", "/api/me", nil), 200, &me)
	if len(me.Calendar.Hours) != 2 {
		t.Fatal("failed edit changed schedule")
	}
}

func TestCapacity(t *testing.T) {
	for _, capacity := range []int{1, 3} {
		t.Run(fmt.Sprint(capacity), func(t *testing.T) {
			s := testServer(t)
			h := s.routes()
			admin := login(t, h, 1)
			path, start := publish(t, h, admin, capacity)
			body := map[string]any{"startsAt": start}
			const clients = 20
			var cookies [clients]*http.Cookie
			var results [clients]*httptest.ResponseRecorder
			ready := make(chan struct{})
			var wg sync.WaitGroup
			for i := range clients {
				cookies[i] = login(t, h, 10+i)
				wg.Go(func() {
					<-ready
					results[i] = request(h, cookies[i], "POST", path+"/bookings", body)
				})
			}
			close(ready)
			wg.Wait()
			wins := 0
			var winner, other *http.Cookie
			var booked struct{ ID int64 }
			for i, w := range results {
				if w.Code == 201 {
					wins++
					winner = cookies[i]
					check(t, w, 201, &booked)
				} else {
					other = cookies[i]
					check(t, w, 409, nil)
				}
			}
			if wins != capacity {
				t.Fatalf("%d bookings for %d seats", wins, capacity)
			}
			var events int
			if err := s.db.QueryRow(t.Context(), "SELECT count(*) FROM outbox").Scan(&events); err != nil || events != wins {
				t.Fatalf("events %d, err %v", events, err)
			}
			var pub struct{ Slots []slot }
			check(t, request(h, nil, "GET", path, nil), 200, &pub)
			if len(pub.Slots) == 0 || pub.Slots[0].StartsAt.Equal(start) {
				t.Fatal("full slot still visible")
			}
			day := (int(start.Weekday())+6)%7 + 1
			invalid := schedule{Capacity: capacity, Hours: []workday{{day, 600, 660}}}
			check(t, request(h, admin, "PUT", "/api/schedule", invalid), 409, nil)
			if capacity > 1 {
				invalid = schedule{Capacity: 1, Hours: []workday{{day, 540, 660}}}
				check(t, request(h, admin, "PUT", "/api/schedule", invalid), 409, nil)
			}
			del := fmt.Sprintf("/api/bookings/%d", booked.ID)
			check(t, request(h, other, "DELETE", del, nil), 404, nil)
			check(t, request(h, winner, "DELETE", del, nil), 204, nil)
			check(t, request(h, winner, "DELETE", del, nil), 404, nil)
			check(t, request(h, nil, "GET", path, nil), 200, &pub)
			if !pub.Slots[0].StartsAt.Equal(start) || pub.Slots[0].Remaining != 1 {
				t.Fatal("cancelled seat missing")
			}
			check(t, request(h, other, "POST", path+"/bookings", body), 201, nil)
		})
	}
}

func TestHistoryAndAccess(t *testing.T) {
	h := testServer(t).routes()
	check(t, request(h, nil, "POST", "/api/session", map[string]string{"code": "1234", "phone": "89990000010"}), 400, nil)
	check(t, request(h, nil, "GET", "/api/bookings", nil), 401, nil)
	a, b, client := login(t, h, 1), login(t, h, 2), login(t, h, 10)
	var draft struct{ Calendar calendar }
	check(t, request(h, a, "GET", "/api/me", nil), 200, &draft)
	check(t, request(h, nil, "GET", "/api/calendars/"+draft.Calendar.Slug, nil), 404, nil)
	first, at := publish(t, h, a, 3)
	second, _ := publish(t, h, b, 1)
	if first == second || first != "/api/calendars/"+draft.Calendar.Slug {
		t.Fatal("unexpected link")
	}
	for _, bad := range []time.Time{at.Add(-7 * 24 * time.Hour), at.Add(time.Minute), at.AddDate(0, 0, 63)} {
		check(t, request(h, client, "POST", first+"/bookings", map[string]any{"startsAt": bad}), 409, nil)
	}
	body := map[string]any{"startsAt": at}
	check(t, request(h, client, "POST", first+"/bookings", body), 201, nil)
	check(t, request(h, client, "POST", first+"/bookings", body), 409, nil)
	if updated, _ := publish(t, h, a, 2); updated != first {
		t.Fatal("calendar URL changed after editing capacity")
	}
	public := request(h, nil, "GET", first, nil)
	var view struct{ Slots []slot }
	check(t, public, 200, &view)
	if len(view.Slots) == 0 || view.Slots[0].Remaining != 1 || bytes.Contains(public.Body.Bytes(), []byte("+7999")) {
		t.Fatal("incorrect public availability or exposed phone")
	}
	check(t, request(h, client, "POST", second+"/bookings", map[string]any{"startsAt": at.Add(time.Hour)}), 201, nil)
	var agenda []appointment
	check(t, request(h, a, "GET", "/api/agenda", nil), 200, &agenda)
	if len(agenda) != 1 || agenda[0].Phone != "+79990000010" {
		t.Fatal("wrong owner agenda")
	}
	check(t, request(h, client, "DELETE", "/api/session", nil), 204, nil)
	check(t, request(h, client, "GET", "/api/bookings", nil), 401, nil)
	loginAgain := request(h, nil, "POST", "/api/session", map[string]string{"phone": "8 (999) 000-00-10", "code": "0000"})
	check(t, loginAgain, 204, nil)
	var items []visit
	check(t, request(h, loginAgain.Result().Cookies()[0], "GET", "/api/bookings", nil), 200, &items)
	if len(items) != 2 || items[0].Slug == items[1].Slug {
		t.Fatal("expected visits to both admins")
	}
	check(t, request(h, a, "GET", "/api/bookings", nil), 200, &items)
	if len(items) != 0 {
		t.Fatal("leaked visits")
	}
}

func TestDemoWebhooks(t *testing.T) {
	s := testServer(t)
	const list = "/api/demo/webhooks"
	const send = list + "/test"
	external := s.routes()
	check(t, request(external, nil, "GET", "/demo/webhooks", nil), 404, nil)
	check(t, request(external, nil, "GET", list, nil), 404, nil)
	check(t, request(external, nil, "POST", send, nil), 404, nil)
	check(t, request(external, nil, "POST", "/demo/webhook", nil), 404, nil)

	receiver := httptest.NewServer(api(demoWebhook))
	defer receiver.Close()
	s.demoURL = receiver.URL
	h := s.routes()
	var result struct {
		Status int
		Event  event
	}
	check(t, request(h, nil, "POST", send, nil), 200, &result)
	if result.Status != 204 || result.Event.Type != "booking.created" || result.Event.ID == "" {
		t.Fatalf("invalid demo response: %+v", result)
	}
	var bookings int
	if err := s.db.QueryRow(t.Context(), "SELECT count(*) FROM bookings").Scan(&bookings); err != nil || bookings != 0 {
		t.Fatalf("demo created %d bookings, err %v", bookings, err)
	}
	type row struct {
		Attempts int
		SentAt   *time.Time
	}
	var entries []row
	check(t, request(h, nil, "GET", list, nil), 200, &entries)
	if len(entries) != 0 {
		t.Fatal("test event entered outbox")
	}
	path, at := publish(t, h, login(t, h, 1), 1)
	check(t, request(h, login(t, h, 10), "POST", path+"/bookings", map[string]any{"startsAt": at}), 201, nil)
	check(t, request(h, nil, "GET", list, nil), 200, &entries)
	if len(entries) != 1 || entries[0].SentAt != nil {
		t.Fatal("missing pending booking")
	}
	if err := s.deliver(t.Context(), receiver.Client(), s.demoURL); err != nil {
		t.Fatal(err)
	}
	log := request(h, nil, "GET", list, nil)
	check(t, log, 200, &entries)
	if len(entries) != 1 || entries[0].Attempts != 1 || entries[0].SentAt == nil {
		t.Fatal("missing delivery result")
	}
	for _, private := range []string{"Соколова", "Анна", "+7999", "client", "calendar", "startsAt"} {
		if bytes.Contains(log.Body.Bytes(), []byte(private)) {
			t.Errorf("demo exposed %q", private)
		}
	}
}

func TestWebhookRetry(t *testing.T) {
	s := testServer(t)
	h := s.routes()
	path, start := publish(t, h, login(t, h, 1), 1)
	check(t, request(h, login(t, h, 10), "POST", path+"/bookings", map[string]any{"startsAt": start}), 201, nil)
	var ids []string
	var mu sync.Mutex
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var e event
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			t.Error(err)
		}
		if e.Type != "booking.created" || e.ID == "" || r.Header.Get("Idempotency-Key") != e.ID ||
			e.Client.Phone != "+79990000010" || !e.StartsAt.Equal(start) {
			t.Error("bad event")
		}
		mu.Lock()
		defer mu.Unlock()
		ids = append(ids, e.ID)
		if len(ids) == 1 {
			w.WriteHeader(503)
		} else {
			w.WriteHeader(204)
		}
	}))
	defer receiver.Close()
	ctx := t.Context()
	deliver := func() error { return s.deliver(ctx, receiver.Client(), receiver.URL) }
	if err := deliver(); err == nil {
		t.Fatal("expected failure")
	}
	if err := deliver(); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("retry was not deferred: %v", err)
	}
	if _, err := s.db.Exec(ctx, "UPDATE outbox SET next_attempt=now()"); err != nil {
		t.Fatal(err)
	}
	if err := deliver(); err != nil {
		t.Fatal(err)
	}
	if err := deliver(); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("sent event still pending: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(ids) != 2 || ids[0] != ids[1] {
		t.Fatalf("unexpected deliveries %v", ids)
	}
}
