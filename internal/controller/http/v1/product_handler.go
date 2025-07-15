package v1

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	httpcommon "github.com/pna/management-app-backend/internal/domain/http_common"
	"github.com/pna/management-app-backend/internal/domain/model"
	"github.com/pna/management-app-backend/internal/service"
	"github.com/pna/management-app-backend/internal/utils/error_utils"
	"github.com/pna/management-app-backend/internal/utils/validation"
)

type ProductHandler struct {
	productService service.ProductService
}

func NewProductHandler(productService service.ProductService) *ProductHandler {
	return &ProductHandler{
		productService: productService,
	}
}

// @Summary Create Product
// @Description Create a new product
// @Tags Products
// @Accept json
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param request body model.CreateProductRequest true "Product information"
// @Success 201 {object} httpcommon.HttpResponse[model.ProductResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /products [post]
func (h *ProductHandler) Create(ctx *gin.Context) {
	var request model.CreateProductRequest
	if err := validation.BindJsonAndValidate(ctx, &request); err != nil {
		return
	}

	response, errCode := h.productService.Create(ctx, request)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusCreated, httpcommon.NewSuccessResponse(response))
}

// @Summary Update Product
// @Description Update an existing product
// @Tags Products
// @Accept json
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param request body model.UpdateProductRequest true "Updated product information"
// @Success 200 {object} httpcommon.HttpResponse[model.ProductResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 404 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /products [put]
func (h *ProductHandler) Update(ctx *gin.Context) {
	var request model.UpdateProductRequest
	if err := validation.BindJsonAndValidate(ctx, &request); err != nil {
		return
	}

	response, errCode := h.productService.Update(ctx, request)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Get All Products
// @Description Retrieve all products with optional pagination and search
// @Tags Products
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param category query string false "Category IDs comma-separated (e.g., 1,2,3)"
// @Param operationType query string false "Operation types comma-separated (e.g., 'PURCHASE', 'MANUFACTURING,PACKAGING')"
// @Param noBom query bool false "Skip BOM information to improve performance"
// @Param lowStock query bool false "Filter products with current inventory less than minimum quantity"
// @Param search query string false "Search term for product name, description, or code"
// @Param page query int false "Page number for pagination (1-based, default: 1)"
// @Param limit query int false "Items per page (default: 20, max: 100)"
// @Success 200 {object} httpcommon.HttpResponse[model.GetAllProductsResponse]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /products [get]
func (h *ProductHandler) GetAll(ctx *gin.Context) {
	// Get query parameters
	categoryParam := ctx.Query("category")
	operationType := ctx.Query("operationType")
	noBom := ctx.Query("noBom") == "true"
	withPDF := ctx.Query("withPDF") == "true"
	lowStock := ctx.Query("lowStock") == "true"
	searchTerm := ctx.Query("search")

	// Parse pagination parameters
	pageStr := ctx.Query("page")
	limitStr := ctx.Query("limit")

	// Check if pagination is requested
	if pageStr != "" || limitStr != "" {
		// Use pagination
		page := 1
		limit := 20

		if pageStr != "" {
			if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
				page = p
			}
		}

		if limitStr != "" {
			if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
				limit = l
			}
		}

		response, errCode := h.productService.GetAllWithPagination(ctx, categoryParam, operationType, searchTerm, lowStock, page, limit, noBom, withPDF)
		if errCode != "" {
			statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
			ctx.JSON(statusCode, errResponse)
			return
		}

		ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
	} else {
		// Use legacy method without pagination
		response, errCode := h.productService.GetAll(ctx, categoryParam, operationType, noBom, withPDF, lowStock)
		if errCode != "" {
			statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
			ctx.JSON(statusCode, errResponse)
			return
		}

		ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
	}
}

// @Summary Get Product by ID
// @Description Retrieve a product by its ID
// @Tags Products
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param productCode path string true "Product Code"
// @Success 200 {object} httpcommon.HttpResponse[model.GetOneProductResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 404 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /products/by-code/{productCode} [get]
func (h *ProductHandler) GetOne(ctx *gin.Context) {
	productCode := ctx.Param("productCode")

	response, errCode := h.productService.GetOne(ctx, productCode)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Get Product by ID
// @Description Retrieve a product by its ID
// @Tags Products
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param productId path int true "Product ID"
// @Success 200 {object} httpcommon.HttpResponse[model.GetOneProductResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 404 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /products/{productId} [get]
func (h *ProductHandler) GetOneByID(ctx *gin.Context) {
	productID, err := strconv.Atoi(ctx.Param("productId"))
	if err != nil {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "productId")
		ctx.JSON(statusCode, errResponse)
		return
	}

	response, errCode := h.productService.GetOneByID(ctx, productID)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}
	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Delete Product
// @Description Delete a product by its ID
// @Tags Products
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param id path int true "Product ID"
// @Success 200 {object} httpcommon.HttpResponse[any]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 404 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /products/{productId} [delete]
func (h *ProductHandler) Delete(ctx *gin.Context) {
	idStr := ctx.Param("productId")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "id")
		ctx.JSON(statusCode, errResponse)
		return
	}

	errCode := h.productService.Delete(ctx, id)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}
