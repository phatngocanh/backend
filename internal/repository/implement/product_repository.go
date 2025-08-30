package repositoryimplement

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/pna/management-app-backend/internal/database"
	"github.com/pna/management-app-backend/internal/domain/entity"
	"github.com/pna/management-app-backend/internal/repository"
	"github.com/pna/management-app-backend/internal/utils/error_utils"
)

type ProductRepository struct {
	db *sqlx.DB
}

func NewProductRepository(db database.Db) repository.ProductRepository {
	return &ProductRepository{db: db}
}

func (repo *ProductRepository) GetAllWithPaginationQuery(ctx context.Context, categoryFilter string, operationTypeFilter string, searchTerm string, lowStock bool, customerId int, page int, limit int, tx *sqlx.Tx) ([]entity.Product, int, error) {
	var products []entity.Product
	var totalCount int
	var query string
	var countQuery string
	var args []interface{}
	var conditions []string

	// Base query with JOIN for inventory info when lowStock is needed and BOM info
	baseQuery := "FROM products p LEFT JOIN product_boms pb ON p.id = pb.parent_product_id"
	if lowStock {
		baseQuery += " LEFT JOIN inventory i ON p.id = i.product_id"
	}
	if customerId != 0 {
		baseQuery += " JOIN customers_products cp ON p.id = cp.product_id AND cp.customer_id = ?"
		args = append(args, customerId)
	}

	// Build WHERE conditions dynamically
	if categoryFilter != "" {
		conditions = append(conditions, "p.category_id IN ("+categoryFilter+")")
	}

	if operationTypeFilter != "" {
		// Split comma-separated operation types
		operationTypes := strings.Split(operationTypeFilter, ",")
		if len(operationTypes) > 0 {
			// Create placeholders for IN query
			placeholders := make([]string, len(operationTypes))
			for i, opType := range operationTypes {
				placeholders[i] = "?"
				args = append(args, strings.TrimSpace(opType))
			}
			conditions = append(conditions, "p.operation_type IN ("+strings.Join(placeholders, ",")+")")
		}
	}

	// Add search condition using LIKE with multiple AND conditions for Vietnamese text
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
				conditions = append(conditions, "("+strings.Join(likeConditions, " AND ")+")")
			}
		}
	}

	// Add lowStock condition
	if lowStock {
		conditions = append(conditions, "p.operation_type = 'PURCHASE'")
		conditions = append(conditions, "(i.quantity <= p.min_quantity OR i.quantity IS NULL)")
	}

	// Build WHERE clause - ALWAYS include deleted_at IS NULL
	whereClause := " WHERE p.deleted_at IS NULL"
	for _, condition := range conditions {
		whereClause += " AND " + condition
	}

	// Count query - count distinct products
	countQuery = "SELECT COUNT(DISTINCT p.id) " + baseQuery + whereClause

	// Main query with pagination and simple sorting
	selectClause := "SELECT p.*, CASE WHEN pb.parent_product_id IS NOT NULL THEN 1 ELSE 0 END as has_bom"
	groupByClause := " GROUP BY p.id"
	if customerId != 0 {
		selectClause += ", cp.price as customer_price"
		groupByClause += ", cp.price"
	}
	query = selectClause + " " + baseQuery + whereClause + groupByClause + " ORDER BY p.id LIMIT ? OFFSET ?"
	queryArgs := append(args, limit, (page-1)*limit)

	// Execute count query
	if tx != nil {
		err := tx.GetContext(ctx, &totalCount, countQuery, args...)
		if err != nil {
			return nil, 0, err
		}
	} else {
		err := repo.db.GetContext(ctx, &totalCount, countQuery, args...)
		if err != nil {
			return nil, 0, err
		}
	}

	// Execute main query
	var err error
	if tx != nil {
		err = tx.SelectContext(ctx, &products, query, queryArgs...)
	} else {
		err = repo.db.SelectContext(ctx, &products, query, queryArgs...)
	}

	if err != nil {
		return nil, 0, err
	}

	if products == nil {
		return []entity.Product{}, totalCount, nil
	}

	return products, totalCount, nil
}

func (repo *ProductRepository) GetOneByIDQuery(ctx context.Context, id int, tx *sqlx.Tx) (*entity.Product, error) {
	var product entity.Product
	query := "SELECT p.*, CASE WHEN pb.parent_product_id IS NOT NULL THEN 1 ELSE 0 END as has_bom FROM products p LEFT JOIN product_boms pb ON p.id = pb.parent_product_id WHERE p.id = ? AND p.deleted_at IS NULL"
	var err error

	if tx != nil {
		err = tx.GetContext(ctx, &product, query, id)
	} else {
		err = repo.db.GetContext(ctx, &product, query, id)
	}

	if err != nil {
		if err.Error() == error_utils.SystemErrorMessage.SqlxNoRow {
			return nil, nil
		}
		return nil, err
	}

	return &product, nil
}

