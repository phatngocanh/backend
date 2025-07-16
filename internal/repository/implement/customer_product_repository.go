package repositoryimplement

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/pna/management-app-backend/internal/database"
	"github.com/pna/management-app-backend/internal/domain/entity"
	"github.com/pna/management-app-backend/internal/repository"
	"github.com/pna/management-app-backend/internal/utils/error_utils"
)

type CustomerProductRepository struct {
	db *sqlx.DB
}

func NewCustomerProductRepository(db database.Db) repository.CustomerProductRepository {
	return &CustomerProductRepository{db: db}
}

func (r *CustomerProductRepository) CreateCommand(ctx context.Context, customerProduct *entity.CustomerProduct, tx *sqlx.Tx) error {
	query := `
		INSERT INTO customers_products (customer_id, product_id, price)
		VALUES (:customer_id, :product_id, :price)
	`
	var err error
	if tx != nil {
		_, err = tx.NamedExecContext(ctx, query, customerProduct)
	} else {
		_, err = r.db.NamedExecContext(ctx, query, customerProduct)
	}
	return err
}

func (r *CustomerProductRepository) GetAllByCustomerIDQuery(ctx context.Context, customerID int, tx *sqlx.Tx) ([]entity.CustomerProductWithProduct, error) {
	query := `
		SELECT cp.id as customer_product_id, cp.*, p.* FROM customers_products cp
		LEFT JOIN products p ON cp.product_id = p.id
		WHERE cp.customer_id = ?
	`
	var customerProducts []entity.CustomerProductWithProduct
	var err error
	if tx != nil {
		err = tx.SelectContext(ctx, &customerProducts, query, customerID)
	} else {
		err = r.db.SelectContext(ctx, &customerProducts, query, customerID)
	}
	return customerProducts, err
}

func (r *CustomerProductRepository) DeleteByCustomerIDAndProductIDCommand(ctx context.Context, customerID int, productID int, tx *sqlx.Tx) error {
	query := `
		DELETE FROM customers_products WHERE customer_id = ? AND product_id = ?
	`
	var err error
	if tx != nil {
		_, err = tx.ExecContext(ctx, query, customerID, productID)
	} else {
		_, err = r.db.ExecContext(ctx, query, customerID, productID)
	}
	return err
}

func (r *CustomerProductRepository) DeleteByProductIDCommand(ctx context.Context, productID int, tx *sqlx.Tx) error {
	query := `
		DELETE FROM customers_products WHERE product_id = ?
	`
	var err error
	if tx != nil {
		_, err = tx.ExecContext(ctx, query, productID)
	} else {
		_, err = r.db.ExecContext(ctx, query, productID)
	}
	return err
}

func (r *CustomerProductRepository) GetOneByIDQuery(ctx context.Context, id int, tx *sqlx.Tx) (*entity.CustomerProduct, error) {
	query := `
		SELECT * FROM customers_products WHERE id = ?
	`
	var customerProduct entity.CustomerProduct
	var err error
	if tx != nil {
		err = tx.GetContext(ctx, &customerProduct, query, id)
	} else {
		err = r.db.GetContext(ctx, &customerProduct, query, id)
	}

	if err != nil {
		if err.Error() == error_utils.SystemErrorMessage.SqlxNoRow {
			return nil, nil
		}
		return nil, err
	}

	return &customerProduct, err
}

func (r *CustomerProductRepository) UpdateCommand(ctx context.Context, customerProduct *entity.CustomerProduct, tx *sqlx.Tx) error {
	query := `
		UPDATE customers_products SET price = :price WHERE id = :id
	`
	var err error
	if tx != nil {
		_, err = tx.NamedExecContext(ctx, query, customerProduct)
	} else {
		_, err = r.db.NamedExecContext(ctx, query, customerProduct)
	}
	return err
}
