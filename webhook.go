package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
)

type event struct {
	ID        string    `json:"id"`
	Type      string    `json:"type"`
	BookingID int64     `json:"bookingId"`
	Calendar  string    `json:"calendar"`
	StartsAt  time.Time `json:"startsAt"`
	Client    user      `json:"client"`
}

var webhookClient = &http.Client{
	Timeout:       4 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (s *server) sendEvents(ctx context.Context, url string) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			for ctx.Err() == nil {
				err := s.deliver(ctx, webhookClient, url)
				if errors.Is(err, pgx.ErrNoRows) {
					break
				}
				if err != nil {
					log.Printf("webhook: %v", err)
					break
				}
			}
		}
	}
}

func (s *server) deliver(ctx context.Context, client *http.Client, url string) error {
	// Lease an event before the network call. A crash makes it eligible again in 30s.
	e := event{Type: "booking.created"}
	var attempt int
	err := s.db.QueryRow(ctx, `WITH claimed AS (
        UPDATE outbox SET attempts=attempts+1,next_attempt=now()+interval '30 seconds'
        WHERE booking_id=(
            SELECT booking_id FROM outbox WHERE sent_at IS NULL AND next_attempt<=now()
            ORDER BY next_attempt LIMIT 1 FOR UPDATE SKIP LOCKED
        ) RETURNING booking_id,attempts
    )
    SELECT b.id,c.slug,b.starts_at,u.first_name,u.last_name,u.phone,claimed.attempts
    FROM claimed JOIN bookings b ON b.id=claimed.booking_id
    JOIN calendars c ON c.id=b.calendar_id JOIN users u ON u.id=b.client_id`).
		Scan(&e.BookingID, &e.Calendar, &e.StartsAt, &e.Client.FirstName, &e.Client.LastName, &e.Client.Phone, &attempt)
	if err != nil {
		return err
	}
	e.ID = fmt.Sprintf("%s.%d", e.Type, e.BookingID)
	if _, err = postEvent(ctx, client, url, e); err != nil {
		delay := min(300, 2<<min(attempt, 8))
		_, dbErr := s.db.Exec(ctx, `UPDATE outbox SET next_attempt=now()+$2*interval '1 second'
            WHERE booking_id=$1`, e.BookingID, delay)
		if dbErr != nil {
			return dbErr
		}
		return fmt.Errorf("%s attempt %d, retry in %ds: %w", e.ID, attempt, delay, err)
	}
	_, err = s.db.Exec(ctx, "UPDATE outbox SET sent_at=now() WHERE booking_id=$1", e.BookingID)
	return err
}

func postEvent(ctx context.Context, client *http.Client, url string, e event) (int, error) {
	body, err := json.Marshal(e)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, errors.New("invalid WEBHOOK_URL")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", e.ID)
	resp, err := client.Do(req)
	if err != nil {
		return 0, errors.New("recipient unreachable")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return resp.StatusCode, nil
}

const localWebhook = "http://127.0.0.1:8080/demo/webhook"

func (s *server) testWebhook(w http.ResponseWriter, r *http.Request) error {
	now := time.Now().UTC()
	sample := event{
		ID: fmt.Sprintf("demo.%d", now.UnixNano()), Type: "booking.created",
		Calendar: "demo", BookingID: 0, StartsAt: now.Truncate(time.Hour).Add(time.Hour),
		Client: user{FirstName: "Анна", LastName: "Тестова", Phone: "+70000000000"},
	}
	status, err := postEvent(r.Context(), webhookClient, s.demoURL, sample)
	if err != nil {
		return problem{502, "Локальный приёмник не принял тест. Повторите отправку."}
	}
	reply(w, 200, map[string]any{"event": sample, "status": status, "sentAt": time.Now().UTC()})
	return nil
}

func (s *server) deliveries(w http.ResponseWriter, r *http.Request) error {
	// This local demo page has no login. Only expose delivery metadata.
	type delivery struct {
		BookingID   int64      `json:"bookingId"`
		Attempts    int        `json:"attempts"`
		CreatedAt   time.Time  `json:"createdAt"`
		SentAt      *time.Time `json:"sentAt"`
		NextAttempt time.Time  `json:"nextAttempt"`
	}
	rows, err := s.db.Query(r.Context(), `SELECT o.booking_id,o.attempts,b.created_at,o.sent_at,o.next_attempt
		FROM outbox o JOIN bookings b ON b.id=o.booking_id ORDER BY o.booking_id DESC LIMIT 30`)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[delivery])
	if err != nil {
		return err
	}
	reply(w, 200, items)
	return nil
}

func demoWebhook(w http.ResponseWriter, r *http.Request) error {
	var e event
	if err := decode(r, &e); err != nil {
		return err
	}
	if e.Type != "booking.created" || e.ID == "" || e.StartsAt.IsZero() {
		return problem{400, "Некорректное событие."}
	}
	if e.BookingID == 0 {
		log.Print("demo webhook received: test booking.created")
	} else {
		log.Printf("demo webhook received: booking.created #%d at %s", e.BookingID, e.StartsAt.In(moscow).Format(time.RFC3339))
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
