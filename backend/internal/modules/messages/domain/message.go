package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrInvalid  = errors.New("invalid message")
	ErrConflict = errors.New("client id already used for a different message")
	ErrRoom     = errors.New("room not found")
	uuid        = regexp.MustCompile("^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$")
)

type Author struct {
	ID   string
	Name string
}

type Message struct {
	RoomID    string
	Author    Author
	ClientID  string
	Text      string
	Sequence  int64
	CreatedAt time.Time
}

func New(room string, author Author, clientID, body string) (Message, error) {
	body = strings.TrimSpace(body)
	if room == "" || author.ID == "" || !uuid.MatchString(clientID) || body == "" ||
		strings.ContainsRune(body, 0) || !utf8.ValidString(body) || utf8.RuneCountInString(body) > 4000 {
		return Message{}, ErrInvalid
	}
	return Message{RoomID: room, Author: author, ClientID: clientID, Text: body}, nil
}
