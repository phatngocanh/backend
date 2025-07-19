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

type CustomerHandler struct {
	customerService        service.CustomerService
	customerProductService service.CustomerProductService
}

func NewCustomerHandler(customerService service.CustomerService, customerProductService service.CustomerProductService) *CustomerHandler {
	return &CustomerHandler{
		customerService:        customerService,
		customerProductService: customerProductService,
	}
}

// @Summary Create Customer
// @Description Create a new customer
// @Tags Customers
// @Accept json
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param request body model.CreateCustomerRequest true "Customer information"
// @Success 201 {object} httpcommon.HttpResponse[model.CustomerResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /customers [post]
func (h *CustomerHandler) Create(ctx *gin.Context) {
	var request model.CreateCustomerRequest
	if err := validation.BindJsonAndValidate(ctx, &request); err != nil {
		return
	}

	response, errCode := h.customerService.Create(ctx, request)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusCreated, httpcommon.NewSuccessResponse(response))
}

// @Summary Update Customer
// @Description Update an existing customer
// @Tags Customers
// @Accept json
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param request body model.UpdateCustomerRequest true "Updated customer information"
// @Success 200 {object} httpcommon.HttpResponse[model.CustomerResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 404 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /customers [put]
func (h *CustomerHandler) Update(ctx *gin.Context) {
	var request model.UpdateCustomerRequest
	if err := validation.BindJsonAndValidate(ctx, &request); err != nil {
		return
	}

	response, errCode := h.customerService.Update(ctx, request)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Get All Customers
// @Description Retrieve all customers
// @Tags Customers
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param searchTerm query string false "Search term"
// @Success 200 {object} httpcommon.HttpResponse[model.GetAllCustomersResponse]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /customers [get]
func (h *CustomerHandler) GetAll(ctx *gin.Context) {
	searchTerm := ctx.Query("searchTerm")
	response, errCode := h.customerService.GetAll(ctx, searchTerm)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Get Customer by ID
// @Description Retrieve a customer by its ID
// @Tags Customers
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param id path int true "Customer ID"
// @Success 200 {object} httpcommon.HttpResponse[model.GetOneCustomerResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 404 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /customers/by-code/{customerCode} [get]
func (h *CustomerHandler) GetOne(ctx *gin.Context) {
	customerCode := ctx.Param("customerCode")

	response, errCode := h.customerService.GetOne(ctx, customerCode)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}
	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Get Customer by ID
// @Description Retrieve a customer by its Code
// @Tags Customers
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param id path int true "Customer ID"
// @Success 200 {object} httpcommon.HttpResponse[model.GetOneCustomerResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /customers/{customerId} [get]
func (h *CustomerHandler) GetOneByID(ctx *gin.Context) {
	customerID, err := strconv.Atoi(ctx.Param("customerId"))
	if err != nil {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "customerId")
		ctx.JSON(statusCode, errResponse)
		return
	}
	response, errCode := h.customerService.GetOneByID(ctx, customerID)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}
	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Create Customer Product
// @Description Create a new customer product
// @Tags Customer Products
// @Accept json
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param request body model.CreateCustomerProductRequest true "Customer product information"
// @Success 201 {object} httpcommon.HttpResponse[model.CustomerProductResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /customers/{customerId}/products [post]
func (h *CustomerHandler) CreateCustomerProduct(ctx *gin.Context) {
	customerID, err := strconv.Atoi(ctx.Param("customerId"))
	if err != nil {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "customerId")
		ctx.JSON(statusCode, errResponse)
		return
	}

	var request model.CreateCustomerProductRequest
	if err := validation.BindJsonAndValidate(ctx, &request); err != nil {
		return
	}

	response, errCode := h.customerProductService.Create(ctx, customerID, request)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Get All Customer Products
// @Description Get all customer products
// @Tags Customer Products
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param customerCode path string true "Customer Code"
// @Success 200 {object} httpcommon.HttpResponse[model.GetAllCustomerProductsResponse]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /customers/{customerId}/products [get]
func (h *CustomerHandler) GetAllCustomerProducts(ctx *gin.Context) {
	customerID, err := strconv.Atoi(ctx.Param("customerId"))
	if err != nil {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "customerId")
		ctx.JSON(statusCode, errResponse)
		return
	}

	response, errCode := h.customerProductService.GetAllByCustomerID(ctx, customerID)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Delete Customer Product
// @Description Delete a customer product by customer ID and product ID
// @Tags Customer Products
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param customerId path int true "Customer ID"
// @Param productId path int true "Product ID"
// @Success 200 {object} httpcommon.HttpResponse[any]
// @Failure 400 {object} httpcommon.HttpResponse[any]
// @Failure 404 {object} httpcommon.HttpResponse[any]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /customers/{customerId}/products/{productId} [delete]
func (h *CustomerHandler) DeleteCustomerProduct(ctx *gin.Context) {
	customerID, err := strconv.Atoi(ctx.Param("customerId"))
	if err != nil {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "customerId")
		ctx.JSON(statusCode, errResponse)
		return
	}

	productID, err := strconv.Atoi(ctx.Param("productId"))
	if err != nil {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "productId")
		ctx.JSON(statusCode, errResponse)
		return
	}

	errCode := h.customerProductService.DeleteByCustomerIDAndProductID(ctx, customerID, productID)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse[any](nil))
}

func (h *CustomerHandler) UpdateCustomerProduct(ctx *gin.Context) {
	var request model.UpdateCustomerProductRequest
	if err := validation.BindJsonAndValidate(ctx, &request); err != nil {
		return
	}

	response, errCode := h.customerProductService.Update(ctx, request)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}
