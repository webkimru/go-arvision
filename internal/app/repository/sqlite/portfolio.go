package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/webkimru/go-arvision/internal/app/models"
)

// ListYears returns active portfolio year categories ordered newest first.
func (r *Repository) ListYears(ctx context.Context) ([]models.YearGroup, error) {
	const query = `
		SELECT id, COALESCE(name, '')
		FROM T_derevo
		WHERE idparent = 2 AND flag = '1'
		ORDER BY pos ASC, id DESC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("sqlite - ListYears - QueryContext: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var years []models.YearGroup
	for rows.Next() {
		var y models.YearGroup
		if err := rows.Scan(&y.ID, &y.Year); err != nil {
			return nil, fmt.Errorf("sqlite - ListYears - Scan: %w", err)
		}
		years = append(years, y)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sqlite - ListYears - rows.Err: %w", err)
	}

	return years, nil
}

// ListActiveWorksWithCovers returns all published works along with their cover image (pos = 50).
func (r *Repository) ListActiveWorksWithCovers(ctx context.Context) ([]models.WorkCard, error) {
	const query = `
		SELECT
			k.id,
			COALESCE(k.idcat, 0),
			COALESCE(k.name, ''),
			COALESCE(k.seopath, ''),
			COALESCE(f.img, '')
		FROM T_catalog AS k
		INNER JOIN T_media AS f
			ON f.idp = k.id AND f.path = 'catalog' AND f.pos = 50 AND f.flag = '1'
		WHERE k.flag = '1'
		ORDER BY k.pos ASC, k.id ASC`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("sqlite - ListActiveWorksWithCovers - QueryContext: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var works []models.WorkCard
	for rows.Next() {
		var w models.WorkCard
		if err := rows.Scan(&w.ID, &w.IDCat, &w.Name, &w.SeoPath, &w.CoverImage); err != nil {
			return nil, fmt.Errorf("sqlite - ListActiveWorksWithCovers - Scan: %w", err)
		}
		works = append(works, w)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sqlite - ListActiveWorksWithCovers - rows.Err: %w", err)
	}

	return works, nil
}

// GetWorkBySlug fetches a published portfolio work by its URL slug and year string.
func (r *Repository) GetWorkBySlug(ctx context.Context, year, slug string) (*models.WorkDetail, error) {
	const query = `
		SELECT
			k.id,
			COALESCE(k.idcat, 0),
			COALESCE(k.meta_title, ''),
			COALESCE(k.meta_descr, ''),
			COALESCE(k.h1, ''),
			COALESCE(k.name, ''),
			COALESCE(k.anons, ''),
			COALESCE(k.descr, ''),
			COALESCE(k.seopath, ''),
			COALESCE(k.xpath, ''),
			COALESCE(d.name, '')
		FROM T_catalog AS k
		LEFT JOIN T_derevo AS d ON d.id = k.idcat
		WHERE k.seopath = ? AND d.name = ? AND k.flag = '1'
		LIMIT 1`

	var item models.WorkDetail
	err := r.db.QueryRowContext(ctx, query, slug, year).Scan(
		&item.ID, &item.IDCat, &item.MetaTitle, &item.MetaDescr,
		&item.H1, &item.Name, &item.Anons, &item.Descr,
		&item.SeoPath, &item.XPath, &item.Year,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite - GetWorkBySlug - Scan: %w", err)
	}

	screenshots, err := r.listWorkMedia(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	item.Screenshots = screenshots

	return &item, nil
}

// GetWorkByXPath fetches a published portfolio work by its short code (e.g. /x/HjC45d2).
func (r *Repository) GetWorkByXPath(ctx context.Context, xpath string) (*models.WorkDetail, error) {
	const query = `
		SELECT
			k.id,
			COALESCE(k.idcat, 0),
			COALESCE(k.meta_title, ''),
			COALESCE(k.meta_descr, ''),
			COALESCE(k.h1, ''),
			COALESCE(k.name, ''),
			COALESCE(k.anons, ''),
			COALESCE(k.descr, ''),
			COALESCE(k.seopath, ''),
			COALESCE(k.xpath, ''),
			COALESCE(d.name, '')
		FROM T_catalog AS k
		LEFT JOIN T_derevo AS d ON d.id = k.idcat
		WHERE k.xpath = ? AND k.flag = '1'
		LIMIT 1`

	var item models.WorkDetail
	err := r.db.QueryRowContext(ctx, query, xpath).Scan(
		&item.ID, &item.IDCat, &item.MetaTitle, &item.MetaDescr,
		&item.H1, &item.Name, &item.Anons, &item.Descr,
		&item.SeoPath, &item.XPath, &item.Year,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite - GetWorkByXPath - Scan: %w", err)
	}

	screenshots, err := r.listWorkMedia(ctx, item.ID)
	if err != nil {
		return nil, err
	}
	item.Screenshots = screenshots

	return &item, nil
}

// listWorkMedia fetches full-size screenshots for a work ordered by pos.
// If a work has dedicated screenshots (pos < 50), only those are returned;
// otherwise, the cover image (pos = 50) is used as the full-size screenshot.
func (r *Repository) listWorkMedia(ctx context.Context, workID int) ([]models.MediaItem, error) {
	const query = `
		SELECT COALESCE(img, ''), COALESCE(pos, 0)
		FROM T_media
		WHERE idp = ? AND path IN ('catalog', 'projects') AND flag = '1'
		ORDER BY pos ASC, id ASC`

	rows, err := r.db.QueryContext(ctx, query, workID)
	if err != nil {
		return nil, fmt.Errorf("sqlite - listWorkMedia - QueryContext: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var detailShots []models.MediaItem
	var fallbackShots []models.MediaItem
	for rows.Next() {
		var m models.MediaItem
		if err := rows.Scan(&m.Img, &m.Pos); err != nil {
			return nil, fmt.Errorf("sqlite - listWorkMedia - Scan: %w", err)
		}
		if m.Pos < 50 {
			detailShots = append(detailShots, m)
		} else {
			fallbackShots = append(fallbackShots, m)
		}
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("sqlite - listWorkMedia - rows.Err: %w", err)
	}

	if len(detailShots) > 0 {
		return detailShots, nil
	}
	return fallbackShots, nil
}
