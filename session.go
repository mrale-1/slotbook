package main

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

type user struct {
	ID        int64  `json:"-"`
	FirstName string `json:"firstName"`
	LastName  string `json:"lastName"`
	Phone     string `json:"phone"`
}

func normalizePhone(raw string) string {
	raw = strings.TrimSpace(raw)
	digits := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "", "\u00a0", "").Replace(raw)
	if strings.HasPrefix(digits, "+") {
		digits = digits[1:]
	} else {
		switch {
		case len(digits) == 10:
			digits = "7" + digits
		case len(digits) == 11 && digits[0] == '8':
			digits = "7" + digits[1:]
		case len(digits) == 11 && digits[0] == '7':
		default:
			return ""
		}
	}
	if len(digits) < 8 || len(digits) > 15 || digits[0] == '0' || (digits[0] == '7' && len(digits) != 11) {
		return ""
	}
	for _, d := range digits {
		if d < '0' || d > '9' {
			return ""
		}
	}
	return "+" + digits
}

func validName(s string) bool {
	return utf8.RuneCountInString(s) <= 60 && strings.IndexFunc(s, unicode.IsLetter) >= 0 && strings.IndexFunc(s, unicode.IsControl) < 0
}

var unknownPhone = problem{404, "Аккаунт не найден. Проверьте номер или зарегистрируйтесь."}

func (s *server) checkLogin(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		Phone string `json:"phone"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	phone := normalizePhone(in.Phone)
	if phone == "" {
		return problem{400, "Проверьте номер телефона."}
	}
	var exists bool
	if err := s.db.QueryRow(r.Context(), "SELECT EXISTS(SELECT 1 FROM users WHERE phone=$1)", phone).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return unknownPhone
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) signIn(w http.ResponseWriter, r *http.Request) error {
	var in struct {
		user
		Code     string `json:"code"`
		Admin    bool   `json:"admin"`
		Business string `json:"business"`
	}
	if err := decode(r, &in); err != nil {
		return err
	}
	if in.Code != "0000" {
		return problem{400, "Неверный код. Для демо введите 0000."}
	}
	in.Phone = normalizePhone(in.Phone)
	if in.Phone == "" {
		return problem{400, "Проверьте номер телефона."}
	}
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.Business = strings.TrimSpace(in.Business)
	register := in.Admin || in.FirstName != "" || in.LastName != ""
	if register && (!validName(in.FirstName) || !validName(in.LastName)) {
		return problem{400, "Укажите имя и фамилию."}
	}
	if utf8.RuneCountInString(in.Business) > 90 {
		return problem{400, "Сократите название до 90 символов."}
	}

	ctx := r.Context()
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if register {
		_, err = tx.Exec(ctx, `INSERT INTO users(phone, first_name, last_name)
            VALUES ($1,$2,$3) ON CONFLICT (phone) DO NOTHING`, in.Phone, in.FirstName, in.LastName)
		if err != nil {
			return err
		}
	}
	var id int64
	err = tx.QueryRow(ctx, "SELECT id FROM users WHERE phone=$1", in.Phone).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return unknownPhone
	}
	if err != nil {
		return err
	}
	if in.Admin {
		_, err = tx.Exec(ctx, `INSERT INTO calendars(owner_id,business) VALUES ($1,$2)
            ON CONFLICT (owner_id) DO NOTHING`, id, in.Business)
		if err != nil {
			return err
		}
	}

	token := make([]byte, 32)
	if _, err = rand.Read(token); err != nil {
		return err
	}
	key := hex.EncodeToString(token)
	hash := sha256.Sum256([]byte(key))
	if _, err = tx.Exec(ctx, "DELETE FROM sessions WHERE token_hash=$1 OR expires_at<=now()", sessionHash(r)); err != nil {
		return err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO sessions(token_hash,user_id,expires_at)
        VALUES ($1,$2,now()+interval '30 days')`, hash[:], id); err != nil {
		return err
	}
	if err = tx.Commit(ctx); err != nil {
		return err
	}
	setSession(w, r, key, 30*24*60*60)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func setSession(w http.ResponseWriter, r *http.Request, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: "slotbook", Value: token, MaxAge: maxAge, Path: "/", HttpOnly: true,
		SameSite: http.SameSiteLaxMode, Secure: r.TLS != nil,
	})
}

func sessionHash(r *http.Request) []byte {
	cookie, err := r.Cookie("slotbook")
	if err != nil {
		return nil
	}
	hash := sha256.Sum256([]byte(cookie.Value))
	return hash[:]
}

func (s *server) signOut(w http.ResponseWriter, r *http.Request) error {
	if _, err := s.db.Exec(r.Context(), "DELETE FROM sessions WHERE token_hash=$1", sessionHash(r)); err != nil {
		return err
	}
	setSession(w, r, "", -1)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (s *server) current(r *http.Request) (*user, error) {
	hash := sessionHash(r)
	if hash == nil {
		return nil, nil
	}
	var u user
	err := s.db.QueryRow(r.Context(), `SELECT u.id, u.first_name, u.last_name, u.phone
        FROM sessions s JOIN users u ON u.id=s.user_id
        WHERE s.token_hash=$1 AND s.expires_at>now()`, hash).Scan(&u.ID, &u.FirstName, &u.LastName, &u.Phone)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &u, err
}

func (s *server) private(fn func(http.ResponseWriter, *http.Request, user) error) http.HandlerFunc {
	return api(func(w http.ResponseWriter, r *http.Request) error {
		u, err := s.current(r)
		if err != nil {
			return err
		}
		if u == nil {
			return problem{401, "Войдите по номеру телефона."}
		}
		return fn(w, r, *u)
	})
}

func (s *server) me(w http.ResponseWriter, r *http.Request) error {
	u, err := s.current(r)
	if err != nil {
		return err
	}
	var cal *calendar
	if u != nil {
		var c calendar
		err = s.db.QueryRow(r.Context(), `SELECT slug, business, capacity, hours FROM calendars WHERE owner_id=$1`, u.ID).
			Scan(&c.Slug, &c.Business, &c.Capacity, &c.Hours)
		if err == nil {
			cal = &c
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
	}
	reply(w, 200, map[string]any{"user": u, "calendar": cal})
	return nil
}
