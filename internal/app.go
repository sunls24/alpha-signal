package internal

import (
	"alpha-signal/config"
	"alpha-signal/internal/api"
	"alpha-signal/internal/database"
	"alpha-signal/internal/route"
	"alpha-signal/internal/store"
	"alpha-signal/web"
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/sunls24/gox/openai"
	"github.com/sunls24/gox/server"
)

type App struct{}

const initTimeout = 10 * time.Second

func NewApp() App {
	return App{}
}

func (app App) Run() error {
	cfg := config.MustNew()

	ctx, cancel := context.WithTimeout(context.Background(), initTimeout)
	defer cancel()

	databaseURL := cfg.Database.URL()
	if err := database.Migrate(ctx, databaseURL); err != nil {
		return fmt.Errorf("migrate database: %w", err)
	}
	pool := database.NewPool(ctx, databaseURL)
	defer pool.Close()
	queries := store.New(pool)

	oai := openai.New(cfg.OpenAI.BaseURL, cfg.OpenAI.APIKey)
	return server.Start(fmt.Sprintf("%s:%s", cfg.Host, cfg.Port), func(srv *server.Server) {
		srv.Echo.Logger = slog.Default()
		api.RegisterContext(srv, cfg, queries, oai)
		srv.Echo.StaticFS("/", echo.MustSubFS(web.FS, "dist"))
		route.Register(srv.Echo)
	})
}
