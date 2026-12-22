package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"net/url"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/raykavin/echochat/internal/modules/messages/application"
	"github.com/raykavin/echochat/internal/modules/messages/domain"
	rooms "github.com/raykavin/echochat/internal/modules/rooms/domain"
	"github.com/raykavin/echochat/internal/realtime"
)

type Directory interface {
	Ping(context.Context) error
	NewGuest(context.Context, string, []byte, time.Time) (domain.Author, error)
	Session(context.Context, []byte) (domain.Author, time.Time, error)
	Logout(context.Context, []byte) error
	Rooms(context.Context) ([]rooms.Room, error)
}

type api struct {
	dir      Directory
	messages *application.Service
	hub      *realtime.Hub
}

type user struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func New(dir Directory, messages *application.Service, hub *realtime.Hub) http.Handler {
	a := &api{dir, messages, hub}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			origin := r.Header.Get("Origin")
			if origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Scheme != "http" || u.Host != r.Host || (u.Hostname() != "localhost" && u.Hostname() != "127.0.0.1") {
					problem(w, 403, "invalid_origin")
					return
				}
			}
			if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
				problem(w, 403, "invalid_origin")
				return
			}
			next.ServeHTTP(w, r)
		})
	})
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { reply(w, 200, map[string]string{"status": "ok"}) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if dir.Ping(ctx) != nil {
			problem(w, 503, "database_unavailable")
			return
		}
		reply(w, 200, map[string]string{"status": "ready"})
	})
	r.Route("/api/v1", func(r chi.Router) {
		r.Post("/session", a.login)
		r.Group(func(r chi.Router) {
			r.Use(a.session)
			r.Get("/session", func(w http.ResponseWriter, r *http.Request) {
				u := current(r).author
				reply(w, 200, user{u.ID, u.Name})
			})
			r.Delete("/session", a.logout)
			r.Get("/rooms", a.rooms)
			r.Get("/rooms/{room}/messages", a.history)
			r.Post("/rooms/{room}/messages", a.send)
			r.Get("/rooms/{room}/events", a.events)
		})
	})
	r.NotFound(func(w http.ResponseWriter, _ *http.Request) { problem(w, 404, "not_found") })
	return r
}

func decode(w http.ResponseWriter, r *http.Request, dest any) bool {
	if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
		problem(w, 415, "expected_json")
		return false
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 32<<10))
	d.DisallowUnknownFields()
	if d.Decode(dest) != nil || d.Decode(&struct{}{}) != io.EOF {
		problem(w, 400, "invalid_json")
		return false
	}
	return true
}

func reply(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func problem(w http.ResponseWriter, status int, code string) {
	reply(w, status, map[string]string{"error": code})
}

func fail(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrConflict):
		problem(w, 409, "client_id_conflict")
	case errors.Is(err, domain.ErrRoom):
		problem(w, 404, "room_not_found")
	case errors.Is(err, domain.ErrInvalid):
		problem(w, 400, "invalid_message")
	default:
		problem(w, 500, "internal_error")
	}
}
