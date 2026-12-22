package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	messages "github.com/raykavin/echochat/internal/modules/messages/domain"
	rooms "github.com/raykavin/echochat/internal/modules/rooms/domain"
)

type Store struct{ pool *pgxpool.Pool }

func Open(ctx context.Context, dsn string) (*Store, error) {
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, errors.New("invalid DATABASE_URL")
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errors.New("PostgreSQL unavailable")
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close()                         { s.pool.Close() }
func (s *Store) Ping(ctx context.Context) error { return s.pool.Ping(ctx) }

//go:embed migrations/*.sql
var migrations embed.FS

func (s *Store) Migrate(ctx context.Context) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(4073501);
   CREATE TABLE IF NOT EXISTS echochat_migrations(name text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
			return err
		}
		files, err := migrations.ReadDir("migrations")
		if err != nil {
			return err
		}
		for _, file := range files {
			name := file.Name()
			tag, err := tx.Exec(ctx, "INSERT INTO echochat_migrations(name) VALUES ($1) ON CONFLICT DO NOTHING", name)
			if err != nil {
				return err
			}
			if tag.RowsAffected() == 0 {
				continue
			}
			data, err := migrations.ReadFile("migrations/" + name)
			if err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, string(data)); err != nil {
				return fmt.Errorf("migration %s: %w", name, err)
			}
		}
		return nil
	})
}

func (s *Store) NewGuest(ctx context.Context, name string, hash []byte, expires time.Time) (messages.Author, error) {
	a := messages.Author{Name: name}
	err := s.pool.QueryRow(ctx, `WITH guest AS (INSERT INTO users(name) VALUES ($1) RETURNING id)
 INSERT INTO sessions(token_hash,user_id,expires_at) SELECT $2,id,$3 FROM guest RETURNING user_id::text`, name, hash, expires).Scan(&a.ID)
	return a, err
}

func (s *Store) Session(ctx context.Context, hash []byte) (messages.Author, time.Time, error) {
	var a messages.Author
	var expiry time.Time
	err := s.pool.QueryRow(ctx, `SELECT u.id::text,u.name,s.expires_at FROM sessions s JOIN users u ON u.id=s.user_id
 WHERE token_hash=$1 AND expires_at>now()`, hash).Scan(&a.ID, &a.Name, &expiry)
	if errors.Is(err, pgx.ErrNoRows) {
		return a, expiry, nil
	}
	return a, expiry, err
}

func (s *Store) Logout(ctx context.Context, hash []byte) error {
	_, err := s.pool.Exec(ctx, "DELETE FROM sessions WHERE token_hash=$1", hash)
	return err
}

func (s *Store) Rooms(ctx context.Context) ([]rooms.Room, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, description FROM rooms ORDER BY id='geral' DESC,id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[rooms.Room])
}
