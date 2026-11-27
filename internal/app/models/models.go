// Package models defines domain structures and view models shared across the application.
package models

import "github.com/webkimru/go-web-starter/internal/app/config"

// HTMLTemplateData holds common context data injected into every rendered HTML template.
type HTMLTemplateData struct {
	AppCfg          *config.Config
	IsAuthenticated bool
	Flash           string
	Warning         string
	Error           string
}
