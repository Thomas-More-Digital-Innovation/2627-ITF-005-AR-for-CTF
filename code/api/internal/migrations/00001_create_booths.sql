-- +goose Up
CREATE TABLE booths (
    id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    token text NOT NULL UNIQUE CHECK (token !~ '^[[:space:]]*$'),
    token_hash text NOT NULL UNIQUE CHECK (token_hash !~ '^[[:space:]]*$'),
    question text NOT NULL CHECK (question !~ '^[[:space:]]*$'),
    accepted_answers text[] NOT NULL CHECK (
        cardinality(accepted_answers) > 0
        AND array_position(accepted_answers, NULL) IS NULL
        AND array_to_string(accepted_answers, E'\x1f')
            !~ E'(^|\x1f)[[:space:]]*(\x1f|$)'
    ),
    flag text NOT NULL CHECK (flag !~ '^[[:space:]]*$'),
    presentation text NOT NULL CHECK (presentation !~ '^[[:space:]]*$'),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE booths;
