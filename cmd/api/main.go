package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/apperr"
	"github.com/market-viewer/api-go/internal/config"
	"github.com/market-viewer/api-go/internal/server"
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

	// create context for server
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := pgxpool.New(ctx, cfg.DB.ConnString())
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		panic(err)
	}
	slog.Info("Connected to database")

	e := echo.New()

	// add error handler
	e.HTTPErrorHandler = server.NewErrorHandler(cfg.ShowErrorTrace)

	e.GET("/ping", func(c *echo.Context) error {
		return apperr.BadRequest("what are you trying bro") // returns 400
		// return fmt.Errorf("some internal error") // returns 500
	})

	//server with in-flight requests to finish on shutdown
	server := echo.StartConfig{
		Address:    cfg.Address,
		HideBanner: true,
	}

	if err := server.Start(ctx, e); err != nil {
		panic(err)
	}

}
