// Package models defines domain structures and view models for ARvision portfolio pages.
package models

// YearGroup represents a portfolio year section on the home page (e.g., 2017, 2016).
type YearGroup struct {
	ID    int
	Year  string
	Works []WorkCard
}

// WorkCard represents a portfolio thumbnail item displayed in the year grid.
type WorkCard struct {
	ID         int
	IDCat      int
	Name       string
	SeoPath    string
	Year       string
	CoverImage string
}

// WorkDetail holds full project information and screenshots for a single portfolio work.
type WorkDetail struct {
	ID          int
	IDCat       int
	MetaTitle   string
	MetaDescr   string
	H1          string
	Name        string
	Anons       string
	Descr       string
	SeoPath     string
	XPath       string
	Year        string
	Canonical   string
	Screenshots []MediaItem
}

// MediaItem represents a single screenshot attached to a portfolio work.
type MediaItem struct {
	Img string
	Pos int
}

// PageContent represents static/CMS page metadata and HTML body from T_derevo.
type PageContent struct {
	ID        int
	MetaTitle string
	MetaDescr string
	H1        string
	Name      string
	Descr     string
}

// OrderInput holds validated user input submitted via the "Ask a question" form.
type OrderInput struct {
	Topic   string
	Name    string
	Phone   string
	Email   string
	Message string
	IP      string
}
