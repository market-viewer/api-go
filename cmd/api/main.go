package main

import (
	"log/slog"

	"github.com/joho/godotenv"
	"github.com/market-viewer/api-go/internal/config"
)

func main() {
	// load the .env file to environament
	_ = godotenv.Load()

	cfg, err := config.Load()

	if err != nil {
		panic(err)
	}

	logger := config.NewLogger()
	slog.SetDefault(logger)

}
