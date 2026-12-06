package main

import (
	"log"
	"log/slog"
	"net/http"
	"time"

	"github.com/TaichKarna/Relay/internal/eventdefinition"
	"github.com/TaichKarna/Relay/internal/events"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Application struct {
	config config
	logger *slog.Logger
	db     *pgxpool.Pool
}

func (app *Application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second))

	r.Mount("/event-definitions", eventdefinition.NewRouter(app.db))
	r.Mount("/events", events.NewRouter(app.db))

	return r
}

func (app *Application) run(h http.Handler) error {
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
