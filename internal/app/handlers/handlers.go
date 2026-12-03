// Package handlers implements HTTP request handlers and Jet HTML template rendering.
package handlers

import (
	"bytes"
	"errors"
	"net/http"

	"github.com/CloudyKit/jet/v6"
	"github.com/go-chi/chi/v5"

	"github.com/webkimru/go-arvision/internal/app/config"
	"github.com/webkimru/go-arvision/internal/app/models"
	"github.com/webkimru/go-arvision/internal/app/repository/sqlite"
	"github.com/webkimru/go-arvision/internal/service"
	"github.com/webkimru/go-arvision/pkg/logger"
)

// Handlers groups HTTP endpoints and shared rendering dependencies.
type Handlers struct {
	views   *jet.Set
	service *service.Service
	cfg     *config.Config
	log     logger.Logger
}

// New creates a Handlers instance.
func New(views *jet.Set, svc *service.Service, cfg *config.Config, log logger.Logger) *Handlers {
	return &Handlers{
		views:   views,
		service: svc,
		cfg:     cfg,
		log:     log,
	}
}

func (h *Handlers) render(w http.ResponseWriter, status int, tmplName string, td models.HTMLTemplateData) {
	tmpl, err := h.views.GetTemplate(tmplName)
	if err != nil {
		h.log.Errorf("handlers - render - GetTemplate(%s): %v", tmplName, err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, nil, td); err != nil {
		h.log.Errorf("handlers - render - Execute(%s): %v", tmplName, err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

// HomeHTML renders the main page with works grouped by years (/).
func (h *Handlers) HomeHTML(w http.ResponseWriter, r *http.Request) {
	years, err := h.service.GetPortfolioByYears(r.Context())
	if err != nil {
		h.log.Errorf("handlers - HomeHTML - GetPortfolioByYears: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	h.render(w, http.StatusOK, "home.jet", models.HTMLTemplateData{
		Title:         "ARVision — Портфолио веб-разработки, дизайна и e-commerce (2000–2017) | Алексей Якимчук",
		Description:   "Архивное портфолио Алексея Якимчука: более 100 созданных сайтов, интернет-магазинов, порталов для @Mail.Ru, SEO-продвижение и разработка самописных CMS (2000–2017).",
		Canonical:     "https://arvision.ru",
		OGType:        "website",
		OGTitle:       "ARVision — Портфолио веб-разработки и e-commerce (2000–2017)",
		OGDescription: "Более 100 реализованных веб-проектов, интернет-магазинов, систем управления сайтами и кейсов по оптимизации и SEO от Алексея Якимчука.",
		OGImage:       "https://arvision.ru/i/arvision.png",
		JSONLD: `{
		"@context": "https://schema.org",
		"@type": "WebSite",
		"name": "ARVision",
		"alternateName": "Портфолио Алексея Якимчука (2000–2017)",
		"url": "https://arvision.ru",
		"author": {
			"@type": "Person",
			"name": "Алексей Якимчук",
			"url": "https://webkim.ru",
			"sameAs": [
				"https://webkim.ru",
				"https://lost1.ru",
				"https://github.com/webkimru"
			]
	}
}`,
		Data: years,
	})
}

// AboutHTML renders the author biography and achievements page (/about).
// Note: static content is currently rendered directly in views/about.jet;
// h.service.GetAboutPage(r.Context()) remains available in service/repository
// if dynamic CMS page loading from T_derevo is needed later.
func (h *Handlers) AboutHTML(w http.ResponseWriter, _ *http.Request) {
	h.render(w, http.StatusOK, "about.jet", models.HTMLTemplateData{
		Title:         "Об авторе — Алексей Якимчук | Разработчик ARVision",
		Description:   "Об авторе портфолио ARVision: Алексей Якимчук — веб-разработчик, руководитель интернет-направлений, выпускник МГТУ им. Н. Э. Баумана. Опыт в веб-разработке, e-commerce и SEO с 2000 года.",
		Canonical:     "https://arvision.ru/about",
		OGType:        "profile",
		OGTitle:       "Об авторе — Алексей Якимчук | ARVision",
		OGDescription: "Веб-разработчик и руководитель e-commerce проектов (2000–2017), создатель портала lost1.ru и более 100 коммерческих сайтов.",
		JSONLD: `{
		"@context": "https://schema.org",
		"@type": "ProfilePage",
		"mainEntity": {
		"@type": "Person",
			"name": "Алексей Якимчук",
			"alternateName": ["WebKim", "Mr.Kim"],
			"jobTitle": "Веб-разработчик, руководитель интернет-проектов",
			"alumniOf": {
				"@type": "CollegeOrUniversity",
				"name": "МГТУ им. Н. Э. Баумана"
			},
			"url": "https://webkim.ru",
			"sameAs": [
				"https://webkim.ru",
				"https://arvision.ru",
				"https://github.com/webkimru",
				"https://lost1.ru"
			]
		}
	}`,
	})
}

// ContactsHTML renders the contacts page (/contacts).
func (h *Handlers) ContactsHTML(w http.ResponseWriter, _ *http.Request) {
	h.render(w, http.StatusOK, "contacts.jet", models.HTMLTemplateData{
		Title:       "Контакты — Алексей Якимчук | Разработчик ARVision",
		Description: "Контактная информация веб-разработчика Алексея Якимчука: телефон, электронная почта и форма обратной связи.",
		Canonical:   "https://arvision.ru/contacts",
	})
}

// PortfolioYearHTML redirects /portfolio/{year} to the corresponding year anchor on the home page (/#y{year}).
func (h *Handlers) PortfolioYearHTML(w http.ResponseWriter, r *http.Request) {
	year := chi.URLParam(r, "year")

	years, err := h.service.GetPortfolioByYears(r.Context())
	if err != nil {
		h.log.Errorf("handlers - PortfolioYearHTML - GetPortfolioByYears: %v", err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	for _, y := range years {
		if y.Year == year {
			http.Redirect(w, r, "/#y"+year, http.StatusMovedPermanently)
			return
		}
	}

	h.NotFoundHTML(w, r)
}

// WorkHTML renders a single project page (/portfolio/{year}/{slug}).
func (h *Handlers) WorkHTML(w http.ResponseWriter, r *http.Request) {
	year := chi.URLParam(r, "year")
	slug := chi.URLParam(r, "slug")

	work, err := h.service.GetWorkBySlug(r.Context(), year, slug)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			h.NotFoundHTML(w, r)
			return
		}
		h.log.Errorf("handlers - WorkHTML - GetWorkBySlug(%s, %s): %v", year, slug, err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	canonical := "https://arvision.ru/portfolio/" + work.Year + "/" + work.SeoPath
	var ogImage string
	if len(work.Screenshots) > 0 && work.Screenshots[0].Img != "" {
		ogImage = "https://arvision.ru/i/f/projects/big/" + work.Screenshots[0].Img
	}

	h.render(w, http.StatusOK, "work.jet", models.HTMLTemplateData{
		Title:       work.Name + " (" + work.Year + ") — Портфолио ARVision | Алексей Якимчук",
		Description: work.Name + " — проект из портфолио веб-разработчика Алексея Якимчука (" + work.Year + " год).",
		Canonical:   canonical,
		OGType:      "article",
		OGImage:     ogImage,
		Data:        work,
	})
}

// ShortWorkHTML renders a project by its short code (/x/{xpath}).
func (h *Handlers) ShortWorkHTML(w http.ResponseWriter, r *http.Request) {
	xpath := chi.URLParam(r, "xpath")

	work, err := h.service.GetWorkByXPath(r.Context(), xpath)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			h.NotFoundHTML(w, r)
			return
		}
		h.log.Errorf("handlers - ShortWorkHTML - GetWorkByXPath(%s): %v", xpath, err)
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	canonical := "https://arvision.ru/portfolio/" + work.Year + "/" + work.SeoPath
	var ogImage string
	if len(work.Screenshots) > 0 && work.Screenshots[0].Img != "" {
		ogImage = "https://arvision.ru/i/f/projects/big/" + work.Screenshots[0].Img
	}

	h.render(w, http.StatusOK, "work.jet", models.HTMLTemplateData{
		Title:       work.Name + " (" + work.Year + ") — Портфолио ARVision | Алексей Якимчук",
		Description: work.Name + " — проект из портфолио веб-разработчика Алексея Якимчука (" + work.Year + " год).",
		Canonical:   canonical,
		OGType:      "article",
		OGImage:     ogImage,
		Data:        work,
	})
}

// NotFoundHTML renders a clean 404 page.
func (h *Handlers) NotFoundHTML(w http.ResponseWriter, _ *http.Request) {
	h.render(w, http.StatusNotFound, "404.jet", models.HTMLTemplateData{
		Title:  "Страница не найдена (404) — ARVision",
		Robots: "noindex, nofollow",
	})
}
