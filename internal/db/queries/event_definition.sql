-- name: CreateEventDefinition :one
INSERT INTO event_definitions ( event_name, event_technical_name, event_category, event_description, event_parameters) 
VALUES ($1, $2, $3, $4, $5)
RETURNING event_definition_id;

-- name: GetEventDefinition :one
SELECT * from event_definitions
WHERE event_definition_id = $1 LIMIT 1;

-- name: GetEventDefinitionByTechnicalName :one
SELECT * FROM event_definitions WHERE event_technical_name = $1 LIMIT 1;

-- name: GetAllEventDefinition :many
SELECT * from event_definitions
ORDER BY created_at DESC
LIMIT $1 OFFSET $2
;


