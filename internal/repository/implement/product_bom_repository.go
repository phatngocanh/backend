package repositoryimplement

import (
	"context"
	"database/sql"
	"strings"

	"github.com/jmoiron/sqlx"
	"github.com/pna/management-app-backend/internal/database"
	"github.com/pna/management-app-backend/internal/domain/entity"
	"github.com/pna/management-app-backend/internal/repository"
	"github.com/pna/management-app-backend/internal/utils/error_utils"
)

type ProductBomRepository struct {
	db *sqlx.DB
}

func NewProductBomRepository(db database.Db) repository.ProductBomRepository {
	return &ProductBomRepository{db: db}
}

func (repo *ProductBomRepository) GetAllQuery(ctx context.Context, tx *sqlx.Tx) ([]entity.ProductBom, error) {
	var boms []entity.ProductBom
	query := "SELECT * FROM product_boms ORDER BY id"
	var err error

	if tx != nil {
		err = tx.SelectContext(ctx, &boms, query)
	} else {
		err = repo.db.SelectContext(ctx, &boms, query)
	}

	if err != nil {
		return nil, err
	}

	if boms == nil {
		return []entity.ProductBom{}, nil
	}

	return boms, nil
}

func (repo *ProductBomRepository) GetAllWithPaginationQuery(ctx context.Context, searchTerm string, page int, limit int, tx *sqlx.Tx) ([]entity.ProductBom, int, error) {
	var boms []entity.ProductBom
	var totalCount int
	var countQuery string
	var args []interface{}
	var conditions []string

	// Base query with JOIN to get parent product information for search
	baseQuery := "FROM product_boms pb JOIN products p ON pb.parent_product_id = p.id"

	// Add search condition using LIKE with multiple AND conditions for Vietnamese text
	if searchTerm != "" {
		searchTerm = strings.TrimSpace(searchTerm)
		if searchTerm != "" {
			// Split search term into words and create LIKE condition for each word
			words := strings.Fields(searchTerm)
			var likeConditions []string
			for _, word := range words {
				likeConditions = append(likeConditions, "p.name LIKE ?")
				args = append(args, "%"+word+"%")
			}
			if len(likeConditions) > 0 {
				conditions = append(conditions, "("+strings.Join(likeConditions, " AND ")+")")
			}
		}
	}

	// Build WHERE clause
	whereClause := ""
	if len(conditions) > 0 {
		whereClause = " WHERE " + conditions[0]
		for i := 1; i < len(conditions); i++ {
			whereClause += " AND " + conditions[i]
		}
	}

	// Count query - count unique parent products
	countQuery = "SELECT COUNT(DISTINCT pb.parent_product_id) " + baseQuery + whereClause

	// Main query with pagination - get distinct parent products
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

	// Execute main query to get parent product IDs
	type BomResult struct {
		ParentProductID int `db:"parent_product_id"`
		ID              int `db:"id"`
	}
	var bomResults []BomResult

	parentQuery := "SELECT DISTINCT pb.parent_product_id, MIN(pb.id) as id " + baseQuery + whereClause + " GROUP BY pb.parent_product_id ORDER BY pb.parent_product_id LIMIT ? OFFSET ?"

	if tx != nil {
		err := tx.SelectContext(ctx, &bomResults, parentQuery, queryArgs...)
		if err != nil {
			return nil, 0, err
		}
	} else {
		err := repo.db.SelectContext(ctx, &bomResults, parentQuery, queryArgs...)
		if err != nil {
			return nil, 0, err
		}
	}

	// Get all BOMs for the parent products found
	if len(bomResults) > 0 {
		var parentIDs []interface{}
		placeholders := make([]string, len(bomResults))
		for i, result := range bomResults {
			placeholders[i] = "?"
			parentIDs = append(parentIDs, result.ParentProductID)
		}

		bomQuery := "SELECT * FROM product_boms WHERE parent_product_id IN (" + strings.Join(placeholders, ",") + ") ORDER BY parent_product_id, id"

		if tx != nil {
			err := tx.SelectContext(ctx, &boms, bomQuery, parentIDs...)
			if err != nil {
				return nil, 0, err
			}
		} else {
			err := repo.db.SelectContext(ctx, &boms, bomQuery, parentIDs...)
			if err != nil {
				return nil, 0, err
			}
		}
	}

	if boms == nil {
		return []entity.ProductBom{}, totalCount, nil
	}

	return boms, totalCount, nil
}

