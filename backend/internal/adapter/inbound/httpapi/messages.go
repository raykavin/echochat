package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/raykavin/echochat/internal/modules/messages/application"
	"github.com/raykavin/echochat/internal/modules/messages/domain"
)

func (a *api) rooms(w http.ResponseWriter, r *http.Request) {
	list, err := a.dir.Rooms(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	result := make([]map[string]string, 0, len(list))
	for _, room := range list {
		result = append(result, map[string]string{"id": room.ID, "description": room.Description})
	}
	reply(w, 200, result)
}

type message struct {
	RoomID    string    `json:"room_id"`
	Sequence  int64     `json:"sequence"`
	Author    user      `json:"author"`
	ClientID  string    `json:"client_id"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
}

func view(m domain.Message) message {
	return message{m.RoomID, m.Sequence, user{m.Author.ID, m.Author.Name}, m.ClientID, m.Text, m.CreatedAt.UTC()}
}

func (a *api) history(w http.ResponseWriter, r *http.Request) {
	c := application.Cursor{}
	q := r.URL.Query()
	for key, values := range q {
		v, err := strconv.ParseInt(values[0], 10, 64)
		if len(q) > 1 || len(values) != 1 || err != nil || v < 1 {
			problem(w, 400, "invalid_cursor")
			return
		}
		switch key {
		case "after":
			c.After = v
		case "before":
			c.Before = v
		default:
			problem(w, 400, "invalid_cursor")
			return
		}
	}
	list, err := a.messages.History(r.Context(), chi.URLParam(r, "room"), c)
	if err != nil {
		fail(w, err)
		return
	}
	result := make([]message, 0, len(list))
	for _, m := range list {
		result = append(result, view(m))
	}
	reply(w, 200, result)
}

func (a *api) send(w http.ResponseWriter, r *http.Request) {
	var input struct {
		ClientID string `json:"client_id"`
		Text     string `json:"text"`
	}
	if !decode(w, r, &input) {
		return
	}
	m, created, err := a.messages.Send(r.Context(), chi.URLParam(r, "room"), current(r).author, input.ClientID, input.Text)
	if err != nil {
		fail(w, err)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	reply(w, status, view(m))
}
