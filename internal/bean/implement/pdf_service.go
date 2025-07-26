package beanimplement

import (
	"bytes"
	"fmt"
	"log"
	"path/filepath"
	"strings"
	"time"

	"github.com/jung-kurt/gofpdf"
	"github.com/pna/management-app-backend/internal/bean"
	"github.com/pna/management-app-backend/internal/domain/model"
)

type PdfService struct {
	companyName    string
	companyAddress string
	companyPhone   string
}

func NewPdfService() bean.PdfService {
	return &PdfService{
		companyName:    "CÔNG TY TNHH HÓA PHẨM PHÁT NGỌC ANH",
		companyAddress: "Địa chỉ: 430/33 đường TA28, KP 2, P. Thới An, Quận 12, TP.HCM",
		companyPhone:   "Số điện thoại: 0982868226",
	}
}

func (s *PdfService) GenerateInvoicePdf(request model.GetOneOrderResponse) ([]byte, error) {

	// Initialize PDF with A5 size (148 x 210 mm)
	pdf := gofpdf.New("P", "mm", "A5", "")
	pdf.SetMargins(10, 10, 10) // Set margins to 10mm on all sides
	pdf.AddPage()

	// Add font for Vietnamese
	fontPath := filepath.Join("internal", "asset", "DejaVuSans.ttf")
	pdf.AddUTF8Font("DejaVu", "", fontPath)
	pdf.AddUTF8Font("DejaVu", "B", filepath.Join("internal", "asset", "DejaVuSans-Bold.ttf"))

	// Add logo
	logoPath := filepath.Join("internal", "asset", "brand.png")
	pdf.Image(logoPath, 10, 3.5, 25, 0, false, "", 0, "") // Increased logo size to 25mm width and moved higher

	// Company information - positioned to the right of the logo
	pdf.SetFont("DejaVu", "B", 11)
	pdf.SetXY(40, 10)
	pdf.CellFormat(0, 5, s.companyName, "", 1, "L", false, 0, "")
	pdf.SetFont("DejaVu", "", 8)
	pdf.SetX(40)
	pdf.CellFormat(0, 4, s.companyAddress, "", 1, "L", false, 0, "")
	pdf.SetX(40)
	pdf.CellFormat(0, 4, s.companyPhone, "", 1, "L", false, 0, "")

	// Title
	pdf.Ln(5)
	pdf.SetFont("DejaVu", "B", 13)
	pdf.CellFormat(0, 6, "PHIẾU XUẤT KHO", "", 1, "C", false, 0, "")

	// Invoice Code
	pdf.Ln(2)
	pdf.SetFont("DejaVu", "", 8)
	pdf.CellFormat(0, 1, fmt.Sprintf("Mã đơn: %s", request.Order.Code), "", 1, "C", false, 0, "")

	// Date and Customer information
	pdf.Ln(3)
	pdf.SetFont("DejaVu", "", 9)
	// Parse the date
	date, err := time.Parse("02-01-2006", request.Order.OrderDate.Format("02-01-2006"))
	if err != nil {
		return nil, fmt.Errorf("invalid date format: %v", err)
	}

	// Format the date for display
	formattedDate := date.Format("02-01-2006")
	pdf.CellFormat(0, 5, fmt.Sprintf("Ngày: %s", formattedDate), "", 1, "L", false, 0, "")
	pdf.CellFormat(0, 5, fmt.Sprintf("Tên khách hàng: %s", request.Order.Customer.Name), "", 1, "L", false, 0, "")
	if request.Order.Customer.Phone != "" {
		pdf.CellFormat(0, 5, fmt.Sprintf("SĐT: %s", request.Order.Customer.Phone), "", 1, "L", false, 0, "")
	}
	if request.Order.Customer.Address != "" {
		pdf.CellFormat(0, 5, fmt.Sprintf("Địa chỉ: %s", request.Order.Customer.Address), "", 1, "L", false, 0, "")
	}
	pdf.Ln(2)

	// Calculate optimal column widths for A5 paper
	pageWidth := 148.0 // A5 width
	margins := 20.0    // Total horizontal margins
	availableWidth := pageWidth - margins

	// Define column widths as percentages of available width
	colWidths := []float64{
		availableWidth * 0.08,  // STT (8%)
		availableWidth * 0.35,  // Tên hàng hóa (35%)
		availableWidth * 0.12,  // Số lượng (12%)
		availableWidth * 0.15,  // Đơn giá (15%)
		availableWidth * 0.1,   // Chiết khấu (5%)
		availableWidth * 0.225, // Thành tiền (25%)
	}

	// Table header
	pdf.SetFont("DejaVu", "B", 8)
	pdf.SetFillColor(240, 240, 240)
	headerHeight := 8.0 // Increased header height for multi-line text

	// STT
	pdf.CellFormat(colWidths[0], headerHeight, "STT", "1", 0, "C", true, 0, "")

	// Tên hàng hóa
	pdf.CellFormat(colWidths[1], headerHeight, "Tên hàng hóa", "1", 0, "C", true, 0, "")

	// Số lượng
	pdf.CellFormat(colWidths[2], headerHeight, "Số lượng", "1", 0, "C", true, 0, "")

	// Đơn giá
	pdf.CellFormat(colWidths[3], headerHeight, "Đơn giá", "1", 0, "C", true, 0, "")

	// Chiết khấu - multi-line header
	x, y := pdf.GetX(), pdf.GetY()
	pdf.CellFormat(colWidths[4], headerHeight, "", "1", 0, "C", true, 0, "")
	pdf.SetXY(x, y)
	pdf.CellFormat(colWidths[4], headerHeight/2, "Chiết", "TLR", 0, "C", true, 0, "") // Top, Left, Right borders only
	pdf.SetXY(x, y+headerHeight/2)
	pdf.CellFormat(colWidths[4], headerHeight/2, "khấu", "BLR", 0, "C", true, 0, "") // Bottom, Left, Right borders only
	pdf.SetXY(x+colWidths[4], y)

	// Thành tiền
	pdf.CellFormat(colWidths[5], headerHeight, "Thành tiền", "1", 1, "C", true, 0, "")

	// Table content
	pdf.SetFont("DejaVu", "", 8)

	// Calculate the maximum row height needed for all product names
	lineHeight := 4.25
	maxRowHeight := getMaxRowHeight(pdf, request.Order.OrderItems, colWidths[1], lineHeight)

	totalQuantity := 0

	for i, item := range request.Order.OrderItems {
		totalQuantity += item.Quantity
		// STT
		pdf.CellFormat(colWidths[0], maxRowHeight, fmt.Sprintf("%d", i+1), "1", 0, "C", false, 0, "")

		// Tên hàng hóa - create cell with proper height
		x, y := pdf.GetX(), pdf.GetY()
		pdf.CellFormat(colWidths[1], maxRowHeight, "", "1", 0, "L", false, 0, "")

		// Add text inside the cell with line breaks
		pdf.SetXY(x, y)
		lines := pdf.SplitText(item.ProductName, colWidths[1])
		// Add top and bottom margins
		topMargin := 1.0
		for j, line := range lines {
			pdf.SetXY(x+1, y+topMargin+float64(j)*lineHeight)
			pdf.CellFormat(colWidths[1], lineHeight, line, "", 0, "L", false, 0, "")
		}
		pdf.SetXY(x+colWidths[1], y)

		// Số lượng
		pdf.CellFormat(colWidths[2], maxRowHeight, fmt.Sprintf("%d", item.Quantity), "1", 0, "C", false, 0, "")
		// Đơn giá
		pdf.CellFormat(colWidths[3], maxRowHeight, formatNumber(item.SellingPrice), "1", 0, "R", false, 0, "")
		// Chiết khấu
		pdf.CellFormat(colWidths[4], maxRowHeight, fmt.Sprintf("%d%%", item.DiscountPercent), "1", 0, "C", false, 0, "")
		// Thành tiền
		if item.FinalAmount != nil {
			pdf.CellFormat(colWidths[5], maxRowHeight, formatNumber(float64(*item.FinalAmount)), "1", 1, "R", false, 0, "")
		} else {
			pdf.CellFormat(colWidths[5], maxRowHeight, "0", "1", 1, "R", false, 0, "")
		}

	}

	// Add additional cost information if exists
	if request.Order.AdditionalCostNote != nil && *request.Order.AdditionalCostNote != "" && request.Order.AdditionalCost > 0 {
		pdf.SetFont("DejaVu", "", 9)

		// Calculate merged width for cells 0-4
		mergedWidth := colWidths[0] + colWidths[1] + colWidths[2] + colWidths[3] + colWidths[4]

		// Merge cells 0-4 for the note
		pdf.CellFormat(mergedWidth, 6, *request.Order.AdditionalCostNote, "1", 0, "R", false, 0, "")

		// Display the additional cost in the "Thành tiền" column
		pdf.CellFormat(colWidths[5], 6, formatNumber(float64(request.Order.AdditionalCost)), "1", 1, "R", false, 0, "")
	}

	// Add additional tax information if exists
	if request.Order.TaxPercent > 0 {

		// Total amount before tax
		pdf.SetFont("DejaVu", "", 9)
		mergedWidth := colWidths[0] + colWidths[1] + colWidths[2] + colWidths[3] + colWidths[4]
		pdf.CellFormat(mergedWidth, 6, "Thành tiền", "1", 0, "R", false, 0, "")
		pdf.CellFormat(colWidths[5], 6, formatNumber(float64(request.Order.TotalSalesRevenue)+float64(request.Order.AdditionalCost)), "1", 1, "R", false, 0, "")

		pdf.SetFont("DejaVu", "", 9)

		// Calculate merged width for cells 0-4
		mergedWidth = colWidths[0] + colWidths[1] + colWidths[2] + colWidths[3] + colWidths[4]

		// Merge cells 0-4 for the note
		pdf.CellFormat(mergedWidth, 6, fmt.Sprintf("Thuế (%d%%):", request.Order.TaxPercent), "1", 0, "R", false, 0, "")

		// Display the additional cost in the "Thành tiền" column
		pdf.CellFormat(colWidths[5], 6, formatNumber((float64(request.Order.TotalSalesRevenue)+float64(request.Order.AdditionalCost))*float64(request.Order.TaxPercent)/100), "1", 1, "R", false, 0, "")
	}

	// Total row - use the values directly from the request
	pdf.SetFont("DejaVu", "B", 8)
	pdf.CellFormat(colWidths[0], 6, "", "1", 0, "C", false, 0, "")
	pdf.CellFormat(colWidths[1], 6, "TỔNG CỘNG", "1", 0, "C", false, 0, "")
	if request.Order.ProductCount != nil {
		pdf.CellFormat(colWidths[2], 6, fmt.Sprintf("%d", totalQuantity), "1", 0, "C", false, 0, "")
	} else {
		pdf.CellFormat(colWidths[2], 6, "0", "1", 0, "C", false, 0, "")
	}
	pdf.CellFormat(colWidths[3], 6, "", "1", 0, "C", false, 0, "")
	pdf.CellFormat(colWidths[4], 6, "", "1", 0, "C", false, 0, "")
	if request.Order.TotalAmount != nil {
		pdf.CellFormat(colWidths[5], 6, formatNumber(float64(*request.Order.TotalAmount)), "1", 1, "R", false, 0, "")
	} else {
		pdf.CellFormat(colWidths[5], 6, "0", "1", 1, "R", false, 0, "")
	}

	// Add additional information
	pdf.Ln(5)
	pdf.SetFont("DejaVu", "", 9)

	// Final total
	pdf.SetFont("DejaVu", "B", 10)
	var finalTotal float64
	if request.Order.TotalAmount != nil {
		finalTotal = float64(*request.Order.TotalAmount)
	}
	finalTotal += float64(request.Order.AdditionalCost)
	if request.Order.TaxPercent > 0 && request.Order.TotalAmount != nil {
		finalTotal += float64(*request.Order.TotalAmount) * float64(request.Order.TaxPercent) / 100
	}

	// Add signature fields
	pdf.Ln(10) // Add more space before signatures
	pdf.SetFont("DejaVu", "", 9)

	// Left signature (Người xuất đơn)
	pdf.SetX(20)
	pdf.CellFormat(50, 5, "Người xuất đơn", "", 0, "C", false, 0, "")

	// Right signature (Người nhận đơn)
	pdf.SetX(80)
	pdf.CellFormat(50, 5, "Người nhận đơn", "", 0, "C", false, 0, "")

	// Return PDF as bytes
	var buf bytes.Buffer
	err = pdf.Output(&buf)
	if err != nil {
		log.Printf("Error generating PDF output: %v", err)
		return nil, err
	}
	return buf.Bytes(), nil
}

