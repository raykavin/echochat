package application

import (
	"context"

	"github.com/raykavin/echochat/internal/modules/messages/domain"
)

const PageSize = 50

// The zero cursor selects the newest page. Both bounds are exclusive.
type Cursor struct{ After, Before int64 }

type Repository interface {
	Append(context.Context, domain.Message) (saved domain.Message, created bool, err error)
	History(context.Context, string, Cursor) ([]domain.Message, error)
}

type Notifier interface{ Changed(room string) }

type Service struct {
	repo   Repository
	events Notifier
}

func New(repo Repository, events Notifier) *Service {
	return &Service{repo: repo, events: events}
}

func (s *Service) Send(ctx context.Context, room string, actor domain.Author, clientID, text string) (domain.Message, bool, error) {
	draft, err := domain.New(room, actor, clientID, text)
	if err != nil {
		return domain.Message{}, false, err
	}
	saved, created, err := s.repo.Append(ctx, draft)
	if err == nil && created {
		s.events.Changed(room)
	}
	return saved, created, err
}

func (s *Service) History(ctx context.Context, room string, c Cursor) ([]domain.Message, error) {
	if c.After < 0 || c.Before < 0 || (c.After > 0 && c.Before > 0) {
		return nil, domain.ErrInvalid
	}
	return s.repo.History(ctx, room, c)
}
