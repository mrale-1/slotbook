package main

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed schema.sql
var schema string

type server struct {
	db      *pgxpool.Pool
	demoURL string
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("set DATABASE_URL to the Slotbook PostgreSQL database")
	}
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return err
	}
	defer db.Close()
	if _, err := db.Exec(ctx, schema); err != nil {
		return err
	}

	s := server{db: db}
	webhook := os.Getenv("WEBHOOK_URL")
	if webhook == "" || webhook == localWebhook {
		s.demoURL = localWebhook
		webhook = localWebhook
	}
	srv := &http.Server{
		Addr: ":8080", Handler: s.routes(),
		ReadTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: time.Minute,
	}

	done := make(chan error, 1)
	go func() { done <- srv.ListenAndServe() }()
	go s.sendEvents(ctx, webhook)
	log.Print("Slotbook listening on :8080")
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/session/check", api(s.checkLogin))
	mux.HandleFunc("POST /api/session", api(s.signIn))
	mux.HandleFunc("DELETE /api/session", api(s.signOut))
	mux.HandleFunc("GET /api/me", api(s.me))
	mux.HandleFunc("PUT /api/schedule", s.private(s.saveSchedule))
	mux.HandleFunc("GET /api/agenda", s.private(s.agenda))
	mux.HandleFunc("GET /api/calendars/{slug}", api(s.availability))
	mux.HandleFunc("POST /api/calendars/{slug}/bookings", s.private(s.book))
	mux.HandleFunc("GET /api/bookings", s.private(s.visits))
	mux.HandleFunc("DELETE /api/bookings/{id}", s.private(s.cancel))
	pages := []string{"/{$}", "/login", "/schedule", "/agenda", "/bookings", "/c/{slug}"}
	if s.demoURL != "" {
		pages = append(pages, "/demo/webhooks")
		mux.HandleFunc("POST /demo/webhook", api(demoWebhook))
		mux.HandleFunc("GET /api/demo/webhooks", api(s.deliveries))
		mux.HandleFunc("POST /api/demo/webhooks/test", api(s.testWebhook))
	}
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		if err := s.db.Ping(r.Context()); err != nil {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	mux.Handle("GET /assets/", http.FileServer(http.Dir("web/dist")))
	mux.HandleFunc("GET /favicon.svg", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "web/dist/favicon.svg")
	})
	for _, path := range pages {
		mux.HandleFunc("GET "+path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-cache")
			w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
			http.ServeFile(w, r, "web/dist/index.html")
		})
	}
	return http.NewCrossOriginProtection().Handler(mux)
}

type problem struct {
	status  int
	message string
}

func (p problem) Error() string { return p.message }

func api(fn func(http.ResponseWriter, *http.Request) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		r.Body = http.MaxBytesReader(w, r.Body, 16<<10)
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		if err := fn(w, r.WithContext(ctx)); err != nil {
			var p problem
			if !errors.As(err, &p) {
				log.Printf("%s: %v", r.Pattern, err)
				p = problem{500, "Не удалось выполнить запрос. Попробуйте ещё раз."}
			}
			reply(w, p.status, map[string]string{"error": p.message})
		}
	}
}

func decode(r *http.Request, dest any) error {
	media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if media != "application/json" {
		return problem{415, "Ожидается JSON."}
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if dec.Decode(dest) != nil || dec.Decode(new(any)) != io.EOF {
		return problem{400, "Проверьте формат данных."}
	}
	return nil
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		log.Printf("encode response: %v", err)
	}
}
