
-- +goose Up
-- +goose StatementBegin

CREATE TABLE event_definitions (
    event_definition_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_name VARCHAR(100) NOT NULL,
    event_technical_name VARCHAR(100) NOT NULL UNIQUE,
    event_category VARCHAR(100),
    event_description TEXT,
    event_parameters JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE events (
    event_id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_definition_id UUID NOT NULL
        REFERENCES event_definitions(event_definition_id),
    payload JSONB NOT NULL,
    received_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE events;
DROP TABLE event_definitions;

-- +goose StatementEnd
