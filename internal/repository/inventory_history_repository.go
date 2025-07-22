package repository

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/pna/management-app-backend/internal/domain/entity"
)

type InventoryHistoryRepository interface {
	GetAllByProductIDQuery(ctx context.Context, productID int, tx *sqlx.Tx) ([]entity.InventoryHistory, error)
	CreateCommand(ctx context.Context, inventoryHistory *entity.InventoryHistory, tx *sqlx.Tx) error
	GetAllWithFiltersQuery(ctx context.Context, fromDate *time.Time, toDate *time.Time, searchTerm string, tx *sqlx.Tx) ([]entity.InventoryHistoryWithProduct, error)
}
