CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 48)
);

CREATE TABLE sessions (
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id),
    expires_at timestamptz NOT NULL
);

CREATE TABLE rooms (
    id text PRIMARY KEY,
    description text NOT NULL,
    last_sequence bigint NOT NULL DEFAULT 0 CHECK (last_sequence >= 0)
);

CREATE TABLE messages (
    room_id text NOT NULL REFERENCES rooms(id),
    sequence bigint NOT NULL CHECK (sequence > 0),
    author_id uuid NOT NULL REFERENCES users(id),
    client_id uuid NOT NULL,
    body text NOT NULL CHECK (char_length(body) BETWEEN 1 AND 4000),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (room_id, sequence),
    UNIQUE (room_id, author_id, client_id)
);

INSERT INTO rooms (id, description) VALUES
    ('geral', 'Conversas e avisos de toda a equipe'),
    ('engenharia', 'Decisões técnicas, entregas e dúvidas'),
    ('ideias', 'Sugestões para o próximo ciclo');
