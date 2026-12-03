package models

// HTMLTemplateData holds common metadata and page-specific payload passed into Jet templates.
type HTMLTemplateData struct {
	Title         string
	Description   string
	Canonical     string
	Robots        string // defaults to "index, follow" in base.jet if empty
	OGType        string // defaults to "website" in base.jet if empty
	OGTitle       string // falls back to Title if empty
	OGDescription string // falls back to Description if empty
	OGImage       string // defaults to "https://arvision.ru" in base.jet if empty
	JSONLD        string // raw JSON-LD payload for <script type="application/ld+json">
	Error         string
	Success       string
	Data          any
}
