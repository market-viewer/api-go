package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/labstack/echo/v5"
	"github.com/market-viewer/api-go/internal/auth"
	"github.com/market-viewer/api-go/internal/config"
	"github.com/market-viewer/api-go/internal/crypt"
	"github.com/market-viewer/api-go/internal/db"
	"github.com/market-viewer/api-go/internal/device"
	"github.com/market-viewer/api-go/internal/provider"
	"github.com/market-viewer/api-go/internal/rest"
	"github.com/market-viewer/api-go/internal/screen"
	"github.com/market-viewer/api-go/internal/screen/kind"
	"github.com/market-viewer/api-go/internal/user"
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

	//queries and concrete handlers
	q := db.New(pool)

	client := &http.Client{Timeout: 20 * time.Second}

	//encryption functions
	crypt, err := crypt.New(cfg.EncryptKey)
	if err != nil {
		panic(err)
	}

	//third party providers
	coinGecko := provider.NewCoinGecko(client)
	twelveData := provider.NewTwelveData(client)
	gemini := provider.NewGemini(client)

	kinds := kind.New(twelveData, coinGecko)

	// create services
	authS := auth.NewService(q, pool, cfg.JWT)
	deviceS := device.NewService(q)
	screenS := screen.NewService(q, pool, kinds)
	userS := user.NewService(q, map[db.ApiKeyProvider]user.KeyValidator{
		db.ApiKeyProviderCoingecko:  coinGecko,
		db.ApiKeyProviderTwelveData: twelveData,
		db.ApiKeyProviderGemini:     gemini,
	},
		crypt)

	// create the server with all the dependencies
	e := rest.New(cfg, logger, rest.Deps{
		AuthMW:  authS.Middleware(),
		AuthH:   auth.NewHandler(authS),
		DeviceH: device.NewHandler(deviceS),
		ScreenH: screen.NewHandler(screenS),
		UserH:   user.NewHandler(userS),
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