// getTextHeight calculates the height needed for text to fit in a given width
func getTextHeight(pdf *gofpdf.Fpdf, text string, width float64, lineHeight float64) float64 {
	if text == "" {
		return lineHeight
	}

	// Create a temporary PDF to measure text height
	tempPdf := gofpdf.New("P", "mm", "A5", "")
	tempPdf.AddUTF8Font("DejaVu", "", filepath.Join("internal", "asset", "DejaVuSans.ttf"))
	tempPdf.SetFont("DejaVu", "", 8)

	// Calculate how many lines the text will take
	lines := tempPdf.SplitText(text, width)
	// Add top and bottom margins (1mm each)
	return float64(len(lines))*lineHeight + 2.0
}

// getMaxRowHeight calculates the maximum height needed for all product names in the order
func getMaxRowHeight(pdf *gofpdf.Fpdf, items []model.OrderItemResponse, colWidth float64, lineHeight float64) float64 {
	maxHeight := lineHeight
	for _, item := range items {
		height := getTextHeight(pdf, item.ProductName, colWidth, lineHeight)
		if height > maxHeight {
			maxHeight = height
		}
	}
	return maxHeight
}

// formatNumber formats a number with thousand separators (dots) and decimal separators (commas)
func formatNumber(num float64) string {
	// Convert to string with 2 decimal places
	str := fmt.Sprintf("%.2f", num)

	// Split into integer and decimal parts
	parts := strings.Split(str, ".")
	integerPart := parts[0]
	decimalPart := parts[1]

	// Add thousand separators (dots) to integer part
	var result strings.Builder
	for i, char := range integerPart {
		if i > 0 && (len(integerPart)-i)%3 == 0 {
			result.WriteString(".")
		}
		result.WriteRune(char)
	}

	// Add decimal part with comma
	result.WriteString(",")
	result.WriteString(decimalPart)

	return result.String()
}
