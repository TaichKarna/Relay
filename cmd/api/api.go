package main

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type application struct {
	config config
	// logger
	// db drvier
}

func (app *application) mount() http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.ClientIPFromRemoteAddr)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(middleware.Timeout(60 * time.Second))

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
