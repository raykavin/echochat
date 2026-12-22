package httpapi

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/raykavin/echochat/internal/modules/messages/domain"
)

const cookieName = "echochat_dev"

type sessionKey struct{}
type sessionData struct {
	author  domain.Author
	hash    [32]byte
	expires time.Time
}

func current(r *http.Request) sessionData { return r.Context().Value(sessionKey{}).(sessionData) }

func (a *api) login(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Name string `json:"name"`
	}
	if !decode(w, r, &input) {
		return
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > 48 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		problem(w, 400, "invalid_name")
		return
	}
	token := rand.Text()
	hash := sha256.Sum256([]byte(token))
	expiry := time.Now().Add(8 * time.Hour)
	author, err := a.dir.NewGuest(r.Context(), name, hash[:], expiry)
	if err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: token, Path: "/api/v1", HttpOnly: true, SameSite: http.SameSiteStrictMode, Expires: expiry})
	reply(w, 201, user{author.ID, author.Name})
}

func (a *api) session(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := r.Cookie(cookieName)
		if err != nil {
			problem(w, 401, "unauthorized")
			return
		}
		hash := sha256.Sum256([]byte(c.Value))
		author, expiry, err := a.dir.Session(r.Context(), hash[:])
		if err != nil {
			fail(w, err)
			return
		}
		if author.ID == "" {
			problem(w, 401, "unauthorized")
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), sessionKey{}, sessionData{author, hash, expiry})))
	})
}

func (a *api) logout(w http.ResponseWriter, r *http.Request) {
	s := current(r)
	if err := a.dir.Logout(r.Context(), s.hash[:]); err != nil {
		fail(w, err)
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieName, Path: "/api/v1", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: -1})
	w.WriteHeader(http.StatusNoContent)
}
