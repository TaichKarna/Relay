package main

import (
	"log"
	"log/slog"
	"net/http"
	"time"

	repo "github.com/TaichKarna/Relay/internal/db/generated"
	"github.com/TaichKarna/Relay/internal/eventdefinition"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

type application struct {
	config config
	logger *slog.Logger
	db     *pgxpool.Pool
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second))

	eventdefinitionService := eventdefinition.NewService(repo.New(app.db))
	eventdefinitionHandler := eventdefinition.NewHanlder(eventdefinitionService)

	r.Get("/event-definitions", http.HandlerFunc(eventdefinitionHandler.GetAllEventDefinition))
	r.Get("/event-definitions/{technical_name}", http.HandlerFunc(eventdefinitionHandler.GetEventDefinitionByTechnicalName))
	r.Post("/event-definitions", http.HandlerFunc(eventdefinitionHandler.CreateEventDefintion))

	return r
}

func (app *application) run(h http.Handler) error {
	server := &http.Server{
		Addr:    app.config.port,
		Handler: h,
	}

	log.Printf("Server started run at port %s", server.Addr)
	return server.ListenAndServe()
}

type config struct {
	port string
	db   dbConfig
}

type dbConfig struct {
	dsn string
}
