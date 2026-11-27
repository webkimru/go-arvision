package app

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/webkimru/go-web-starter/internal/app/handlers"
	"github.com/webkimru/go-web-starter/internal/app/middleware"
	"github.com/webkimru/go-web-starter/pkg/logger"
)

// Routes configures the HTTP router, middlewares, and endpoint mappings.
type Routes struct {
	handlers  *handlers.Handlers
	staticDir string
	l         *logger.Log
}

// NewRoutes initializes a Routes builder with its required handlers and static assets directory.
func NewRoutes(handlers *handlers.Handlers, staticDir string, l *logger.Log) *Routes {
	return &Routes{
		handlers:  handlers,
		staticDir: staticDir,
		l:         l,
	}
}

// Routes builds and returns the configured chi HTTP handler.
func (r *Routes) Routes() http.Handler {
	mux := chi.NewRouter()

	// Trust X-Forwarded-For only from the local reverse proxy (Caddy) to prevent IP spoofing.
	// Handlers can retrieve the resolved client IP via: ip := chimw.GetClientIP(r.Context())
	mux.Use(chimw.ClientIPFromXFF("127.0.0.1/32", "::1/128"))
	mux.Use(chimw.Recoverer)
	mux.Use(middleware.MethodOverride(r.l))

	mux.Get("/", r.handlers.HomeHTML)
	mux.Get("/blank", r.handlers.BlankHTML)

	// Serve static assets directly for local development; in production Caddy intercepts /static/* first.
	fileServer := http.StripPrefix("/static/", http.FileServer(http.Dir(r.staticDir)))
	mux.Handle("/static/*", fileServer)

	return mux
}
