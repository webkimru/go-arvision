package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/webkimru/go-arvision/internal/app/models"
)

// GetPageByID loads a content page from T_derevo by primary key.
func (r *Repository) GetPageByID(ctx context.Context, id int) (*models.PageContent, error) {
	const query = `
		SELECT
			id,
			COALESCE(meta_title, ''),
			COALESCE(meta_descr, ''),
			COALESCE(h1, ''),
			COALESCE(name, ''),
			COALESCE(descr, '')
		FROM T_derevo
		WHERE id = ?
		LIMIT 1`

	var p models.PageContent
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&p.ID, &p.MetaTitle, &p.MetaDescr, &p.H1, &p.Name, &p.Descr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite - GetPageByID - Scan: %w", err)
	}

	return &p, nil
}
