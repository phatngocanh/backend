package service

import (
	"github.com/gin-gonic/gin"
	"github.com/pna/management-app-backend/internal/domain/model"
)

type ProductService interface {
	Create(ctx *gin.Context, request model.CreateProductRequest) (*model.ProductResponse, string)
	Update(ctx *gin.Context, request model.UpdateProductRequest) (*model.ProductResponse, string)
	GetAll(ctx *gin.Context, categoryIDs string, operationType string, noBom bool, withPDF bool, lowStock bool) (*model.GetAllProductsResponse, string)
	GetAllWithPagination(ctx *gin.Context, categoryIDs string, operationType string, searchTerm string, lowStock bool, page int, limit int, noBom bool, withPDF bool) (*model.GetAllProductsResponse, string)
	GetOne(ctx *gin.Context, productCode string) (*model.GetOneProductResponse, string)
	GetOneByID(ctx *gin.Context, productID int) (*model.GetOneProductResponse, string)
	Delete(ctx *gin.Context, id int) string
}
