package model

type CreateCustomerProductRequest struct {
	ProductID int     `json:"product_id"`
	Price     float64 `json:"price"`
}

type ProductForCustomerProductResponse struct {
	Code   string                 `json:"code"`
	Name   string                 `json:"name"`
	Images []ProductImageResponse `json:"images"`
}

type CustomerProductResponse struct {
	ID         int                               `json:"id"`
	CustomerID int                               `json:"customer_id"`
	ProductID  int                               `json:"product_id"`
	Price      float64                           `json:"price"`
	Product    ProductForCustomerProductResponse `json:"product"`
}

type GetAllCustomerProductsResponse struct {
	CustomerProducts []CustomerProductResponse `json:"customer_products"`
}

type UpdateCustomerProductRequest struct {
	ID    int      `json:"id" validate:"required"`
	Price *float64 `json:"price"`
}
