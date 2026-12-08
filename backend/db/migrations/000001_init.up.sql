CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    display_name  TEXT NOT NULL,
    timezone      TEXT NOT NULL DEFAULT 'Asia/Jakarta',
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Email unik tanpa peduli huruf besar/kecil.
CREATE UNIQUE INDEX users_email_lower_idx ON users (lower(email));

CREATE TABLE user_stats (
    user_id          BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    xp               INT NOT NULL DEFAULT 0,
    level            INT NOT NULL DEFAULT 1,
    coins            INT NOT NULL DEFAULT 0,
    current_streak   INT NOT NULL DEFAULT 0,
    longest_streak   INT NOT NULL DEFAULT 0,
    last_active_date DATE
);

-- Refresh token disimpan sebagai hash SHA-256, bukan token asli.
CREATE TABLE refresh_tokens (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX refresh_tokens_user_idx ON refresh_tokens (user_id);

CREATE TABLE materials (
    id         BIGSERIAL PRIMARY KEY,
    jlpt_level SMALLINT NOT NULL CHECK (jlpt_level BETWEEN 1 AND 5),
    kind       TEXT NOT NULL CHECK (kind IN ('sentence', 'word', 'minimal_pair')),
    text       TEXT NOT NULL,
    kana       TEXT NOT NULL,
    meaning_id TEXT NOT NULL DEFAULT '',
    audio_path TEXT,
    tags       TEXT[] NOT NULL DEFAULT '{}',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX materials_level_idx ON materials (jlpt_level, kind);

CREATE TABLE attempts (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    material_id     BIGINT REFERENCES materials(id) ON DELETE SET NULL,
    target          TEXT NOT NULL,
    transcript      TEXT NOT NULL,
    transcript_kana TEXT NOT NULL,
    accuracy        REAL NOT NULL,
    completeness    REAL NOT NULL,
    fluency         REAL NOT NULL,
    total           REAL NOT NULL,
    xp_earned       INT NOT NULL DEFAULT 0,
    stt_engine      TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX attempts_user_created_idx ON attempts (user_id, created_at DESC);
