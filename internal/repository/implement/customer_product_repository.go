package repositoryimplement

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/pna/management-app-backend/internal/database"
	"github.com/pna/management-app-backend/internal/domain/entity"
	"github.com/pna/management-app-backend/internal/repository"
)

type CustomerProductRepository struct {
	db *sqlx.DB
}

func NewCustomerProductRepository(db database.Db) repository.CustomerProductRepository {
	return &CustomerProductRepository{db: db}
}

func (r *CustomerProductRepository) Create(ctx context.Context, customerProduct *entity.CustomerProduct) error {
	query := `
		INSERT INTO customers_products (customer_id, product_id, price)
		VALUES (:customer_id, :product_id, :price)
	`
	_, err := r.db.NamedExecContext(ctx, query, customerProduct)
	return err
}

func (r *CustomerProductRepository) GetAllByCustomerID(ctx context.Context, customerID int) ([]entity.CustomerProductWithProduct, error) {
	query := `
		SELECT cp.*, p.* FROM customers_products cp
		LEFT JOIN products p ON cp.product_id = p.id
		WHERE cp.customer_id = ?
	`
	var customerProducts []entity.CustomerProductWithProduct
	err := r.db.SelectContext(ctx, &customerProducts, query, customerID)
	return customerProducts, err
}

func (r *CustomerProductRepository) DeleteByCustomerIDAndProductID(ctx context.Context, customerID int, productID int) error {
	query := `
		DELETE FROM customers_products WHERE customer_id = ? AND product_id = ?
	`
	_, err := r.db.ExecContext(ctx, query, customerID, productID)
	return err
}

func (r *CustomerProductRepository) DeleteByProductID(ctx context.Context, productID int) error {
	query := `
		DELETE FROM customers_products WHERE product_id = ?
	`
	_, err := r.db.ExecContext(ctx, query, productID)
	return err
}
