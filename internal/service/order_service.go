package service

import (
	"context"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/pna/management-app-backend/internal/domain/model"
)

type OrderService interface {
	CreateOrder(ctx *gin.Context, orderRequest model.CreateOrderRequest, userId int) (*model.OrderResponse, string)
	GetOneOrder(ctx *gin.Context, code string) (model.GetOneOrderResponse, string)
	Update(ctx context.Context, req model.UpdateOrderRequest) string
	GetAll(ctx context.Context, userID int, customerID int, sortBy string, deliveryStatuses string, fromDate *time.Time, toDate *time.Time) (model.GetAllOrdersResponse, string)
	GenerateInvoicePdf(ctx *gin.Context, code string) ([]byte, string)
	UpdateOrderItems(ctx *gin.Context, orderId int, request model.UpdateOrderItemRequest, userId int) string
	DeleteOrder(ctx *gin.Context, orderId int, userId int) string
}
