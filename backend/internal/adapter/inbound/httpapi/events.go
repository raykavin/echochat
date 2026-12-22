package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/coder/websocket"
	"github.com/go-chi/chi/v5"
)

func (a *api) events(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "room")
	list, err := a.dir.Rooms(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	found := false
	for _, room := range list {
		if room.ID == id {
			found = true
			break
		}
	}
	if !found {
		problem(w, 404, "room_not_found")
		return
	}

	s := current(r)
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return
	}
	defer conn.CloseNow()
	ctx, cancel := context.WithDeadline(r.Context(), s.expires)
	defer cancel()
	ctx = conn.CloseRead(ctx)
	changes, unsubscribe := a.hub.Subscribe(id)
	defer unsubscribe()
	write := func(body string) error {
		op, done := context.WithTimeout(ctx, 5*time.Second)
		defer done()
		return conn.Write(op, websocket.MessageText, []byte(body))
	}
	if write(`{"type":"ready"}`) != nil {
		return
	}
	tick := time.NewTicker(25 * time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			op, done := context.WithTimeout(ctx, 5*time.Second)
			err := conn.Ping(op)
			done()
			if err != nil {
				return
			}
		case <-changes:
			actor, _, err := a.dir.Session(ctx, s.hash[:])
			if err != nil || actor.ID != s.author.ID {
				return
			}
			if write(`{"type":"messages.changed"}`) != nil {
				return
			}
		}
	}
}