func (repo *ProductRepository) CreateCommand(ctx context.Context, product *entity.Product, tx *sqlx.Tx) error {
	// First insert without code (code will be generated after getting ID)
	insertQuery := `INSERT INTO products(code, name, cost, category_id, unit_id, description, operation_type, min_quantity) 
					VALUES ('TEMP', :name, :cost, :category_id, :unit_id, :description, :operation_type, :min_quantity)`

	var result sql.Result
	var err error

	if tx != nil {
		result, err = tx.NamedExecContext(ctx, insertQuery, product)
	} else {
		result, err = repo.db.NamedExecContext(ctx, insertQuery, product)
	}

	if err != nil {
		return err
	}

	// Get the inserted ID
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	product.ID = int(id)

	// Generate code based on ID (SP + 5-digit format)
	code := fmt.Sprintf("SP%05d", product.ID)
	product.Code = code

	// Update the record with the generated code
	updateCodeQuery := `UPDATE products SET code = ? WHERE id = ?`

	if tx != nil {
		_, err = tx.ExecContext(ctx, updateCodeQuery, code, product.ID)
	} else {
		_, err = repo.db.ExecContext(ctx, updateCodeQuery, code, product.ID)
	}

	return err
}

func (repo *ProductRepository) UpdateCommand(ctx context.Context, product *entity.Product, tx *sqlx.Tx) error {
	updateQuery := `UPDATE products SET name = :name, cost = :cost, category_id = :category_id, unit_id = :unit_id, description = :description, operation_type = :operation_type, min_quantity = :min_quantity WHERE id = :id`

	if tx != nil {
		_, err := tx.NamedExecContext(ctx, updateQuery, product)
		return err
	}
	_, err := repo.db.NamedExecContext(ctx, updateQuery, product)
	return err
}

func (repo *ProductRepository) SoftDeleteCommand(ctx context.Context, id int, tx *sqlx.Tx) error {
	deleteQuery := `UPDATE products SET deleted_at = current_timestamp() WHERE id = ?`

	if tx != nil {
		_, err := tx.ExecContext(ctx, deleteQuery, id)
		return err
	}
	_, err := repo.db.ExecContext(ctx, deleteQuery, id)
	return err
}

func (repo *ProductRepository) GetAllQuery(ctx context.Context, categoryFilter string, operationTypeFilter string, tx *sqlx.Tx) ([]entity.Product, error) {
	var products []entity.Product
	var query string
	var args []interface{}
	var conditions []string

	// Base query with JOIN for BOM info
	baseQuery := "FROM products p LEFT JOIN product_boms pb ON p.id = pb.parent_product_id"

	// Build WHERE conditions dynamically
	if categoryFilter != "" {
		conditions = append(conditions, "p.category_id IN ("+categoryFilter+")")
	}

	if operationTypeFilter != "" {
		// Split comma-separated operation types
		operationTypes := strings.Split(operationTypeFilter, ",")
		if len(operationTypes) > 0 {
			// Create placeholders for IN query
			placeholders := make([]string, len(operationTypes))
			for i, opType := range operationTypes {
				placeholders[i] = "?"
				args = append(args, strings.TrimSpace(opType))
			}
			conditions = append(conditions, "p.operation_type IN ("+strings.Join(placeholders, ",")+")")
		}
	}

	// Build WHERE clause - ALWAYS include deleted_at IS NULL
	whereClause := " WHERE p.deleted_at IS NULL"
	for _, condition := range conditions {
		whereClause += " AND " + condition
	}

	// Main query
	query = "SELECT p.*, CASE WHEN pb.parent_product_id IS NOT NULL THEN 1 ELSE 0 END as has_bom " + baseQuery + whereClause + " ORDER BY p.id"

	// Execute main query
	var err error
	if tx != nil {
		err = tx.SelectContext(ctx, &products, query, args...)
	} else {
		err = repo.db.SelectContext(ctx, &products, query, args...)
	}

	if err != nil {
		return nil, err
	}

	if products == nil {
		return []entity.Product{}, nil
	}

	return products, nil
}

func (repo *ProductRepository) GetOneByCodeQuery(ctx context.Context, code string, tx *sqlx.Tx) (*entity.Product, error) {
	var product entity.Product
	// get has bom status
	query := "SELECT p.*, CASE WHEN pb.parent_product_id IS NOT NULL THEN 1 ELSE 0 END as has_bom FROM products p LEFT JOIN product_boms pb ON p.id = pb.parent_product_id WHERE p.code = ? AND p.deleted_at IS NULL "
	var err error

	if tx != nil {
		err = tx.GetContext(ctx, &product, query, code)
	} else {
		err = repo.db.GetContext(ctx, &product, query, code)
	}

	if err != nil {
		if err.Error() == error_utils.SystemErrorMessage.SqlxNoRow {
			return nil, nil
		}
		return nil, err
	}
	return &product, nil
}
