package main

import (
	"context"
	"log"
	"log/slog"
	"os"

	"github.com/TaichKarna/Relay/internal/db"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := config{
		port: ":8080",
		db:   dbConfig{dsn: os.Getenv("DATABASE_URL")},
	}

	// logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	db, dbErr := db.ConnectDB(ctx)

	if dbErr != nil {
		log.Printf("Error connecting to database: %v\n", dbErr)
		os.Exit(1)
	}

	log.Printf("Connected to Database Succesfully")

	defer db.Close()

	app := Application{
		config: cfg,
		db:     db,
		logger: logger,
	}

	if err := app.run(app.mount()); err != nil {
		slog.Error("Server failed to run %s", err)
		os.Exit(1)
	}
}
