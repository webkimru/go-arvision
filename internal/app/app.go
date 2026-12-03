package app

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/CloudyKit/jet/v6"

	"github.com/webkimru/go-arvision/internal/app/config"
	"github.com/webkimru/go-arvision/internal/app/handlers"
	sqliterepo "github.com/webkimru/go-arvision/internal/app/repository/sqlite"
	"github.com/webkimru/go-arvision/internal/service"
	"github.com/webkimru/go-arvision/migrations"
	"github.com/webkimru/go-arvision/pkg/httpserver"
	"github.com/webkimru/go-arvision/pkg/logger"
	"github.com/webkimru/go-arvision/pkg/sqlite"
)

func Run(cfg *config.Config) {
	l, err := logger.NewZap(
		logger.SetLevel(cfg.Log.Level),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		_ = l.Sync()
	}()

	l.Infow("Starting configuration",
		"APP_LOG_LEVEL", cfg.Log.Level,
		"APP_HTTP_PORT", cfg.HTTP.Port,
		"APP_DB_PATH", cfg.SQLite.Path,
		"APP_VIEWS_DIR", cfg.Views.Dir,
		"APP_STATIC_DIR", cfg.Static.Dir,
	)

	// Fail fast on startup if the templates directory is missing or invalid,
	// since Jet's OSFileSystemLoader checks paths lazily on the first request.
	info, err := os.Stat(cfg.Views.Dir)
	if err != nil {
		l.Fatalf("app - Run - views directory not found (%s): %v", cfg.Views.Dir, err)
	}
	if !info.IsDir() {
		l.Fatalf("app - Run - views path is not a directory: %s", cfg.Views.Dir)
	}

	db, err := sqlite.New(cfg.SQLite.Path)
	if err != nil {
		l.Fatalf("app - Run - sqlite.New: %v", err)
	}
	defer func() {
		if err := db.Close(); err != nil {
			l.Errorf("app - Run - db.Close: %v", err)
		}
	}()
	if err := db.Migrate(migrations.FS, ".", l); err != nil {
		l.Fatalf("app - Run - db.Migrate: %v", err) // fatal startup error before serving traffic
	}

	loader := jet.NewOSFileSystemLoader(cfg.Views.Dir)

	var viewsOpts []jet.Option
	if cfg.Log.Level == "debug" {
		// Reload templates from disk on every request during local development
		// without restarting the server; in production they remain cached in memory.
		viewsOpts = append(viewsOpts, jet.InDevelopmentMode())
	}
	views := jet.NewSet(loader, viewsOpts...)

	repo := sqliterepo.New(db.DB)
	s := service.New(repo)
	h := handlers.New(views, s, cfg, l)
	r := NewRoutes(h, cfg.Static.Dir, l)

	l.Infof("Starting HTTP server on port %s", cfg.HTTP.Port)
	httpServer := httpserver.New(r.Routes(), httpserver.Port(cfg.HTTP.Port))

	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	select {
	case sig := <-interrupt:
		l.Infof("app - Run - signal: %s", sig.String())
	case err = <-httpServer.Notify():
		l.Errorf("app - Run - httpServer.Notify: %v", err)
	}

	if err = httpServer.Shutdown(); err != nil {
		l.Errorf("app - Run - httpServer.Shutdown: %v", err)
	}
}
