CREATE TABLE IF NOT EXISTS products (
    id          TEXT     PRIMARY KEY,
    name        TEXT     NOT NULL,
    description TEXT     NOT NULL,
    price       REAL     NOT NULL CHECK (price > 0),
    stock       INTEGER  NOT NULL DEFAULT 0 CHECK (stock >= 0),
    created_at  DATETIME NOT NULL,
    updated_at  DATETIME NOT NULL
);