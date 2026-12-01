-- +goose Up
CREATE TABLE booths (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    token text NOT NULL UNIQUE CHECK (token ~ '^[A-Za-z0-9_-]+$'),
    token_hash text GENERATED ALWAYS AS (encode(sha256(token::bytea), 'hex')) STORED UNIQUE,
    question text NOT NULL CHECK (question !~ '^[[:space:]]*$'),
    accepted_answers text[] NOT NULL CHECK (
        cardinality(accepted_answers) > 0 AND array_position(accepted_answers, NULL) IS NULL
    ),
    flag text NOT NULL CHECK (flag !~ '^[[:space:]]*$'),
    presentation text NOT NULL CHECK (presentation !~ '^[[:space:]]*$'),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE booths;
