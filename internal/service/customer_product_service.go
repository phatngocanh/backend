package service

import (
	"context"

	"github.com/pna/management-app-backend/internal/domain/model"
)

type CustomerProductService interface {
	Create(ctx context.Context, customerID int, request model.CreateCustomerProductRequest) (*model.CustomerProductResponse, string)
	GetAllByCustomerID(ctx context.Context, customerID int) (*model.GetAllCustomerProductsResponse, string)
	DeleteByCustomerIDAndProductID(ctx context.Context, customerID int, productID int) string
	Update(ctx context.Context, request model.UpdateCustomerProductRequest) (*model.CustomerProductResponse, string)
}
