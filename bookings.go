package main

import (
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *server) book(w http.ResponseWriter, r *http.Request, u user) error {
	var in struct {
		StartsAt time.Time `json:"startsAt"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	ctx := r.Context()
	tx, err := s.db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var id int64
	var c schedule
	err = tx.QueryRow(ctx, `SELECT id,capacity,hours FROM calendars WHERE slug=$1 FOR UPDATE`,
		r.PathValue("slug")).Scan(&id, &c.Capacity, &c.Hours)
	if errors.Is(err, pgx.ErrNoRows) {
		return problem{404, "Календарь не найден."}
	}
	if err != nil {
		return err
	}

	t, now := in.StartsAt, time.Now()
	if !t.After(now) || !t.Before(midnight(now).AddDate(0, 0, horizon)) || !c.includes(t) {
		return problem{409, "Это время уже недоступно. Выберите другой час."}
	}

	// A separate statement sees bookings committed while we waited for the lock.
	var used int
	var duplicate bool
	err = tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE client_id=$3)>0 FROM bookings
        WHERE calendar_id=$1 AND starts_at=$2 AND cancelled_at IS NULL`, id, t, u.ID).Scan(&used, &duplicate)
	if err != nil {
		return err
	}
	if duplicate {
		return problem{409, "Вы уже записаны на это время."}
	}
	if used >= c.Capacity {
		return problem{409, "Последнее место уже заняли. Выберите другой час."}
	}

	var bookingID int64
	err = tx.QueryRow(ctx, `INSERT INTO bookings(calendar_id,client_id,starts_at)
        VALUES ($1,$2,$3) RETURNING id`, id, u.ID, t).Scan(&bookingID)
	if err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, "INSERT INTO outbox(booking_id) VALUES ($1)", bookingID); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	reply(w, 201, map[string]int64{"id": bookingID})
	return nil
}

func (s *server) cancel(w http.ResponseWriter, r *http.Request, u user) error {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return problem{400, "Проверьте номер записи."}
	}
	tag, err := s.db.Exec(r.Context(), `UPDATE bookings SET cancelled_at=now()
        WHERE id=$1 AND client_id=$2 AND starts_at>now() AND cancelled_at IS NULL`, id, u.ID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return problem{404, "Запись не найдена или её уже нельзя отменить."}
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type visit struct {
	ID        int64     `json:"id"`
	StartsAt  time.Time `json:"startsAt"`
	Cancelled bool      `json:"cancelled"`
	Name      string    `json:"name"`
	Business  string    `json:"business"`
	Slug      string    `json:"slug"`
}

func (s *server) visits(w http.ResponseWriter, r *http.Request, u user) error {
	rows, err := s.db.Query(r.Context(), `SELECT b.id,b.starts_at,b.cancelled_at IS NOT NULL,
        a.first_name || ' ' || a.last_name,c.business,c.slug
        FROM bookings b JOIN calendars c ON c.id=b.calendar_id JOIN users a ON a.id=c.owner_id
        WHERE b.client_id=$1 ORDER BY b.starts_at,b.id`, u.ID)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[visit])
	if err != nil {
		return err
	}
	reply(w, 200, items)
	return nil
}

type appointment struct {
	StartsAt time.Time `json:"startsAt"`
	Name     string    `json:"name"`
	Phone    string    `json:"phone"`
}

func (s *server) agenda(w http.ResponseWriter, r *http.Request, u user) error {
	rows, err := s.db.Query(r.Context(), `SELECT b.starts_at,client.first_name || ' ' || client.last_name,client.phone
        FROM bookings b JOIN calendars c ON c.id=b.calendar_id JOIN users client ON client.id=b.client_id
        WHERE c.owner_id=$1 AND b.cancelled_at IS NULL AND b.starts_at>now() ORDER BY b.starts_at,b.id`, u.ID)
	if err != nil {
		return err
	}
	items, err := pgx.CollectRows(rows, pgx.RowToStructByPos[appointment])
	if err != nil {
		return err
	}
	reply(w, 200, items)
	return nil
}
