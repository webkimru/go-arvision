package app

import (
	"net/http"
	"os"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	"github.com/webkimru/go-arvision/internal/app/handlers"
	"github.com/webkimru/go-arvision/internal/app/middleware"
	"github.com/webkimru/go-arvision/pkg/logger"
)

// Routes configures HTTP routing and middleware.
type Routes struct {
	handlers  *handlers.Handlers
	staticDir string
	log       *logger.Log
}

// NewRoutes creates a Routes instance.
func NewRoutes(h *handlers.Handlers, staticDir string, l *logger.Log) *Routes {
	return &Routes{
		handlers:  h,
		staticDir: staticDir,
		log:       l,
	}
}

// Routes builds and returns the configured chi.Mux router.
func (r *Routes) Routes() http.Handler {
	const honeypotSuccessMsg = "Спасибо! Ваше сообщение принято. Я свяжусь с вами в ближайшее время."

	mux := chi.NewRouter()

	mux.Use(chimw.Recoverer)
	mux.Use(middleware.MethodOverride(r.log))

	// Application pages
	mux.Get("/", r.handlers.HomeHTML)
	mux.Get("/about", r.handlers.AboutHTML)
	mux.Get("/contacts", r.handlers.ContactsHTML)
	mux.Get("/order", r.handlers.OrderHTML)
	// Inquiry form: silently drop spam via hidden "website" honeypot field,
	// then dispatch to AJAX or standard HTML handler.
	mux.With(middleware.Honeypot("website", honeypotSuccessMsg)).
		Post("/order", func(w http.ResponseWriter, req *http.Request) {
			if middleware.IsAJAX(req) {
				r.handlers.OrderAJAXPost(w, req)
				return
			}
			r.handlers.OrderPost(w, req)
		})

	// Portfolio item pages & short links
	mux.Get("/portfolio/{year}", r.handlers.PortfolioYearHTML)
	mux.Get("/portfolio/{year}/{slug}", r.handlers.WorkHTML)
	mux.Get("/x/{xpath}", r.handlers.ShortWorkHTML)

	// Serve any existing static asset from staticDir (/i/*, /libs/*, /js/*, /v/*, /*.css),
	// otherwise render the custom 404 page.
	fileServer := http.FileServer(http.Dir(r.staticDir))
	mux.NotFound(func(w http.ResponseWriter, req *http.Request) {
		if r.staticFileExists(req.URL.Path) {
			fileServer.ServeHTTP(w, req)
			return
		}
		r.handlers.NotFoundHTML(w, req)
	})

	return mux
}

func (r *Routes) staticFileExists(urlPath string) bool {
	clean := filepath.Clean("/" + urlPath)
	fullPath := filepath.Join(r.staticDir, filepath.FromSlash(clean))

	info, err := os.Stat(fullPath)
	if err != nil {
		return false
	}
	if !info.IsDir() {
		return true
	}
	// Allow directory URLs only if they contain an index.html (e.g. /v/lavra-master/)
	indexInfo, err := os.Stat(filepath.Join(fullPath, "index.html"))
	return err == nil && !indexInfo.IsDir()
}
