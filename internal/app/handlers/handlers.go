// Package handlers implements HTTP request handlers and HTML template rendering.
package handlers

import (
	"fmt"
	"html"
	"net/http"
	"time"

	"github.com/CloudyKit/jet/v6"

	"github.com/webkimru/go-web-starter/internal/app/config"
	"github.com/webkimru/go-web-starter/internal/app/models"
	"github.com/webkimru/go-web-starter/pkg/logger"
)

// Service defines the business-logic contract required by HTTP handlers.
type Service interface {
	// Project-specific domain methods will be declared here.
}

// Handlers holds shared dependencies for HTTP route handlers.
type Handlers struct {
	views   *jet.Set
	service Service
	cfg     *config.Config
	l       *logger.Log
}

// New creates a Handlers instance with its required dependencies.
func New(views *jet.Set, service Service, cfg *config.Config, l *logger.Log) *Handlers {
	return &Handlers{
		views:   views,
		service: service,
		cfg:     cfg,
		l:       l,
	}
}

func (h *Handlers) HomeHTML(w http.ResponseWriter, r *http.Request) {
	vars := make(jet.VarMap)
	vars.Set("now", time.Now())

	if err := h.RenderPage(w, r, "home", vars, nil); err != nil {
		h.printTemplateError(w, err)
	}
}

func (h *Handlers) BlankHTML(w http.ResponseWriter, r *http.Request) {
	if err := h.RenderPage(w, r, "blank", nil, nil); err != nil {
		h.printTemplateError(w, err)
	}
}

// RenderPage loads a Jet template by name, injects shared template data, and writes the HTML response.
func (h *Handlers) RenderPage(w http.ResponseWriter, r *http.Request, templateName string, variables any, data any) error {
	vars, ok := variables.(jet.VarMap)
	if !ok || vars == nil {
		vars = make(jet.VarMap)
	}

	td, _ := data.(models.HTMLTemplateData)
	td = h.DefaultData(td, r, w)

	// OSFileSystemLoader is rooted at cfg.Views.Dir ("./views"),
	// so templates are resolved relative to that directory without a "views/" prefix.
	t, err := h.views.GetTemplate(templateName + ".jet")
	if err != nil {
		h.l.Errorf("handlers - RenderPage - GetTemplate(%s): %v", templateName, err)
		return fmt.Errorf("handlers - RenderPage - GetTemplate(%s): %w", templateName, err)
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err = t.Execute(w, vars, td); err != nil {
		h.l.Errorf("handlers - RenderPage - Execute(%s): %v", templateName, err)
		return fmt.Errorf("handlers - RenderPage - Execute(%s): %w", templateName, err)
	}

	return nil
}

// DefaultData populates fields common to all pages (such as app configuration).
// Request and response writer are kept in the signature to support session/flash data in derived projects.
func (h *Handlers) DefaultData(td models.HTMLTemplateData, _ *http.Request, _ http.ResponseWriter) models.HTMLTemplateData {
	td.AppCfg = h.cfg
	return td
}

func (h *Handlers) printTemplateError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(http.StatusInternalServerError)
	_, _ = fmt.Fprintf(w, "<small><span class='text-danger'>Error executing template: %s</span></small>", html.EscapeString(err.Error()))
}
