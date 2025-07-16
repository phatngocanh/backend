package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/pna/management-app-backend/internal/domain/entity"
)

type CustomerProductRepository interface {
	CreateCommand(ctx context.Context, customerProduct *entity.CustomerProduct, tx *sqlx.Tx) error
	GetAllByCustomerIDQuery(ctx context.Context, customerID int, tx *sqlx.Tx) ([]entity.CustomerProductWithProduct, error)
	DeleteByCustomerIDAndProductIDCommand(ctx context.Context, customerID int, productID int, tx *sqlx.Tx) error
	DeleteByProductIDCommand(ctx context.Context, productID int, tx *sqlx.Tx) error
	GetOneByIDQuery(ctx context.Context, id int, tx *sqlx.Tx) (*entity.CustomerProduct, error)
	UpdateCommand(ctx context.Context, customerProduct *entity.CustomerProduct, tx *sqlx.Tx) error
}
