package repository

import (
	"context"

	"github.com/pna/management-app-backend/internal/domain/entity"
)

type CustomerProductRepository interface {
	Create(ctx context.Context, customerProduct *entity.CustomerProduct) error
	GetAllByCustomerID(ctx context.Context, customerID int) ([]entity.CustomerProductWithProduct, error)
	DeleteByCustomerIDAndProductID(ctx context.Context, customerID int, productID int) error
	DeleteByProductID(ctx context.Context, productID int) error
}
