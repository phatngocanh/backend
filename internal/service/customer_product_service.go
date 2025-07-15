package service

import (
	"context"

	"github.com/pna/management-app-backend/internal/domain/model"
)

type CustomerProductService interface {
	Create(ctx context.Context, customerCode string, request model.CreateCustomerProductRequest) (*model.CustomerProductResponse, string)
	GetAllByCustomerID(ctx context.Context, customerCode string) (*model.GetAllCustomerProductsResponse, string)
	DeleteByCustomerIDAndProductID(ctx context.Context, customerCode string, productID int) string
}
