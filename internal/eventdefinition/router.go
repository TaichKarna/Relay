package eventdefinition

import (
	"net/http"

	repo "github.com/TaichKarna/Relay/internal/db/generated"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewRouter(db *pgxpool.Pool) http.Handler {
	r := chi.NewRouter()

	eventdefinitionService := NewService(repo.New(db))
	eventdefinitionHandler := NewHanlder(eventdefinitionService)

	r.Get("/", http.HandlerFunc(eventdefinitionHandler.GetAllEventDefinition))
	r.Get("/{technical_name}", http.HandlerFunc(eventdefinitionHandler.GetEventDefinitionByTechnicalName))
	r.Post("/", http.HandlerFunc(eventdefinitionHandler.CreateEventDefintion))

	return r
}
