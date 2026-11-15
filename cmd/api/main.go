package main

import (
	"log/slog"
	"os"
)

func main() {
	cfg := config{
		port: ":8080",
		db:   dbConfig{},
	}

	app := application{
		config: cfg,
	}

	// logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	if err := app.run(app.mount()); err != nil {
		slog.Error("Server failed to run %s", err)
		os.Exit(1)
	}
}
