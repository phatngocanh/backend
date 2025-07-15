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
	CustomerID int                               `json:"customer_id"`
	ProductID  int                               `json:"product_id"`
	Price      float64                           `json:"price"`
	Product    ProductForCustomerProductResponse `json:"product"`
}

type GetAllCustomerProductsResponse struct {
	CustomerProducts []CustomerProductResponse `json:"customer_products"`
}
