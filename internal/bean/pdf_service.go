package bean

import "github.com/pna/management-app-backend/internal/domain/model"

type PdfService interface {
	GenerateInvoicePdf(request model.GetOneOrderResponse) ([]byte, error)
}
