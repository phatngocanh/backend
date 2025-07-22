package repositoryimplement

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/pna/management-app-backend/internal/database"
	"github.com/pna/management-app-backend/internal/domain/entity"
	"github.com/pna/management-app-backend/internal/repository"
)

type InventoryHistoryRepository struct {
	db *sqlx.DB
}

func NewInventoryHistoryRepository(db database.Db) repository.InventoryHistoryRepository {
	return &InventoryHistoryRepository{db: db}
}

func (repo *InventoryHistoryRepository) GetAllByProductIDQuery(ctx context.Context, productID int, tx *sqlx.Tx) ([]entity.InventoryHistory, error) {
	var inventoryHistories []entity.InventoryHistory
	query := "SELECT * FROM inventory_histories WHERE product_id = ? ORDER BY imported_at DESC"
	var err error

	if tx != nil {
		err = tx.SelectContext(ctx, &inventoryHistories, query, productID)
	} else {
		err = repo.db.SelectContext(ctx, &inventoryHistories, query, productID)
	}

	if err != nil {
		return nil, err
	}

	if inventoryHistories == nil {
		return []entity.InventoryHistory{}, nil
	}

	return inventoryHistories, nil
}

func (repo *InventoryHistoryRepository) CreateCommand(ctx context.Context, inventoryHistory *entity.InventoryHistory, tx *sqlx.Tx) error {
	insertQuery := `INSERT INTO inventory_histories(product_id, quantity, final_quantity, importer_name, imported_at, note, reference_id) VALUES (:product_id, :quantity, :final_quantity, :importer_name, :imported_at, :note, :reference_id)`

	var result sql.Result
	var err error

	if tx != nil {
		result, err = tx.NamedExecContext(ctx, insertQuery, inventoryHistory)
	} else {
		result, err = repo.db.NamedExecContext(ctx, insertQuery, inventoryHistory)
	}

	if err != nil {
		return err
	}

	// Get the last inserted ID
	lastID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	// Set the ID to the inventory history entity
	inventoryHistory.ID = int(lastID)
	return nil
}

func (repo *InventoryHistoryRepository) GetAllWithFiltersQuery(ctx context.Context, fromDate *time.Time, toDate *time.Time, searchTerm string, tx *sqlx.Tx) ([]entity.InventoryHistoryWithProduct, error) {
	var inventoryHistories []entity.InventoryHistoryWithProduct
	query := "SELECT ih.*, p.name as product_name, p.code as product_code, u.name as product_unit_name FROM inventory_histories ih LEFT JOIN products p ON ih.product_id = p.id LEFT JOIN units_of_measure u ON p.unit_id = u.id WHERE 1=1"
	var err error
	var args []interface{}

	// Add date range filter
	if fromDate != nil {
		// Set fromDate to start of day (00:00:00)
		startOfDay := time.Date(fromDate.Year(), fromDate.Month(), fromDate.Day(), 0, 0, 0, 0, fromDate.Location())
		query += " AND imported_at >= ?"
		args = append(args, startOfDay)
	}

	if toDate != nil {
		// Set toDate to end of day (23:59:59.999999999)
		endOfDay := time.Date(toDate.Year(), toDate.Month(), toDate.Day(), 23, 59, 59, 999999999, toDate.Location())
		query += " AND imported_at <= ?"
		args = append(args, endOfDay)
	}

	if searchTerm != "" {
		searchTerm = strings.TrimSpace(searchTerm)
		if searchTerm != "" {
			// Split search term into words and create LIKE condition for each word
			words := strings.Fields(searchTerm)
			var likeConditions []string
			for _, word := range words {
				likeConditions = append(likeConditions, "p.name LIKE ? OR p.code LIKE ?")
				args = append(args, "%"+word+"%", "%"+word+"%")
			}
			if len(likeConditions) > 0 {
				query += " AND (" + strings.Join(likeConditions, " AND ") + ")"
			}
		}
	}

	query += " ORDER BY imported_at DESC"

	if tx != nil {
		err = tx.SelectContext(ctx, &inventoryHistories, query, args...)
	} else {
		err = repo.db.SelectContext(ctx, &inventoryHistories, query, args...)
	}

	if err != nil {
		return nil, err
	}

	return inventoryHistories, nil
}
