package events

import (
	"net/http"

	repo "github.com/TaichKarna/Relay/internal/db/generated"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(db *pgxpool.Pool) http.Handler {
	r := chi.NewRouter()

	eventService := NewEventService(repo.New(db))
	eventHandler := NewEventHandler(eventService)

	r.Get("/", http.HandlerFunc(eventHandler.GetAllEvents))
	r.Get("/{id}", http.HandlerFunc(eventHandler.GetEventByID))
	r.Get("/{technical_name}", http.HandlerFunc(eventHandler.GetEventsByTechnicalName))
	r.Post("/", http.HandlerFunc(eventHandler.CreateEvent))

	return r
}
