package sqlite

import (
	"context"
	"fmt"

	"github.com/webkimru/go-arvision/internal/app/models"
)

// CreateOrder inserts a new user inquiry into T_orders.
func (r *Repository) CreateOrder(ctx context.Context, in models.OrderInput) error {
	const query = `
		INSERT INTO T_orders (topic, name, phone, email, message, ip)
		VALUES (?, ?, ?, ?, ?, ?)`

	if _, err := r.db.ExecContext(ctx, query, in.Topic, in.Name, in.Phone, in.Email, in.Message, in.IP); err != nil {
		return fmt.Errorf("sqlite - CreateOrder - ExecContext: %w", err)
	}

	return nil
}
