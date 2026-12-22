//go:build integration

package httpapi_test

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/jackc/pgx/v5"

	"github.com/raykavin/echochat/internal/adapter/inbound/httpapi"
	"github.com/raykavin/echochat/internal/adapter/outbound/postgres"
	"github.com/raykavin/echochat/internal/modules/messages/application"
	"github.com/raykavin/echochat/internal/realtime"
)

func setup(t *testing.T) string {
	t.Helper()
	ctx := t.Context()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Fatal("TEST_DATABASE_URL must point to a disposable database")
	}
	db, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal("database connection failed")
	}
	schema := "test_" + strings.ToLower(rand.Text())
	if _, err = db.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := db.Exec(cleanup, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
		_ = db.Close(cleanup)
	})
	separator := "?"
	if strings.Contains(dsn, "?") {
		separator = "&"
	}
	store, err := postgres.Open(ctx, dsn+separator+"search_path="+schema)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(store.Close)
	for range 2 {
		if err = store.Migrate(ctx); err != nil {
			t.Fatal(err)
		}
	}
	hub := realtime.New()
	server := httptest.NewServer(httpapi.New(store, application.New(store, hub), hub))
	t.Cleanup(server.Close)
	return server.URL
}

func TestChat(t *testing.T) {
	base := setup(t)
	client := &http.Client{Timeout: 10 * time.Second}
	call := func(method, path, body, cookie string, want int) (string, string) {
		t.Helper()
		req, err := http.NewRequest(method, base+path, strings.NewReader(body))
		if err != nil {
			t.Error(err)
			return "", ""
		}
		req.Header.Set("Cookie", cookie)
		req.Header.Set("Content-Type", "application/json")
		res, err := client.Do(req)
		if err != nil {
			t.Error(err)
			return "", ""
		}
		defer res.Body.Close()
		b, _ := io.ReadAll(res.Body)
		if res.StatusCode != want {
			t.Errorf("%s %s expected %d got %d %s", method, path, want, res.StatusCode, b)
		}
		return string(b), strings.Split(res.Header.Get("Set-Cookie"), ";")[0]
	}
	const session = "/api/v1/session"
	const messages = "/api/v1/rooms/geral/messages"
	const body = `{"client_id":"01234567-89ab-4cde-8012-3456789abcde","text":"Olá"}`
	call("GET", "/readyz", "", "", 200)
	call("GET", messages, "", "", 401)
	call("POST", session, `{"name":" "}`, "", 400)
	_, alice := call("POST", session, `{"name":"Alice"}`, "", 201)
	_, bob := call("POST", session, `{"name":"Beto"}`, "", 201)
	call("GET", "/api/v1/rooms", "", alice, 200)
	call("GET", messages+"?before=5&after=3", "", alice, 400)
	call("GET", "/api/v1/rooms/other/messages", "", alice, 404)
	call("POST", messages, `{"author":"spoof"}`, alice, 400)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	ws, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(base, "http")+"/api/v1/rooms/geral/events", &websocket.DialOptions{HTTPHeader: http.Header{"Cookie": {bob}}})
	if err != nil {
		t.Fatal(err)
	}
	defer ws.CloseNow()
	event := func(want string) {
		_, data, err := ws.Read(ctx)
		if err != nil || string(data) != want {
			t.Fatalf("event %s: %v", data, err)
		}
	}
	event(`{"type":"ready"}`)
	var wg sync.WaitGroup
	var created atomic.Int32
	for range 12 {
		wg.Go(func() {
			req, err := http.NewRequestWithContext(ctx, "POST", base+messages, strings.NewReader(body))
			if err != nil {
				t.Error(err)
				return
			}
			req.Header.Set("Cookie", alice)
			req.Header.Set("Content-Type", "application/json")
			res, err := client.Do(req)
			if err != nil {
				t.Error(err)
				return
			}
			defer res.Body.Close()
			b, _ := io.ReadAll(res.Body)
			if res.StatusCode == 201 {
				created.Add(1)
			} else if res.StatusCode != 200 {
				t.Errorf("unexpected %s %s", res.Status, b)
			}
			if !strings.Contains(string(b), `"sequence":1,`) {
				t.Errorf("inconsistent response %s", b)
			}
		})
	}
	wg.Wait()
	if created.Load() != 1 {
		t.Fatalf("created %d messages", created.Load())
	}
	event(`{"type":"messages.changed"}`)
	call("POST", messages, strings.Replace(body, "Olá", "Outro", 1), alice, 409)
	call("POST", messages, body, bob, 201)
	call("POST", "/api/v1/rooms/ideias/messages", body, alice, 201)
	for i := 3; i <= 55; i++ {
		payload := strings.Replace(body, "01234567", fmt.Sprintf("%08x", i), 1)
		wg.Go(func() { call("POST", messages, payload, alice, 201) })
	}
	wg.Wait()
	for _, check := range []struct {
		query       string
		start, size int
	}{{"", 6, 50}, {"?after=1", 2, 50}, {"?before=6", 1, 5}, {"?after=55", 0, 0}} {
		data, _ := call("GET", messages+check.query, "", bob, 200)
		var got []struct{ Sequence int }
		if err := json.Unmarshal([]byte(data), &got); err != nil || got == nil || len(got) != check.size {
			t.Fatalf("invalid history %s", data)
		}
		for i, m := range got {
			if m.Sequence != check.start+i {
				t.Errorf("unexpected sequence %d", m.Sequence)
			}
		}
	}
	call("DELETE", session, "", alice, 204)
	call("GET", messages, "", alice, 401)
}
