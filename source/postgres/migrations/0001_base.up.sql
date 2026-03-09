CREATE TABLE IF NOT EXISTS role (
    id   SERIAL PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT
);

CREATE TABLE IF NOT EXISTS "user" (
    id         SERIAL PRIMARY KEY,
    username   TEXT    NOT NULL UNIQUE,
    password   TEXT    NOT NULL,
    color      TEXT,
    enabled    BOOLEAN NOT NULL DEFAULT TRUE,
    role_id    INTEGER NOT NULL REFERENCES role(id)
);

CREATE TABLE IF NOT EXISTS source (
    id          SERIAL PRIMARY KEY,
    name        TEXT        NOT NULL,
    typ         TEXT,
    description TEXT,
    created_at  TIMESTAMP   NOT NULL DEFAULT NOW(),
    created_by  INTEGER     NOT NULL REFERENCES "user"(id),
    updated_at  TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_by  INTEGER     NOT NULL REFERENCES "user"(id)
);

CREATE TABLE IF NOT EXISTS song (
    id          SERIAL PRIMARY KEY,
    name        TEXT        NOT NULL,
    author      TEXT,
    description TEXT,
    source_id   INTEGER     REFERENCES source(id),
    created_at  TIMESTAMP   NOT NULL DEFAULT NOW(),
    created_by  INTEGER     NOT NULL REFERENCES "user"(id),
    updated_at  TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_by  INTEGER     NOT NULL REFERENCES "user"(id)
);

CREATE TABLE IF NOT EXISTS song_set (
    id          SERIAL PRIMARY KEY,
    name        TEXT        NOT NULL,
    created_at  TIMESTAMP   NOT NULL DEFAULT NOW(),
    created_by  INTEGER     NOT NULL REFERENCES "user"(id),
    updated_at  TIMESTAMP   NOT NULL DEFAULT NOW(),
    updated_by  INTEGER     NOT NULL REFERENCES "user"(id)
);

CREATE TABLE IF NOT EXISTS song_set_bindings (
    song_id INTEGER NOT NULL REFERENCES song(id),
    set_id  INTEGER NOT NULL REFERENCES song_set(id),
    position INTEGER NOT NULL,
    PRIMARY KEY (song_id, set_id),
    UNIQUE (set_id, position)
);
