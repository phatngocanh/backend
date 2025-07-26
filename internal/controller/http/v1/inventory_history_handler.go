package v1

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	httpcommon "github.com/pna/management-app-backend/internal/domain/http_common"
	"github.com/pna/management-app-backend/internal/service"
	"github.com/pna/management-app-backend/internal/utils/error_utils"
)

type InventoryHistoryHandler struct {
	inventoryHistoryService service.InventoryHistoryService
}

func NewInventoryHistoryHandler(inventoryHistoryService service.InventoryHistoryService) *InventoryHistoryHandler {
	return &InventoryHistoryHandler{
		inventoryHistoryService: inventoryHistoryService,
	}
}

// @Summary Get All Inventory Histories
// @Description Retrieve all inventory history records for a specific product
// @Tags Inventory History
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param productId path int true "Product ID"
// @Success 200 {object} httpcommon.HttpResponse[model.GetAllInventoryHistoriesResponse]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /products/{productId}/inventories/histories [get]
func (h *InventoryHistoryHandler) GetAll(ctx *gin.Context) {
	productID, err := strconv.Atoi(ctx.Param("productId"))
	if err != nil {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "productId")
		ctx.JSON(statusCode, errResponse)
		return
	}
	response, errCode := h.inventoryHistoryService.GetAll(ctx, productID)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}

// @Summary Get All Inventory Histories with Filters
// @Description Retrieve all inventory history records with filters
// @Tags Inventory History
// @Produce json
// @Param  Authorization header string true "Authorization: Bearer"
// @Param fromDate query string false "From Date (YYYY-MM-DD)"
// @Param toDate query string false "To Date (YYYY-MM-DD)"
// @Param searchTerm query string false "Search Term"
// @Success 200 {object} httpcommon.HttpResponse[model.GetAllInventoryHistoriesWithProductResponse]
// @Failure 500 {object} httpcommon.HttpResponse[any]
// @Router /inventories/histories [get]
func (h *InventoryHistoryHandler) GetAllWithFilters(ctx *gin.Context) {
	fromDateStr := ctx.Query("fromDate")
	toDateStr := ctx.Query("toDate")
	searchTerm := ctx.Query("searchTerm")

	var fromDate *time.Time
	var toDate *time.Time

	// Use Vietnam timezone for date parsing
	vnLocation, err := time.LoadLocation("Asia/Ho_Chi_Minh")
	if err != nil {
		vnLocation = time.UTC // fallback to UTC if timezone not available
	}

	if fromDateStr != "" {
		if parsedDate, err := time.ParseInLocation("2006-01-02", fromDateStr, vnLocation); err == nil {
			fromDate = &parsedDate
		} else {
			statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "from_date format should be YYYY-MM-DD")
			ctx.JSON(statusCode, errResponse)
			return
		}
	}

	if toDateStr != "" {
		if parsedDate, err := time.ParseInLocation("2006-01-02", toDateStr, vnLocation); err == nil {
			toDate = &parsedDate
		} else {
			statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(error_utils.ErrorCode.BAD_REQUEST, "to_date format should be YYYY-MM-DD")
			ctx.JSON(statusCode, errResponse)
			return
		}
	}

	response, errCode := h.inventoryHistoryService.GetAllWithFilters(ctx, fromDate, toDate, searchTerm)
	if errCode != "" {
		statusCode, errResponse := error_utils.ErrorCodeToHttpResponse(errCode, "")
		ctx.JSON(statusCode, errResponse)
		return
	}

	ctx.JSON(http.StatusOK, httpcommon.NewSuccessResponse(response))
}