func (repo *ProductBomRepository) GetOneByIDQuery(ctx context.Context, id int, tx *sqlx.Tx) (*entity.ProductBom, error) {
	var bom entity.ProductBom
	query := "SELECT * FROM product_boms WHERE id = ?"
	var err error

	if tx != nil {
		err = tx.GetContext(ctx, &bom, query, id)
	} else {
		err = repo.db.GetContext(ctx, &bom, query, id)
	}

	if err != nil {
		if err.Error() == error_utils.SystemErrorMessage.SqlxNoRow {
			return nil, nil
		}
		return nil, err
	}

	return &bom, nil
}

func (repo *ProductBomRepository) GetByParentProductIDQuery(ctx context.Context, parentProductID int, tx *sqlx.Tx) ([]entity.ProductBom, error) {
	var boms []entity.ProductBom
	query := "SELECT * FROM product_boms WHERE parent_product_id = ? ORDER BY id"
	var err error

	if tx != nil {
		err = tx.SelectContext(ctx, &boms, query, parentProductID)
	} else {
		err = repo.db.SelectContext(ctx, &boms, query, parentProductID)
	}

	if err != nil {
		return nil, err
	}

	if boms == nil {
		return []entity.ProductBom{}, nil
	}

	return boms, nil
}

func (repo *ProductBomRepository) GetByComponentProductIDQuery(ctx context.Context, componentProductID int, tx *sqlx.Tx) ([]entity.ProductBom, error) {
	var boms []entity.ProductBom
	query := "SELECT * FROM product_boms WHERE component_product_id = ? ORDER BY id"
	var err error

	if tx != nil {
		err = tx.SelectContext(ctx, &boms, query, componentProductID)
	} else {
		err = repo.db.SelectContext(ctx, &boms, query, componentProductID)
	}

	if err != nil {
		return nil, err
	}

	if boms == nil {
		return []entity.ProductBom{}, nil
	}

	return boms, nil
}

func (repo *ProductBomRepository) CreateCommand(ctx context.Context, bom *entity.ProductBom, tx *sqlx.Tx) error {
	insertQuery := `INSERT INTO product_boms(parent_product_id, component_product_id, quantity) VALUES (:parent_product_id, :component_product_id, :quantity)`

	var result sql.Result
	var err error

	if tx != nil {
		result, err = tx.NamedExecContext(ctx, insertQuery, bom)
	} else {
		result, err = repo.db.NamedExecContext(ctx, insertQuery, bom)
	}

	if err != nil {
		return err
	}

	// Get the last inserted ID
	lastID, err := result.LastInsertId()
	if err != nil {
		return err
	}

	// Set the ID to the bom entity
	bom.ID = int(lastID)
	return nil
}

func (repo *ProductBomRepository) UpdateCommand(ctx context.Context, bom *entity.ProductBom, tx *sqlx.Tx) error {
	updateQuery := `UPDATE product_boms SET parent_product_id = :parent_product_id, component_product_id = :component_product_id, quantity = :quantity WHERE id = :id`

	if tx != nil {
		_, err := tx.NamedExecContext(ctx, updateQuery, bom)
		return err
	}
	_, err := repo.db.NamedExecContext(ctx, updateQuery, bom)
	return err
}

func (repo *ProductBomRepository) DeleteCommand(ctx context.Context, id int, tx *sqlx.Tx) error {
	deleteQuery := `DELETE FROM product_boms WHERE id = ?`

	if tx != nil {
		_, err := tx.ExecContext(ctx, deleteQuery, id)
		return err
	}
	_, err := repo.db.ExecContext(ctx, deleteQuery, id)
	return err
}

func (repo *ProductBomRepository) DeleteByParentOrComponentProductIDCommand(ctx context.Context, parentProductID int, componentProductID int, tx *sqlx.Tx) error {
	deleteQuery := `DELETE FROM product_boms WHERE parent_product_id = ? OR component_product_id = ?`

	if tx != nil {
		_, err := tx.ExecContext(ctx, deleteQuery, parentProductID, componentProductID)
		return err
	}
	_, err := repo.db.ExecContext(ctx, deleteQuery, parentProductID, componentProductID)
	return err
}
