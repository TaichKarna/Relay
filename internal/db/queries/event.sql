-- name: createEvent :one
INSERT INTO events ( event_definition_id, payload) VALUES
($1, $2) RETURNING *;

-- name: getAllEvents :many
SELECT * FROM events LIMIT $1 OFFSET $2;

-- name: getEventById :one
SELECT * FROM events WHERE event_id = $1;

-- name: getEventsByTechnicalName :one
SELECT * FROM 
events e
JOIN event_definitions ed ON e.event_definition_id = ed.event_definition_id
WHERE ed.event_technical_name = $1;