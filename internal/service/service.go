// Package service implements application business logic and orchestrates data access.
package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/webkimru/go-arvision/internal/app/models"
)

// ErrValidation indicates invalid user-submitted form fields.
var ErrValidation = errors.New("validation failed")

// Store defines the persistence contract implemented by repository packages.
type Store interface {
	ListYears(ctx context.Context) ([]models.YearGroup, error)
	ListActiveWorksWithCovers(ctx context.Context) ([]models.WorkCard, error)
	GetWorkBySlug(ctx context.Context, year, slug string) (*models.WorkDetail, error)
	GetWorkByXPath(ctx context.Context, xpath string) (*models.WorkDetail, error)
	GetPageByID(ctx context.Context, id int) (*models.PageContent, error)
	CreateOrder(ctx context.Context, in models.OrderInput) error
}

// Service encapsulates business logic decoupled from HTTP handlers and storage details.
type Service struct {
	store Store
}

// New creates a Service instance backed by the provided Store implementation.
func New(store Store) *Service {
	return &Service{store: store}
}

// GetPortfolioByYears returns active years populated with their published portfolio works.
func (s *Service) GetPortfolioByYears(ctx context.Context) ([]models.YearGroup, error) {
	years, err := s.store.ListYears(ctx)
	if err != nil {
		return nil, fmt.Errorf("service - GetPortfolioByYears - ListYears: %w", err)
	}

	works, err := s.store.ListActiveWorksWithCovers(ctx)
	if err != nil {
		return nil, fmt.Errorf("service - GetPortfolioByYears - ListActiveWorksWithCovers: %w", err)
	}

	yearByID := make(map[int]string, len(years))
	worksByCat := make(map[int][]models.WorkCard, len(years))
	for _, y := range years {
		yearByID[y.ID] = y.Year
	}

	for _, w := range works {
		w.Year = yearByID[w.IDCat]
		if w.Year == "" {
			continue
		}
		worksByCat[w.IDCat] = append(worksByCat[w.IDCat], w)
	}

	var result []models.YearGroup
	for _, y := range years {
		y.Works = worksByCat[y.ID]
		if len(y.Works) > 0 {
			result = append(result, y)
		}
	}

	return result, nil
}

// GetWorkBySlug returns full details for a work by year and slug.
func (s *Service) GetWorkBySlug(ctx context.Context, year, slug string) (*models.WorkDetail, error) {
	work, err := s.store.GetWorkBySlug(ctx, year, slug)
	if err != nil {
		return nil, err
	}
	work.Canonical = fmt.Sprintf("https://arvision.ru/%s/%s", work.Year, work.SeoPath)
	return work, nil
}

// GetWorkByXPath returns full details for a work by its short URL code.
func (s *Service) GetWorkByXPath(ctx context.Context, xpath string) (*models.WorkDetail, error) {
	work, err := s.store.GetWorkByXPath(ctx, xpath)
	if err != nil {
		return nil, err
	}
	if work.Year != "" && work.SeoPath != "" {
		work.Canonical = fmt.Sprintf("https://arvision.ru/%s/%s", work.Year, work.SeoPath)
	}
	return work, nil
}

// GetAboutPage loads the "About author" page record (ID = 20 in T_derevo).
func (s *Service) GetAboutPage(ctx context.Context) (*models.PageContent, error) {
	return s.store.GetPageByID(ctx, 20)
}

// SubmitOrder validates and stores a user question/order submission.
func (s *Service) SubmitOrder(ctx context.Context, in models.OrderInput) error {
	in.Name = strings.TrimSpace(in.Name)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Email = strings.TrimSpace(in.Email)
	in.Message = strings.TrimSpace(in.Message)
	if in.Topic == "" {
		in.Topic = "Заявка"
	}

	if in.Name == "" || in.Phone == "" {
		return fmt.Errorf("%w: имя и телефон обязательны", ErrValidation)
	}

	if err := s.store.CreateOrder(ctx, in); err != nil {
		return fmt.Errorf("service - SubmitOrder - CreateOrder: %w", err)
	}

	return nil
}
