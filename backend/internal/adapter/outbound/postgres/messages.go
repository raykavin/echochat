package postgres

import (
	"context"
	"errors"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/raykavin/echochat/internal/modules/messages/application"
	"github.com/raykavin/echochat/internal/modules/messages/domain"
)

func (s *Store) Append(ctx context.Context, m domain.Message) (domain.Message, bool, error) {
	created := false
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// The room lock serializes retries with new sends and orders commits.
		err := tx.QueryRow(ctx, "SELECT last_sequence FROM rooms WHERE id=$1 FOR UPDATE", m.RoomID).Scan(&m.Sequence)
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.ErrRoom
		}
		if err != nil {
			return err
		}
		var body string
		var original int64
		err = tx.QueryRow(ctx, `SELECT sequence,body,created_at FROM messages
  WHERE room_id=$1 AND author_id=$2 AND client_id=$3`, m.RoomID, m.Author.ID, m.ClientID).Scan(&original, &body, &m.CreatedAt)
		if err == nil {
			if body != m.Text {
				return domain.ErrConflict
			}
			m.Sequence = original
			return nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return err
		}
		m.Sequence++
		if _, err = tx.Exec(ctx, "UPDATE rooms SET last_sequence=$2 WHERE id=$1", m.RoomID, m.Sequence); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `INSERT INTO messages(room_id,sequence,author_id,client_id,body)
  VALUES ($1,$2,$3,$4,$5) RETURNING created_at`, m.RoomID, m.Sequence, m.Author.ID, m.ClientID, m.Text).Scan(&m.CreatedAt)
		created = err == nil
		return err
	})
	if err != nil {
		return domain.Message{}, false, err
	}
	return m, created, nil
}

func (s *Store) History(ctx context.Context, room string, c application.Cursor) ([]domain.Message, error) {
	var exists bool
	if err := s.pool.QueryRow(ctx, "SELECT EXISTS(SELECT FROM rooms WHERE id=$1)", room).Scan(&exists); err != nil {
		return nil, err
	}
	if !exists {
		return nil, domain.ErrRoom
	}
	query := `SELECT m.room_id,m.sequence,m.client_id::text,u.id::text,u.name,m.body,m.created_at
 FROM messages m JOIN users u ON u.id=m.author_id WHERE m.room_id=$1 `
	bound := c.Before
	if c.After > 0 {
		query += "AND m.sequence>$2 ORDER BY m.sequence ASC"
		bound = c.After
	} else {
		query += "AND ($2::bigint=0 OR m.sequence<$2) ORDER BY m.sequence DESC"
	}
	rows, err := s.pool.Query(ctx, query+" LIMIT $3", room, bound, application.PageSize)
	if err != nil {
		return nil, err
	}
	result, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Message, error) {
		var m domain.Message
		err := row.Scan(&m.RoomID, &m.Sequence, &m.ClientID, &m.Author.ID, &m.Author.Name, &m.Text, &m.CreatedAt)
		return m, err
	})
	if c.After == 0 {
		slices.Reverse(result)
	}
	return result, err
}
