package entity

import "time"

type Product struct {
	ID            int        `db:"id"`
	Code          string     `db:"code"`           // Mã sản phẩm (SP00001)
	Name          string     `db:"name"`           // Tên sản phẩm
	Cost          float64    `db:"cost"`           // Giá vốn của sản phẩm (VND)
	CategoryID    *int       `db:"category_id"`    // ID danh mục sản phẩm
	UnitID        *int       `db:"unit_id"`        // ID đơn vị tính
	Description   string     `db:"description"`    // Mô tả chi tiết sản phẩm
	OperationType string     `db:"operation_type"` // Loại sản phẩm: MANUFACTURING hoặc PACKAGING
	MinQuantity   int        `db:"min_quantity"`   // Số lượng tồn kho tối thiểu
	DeletedAt     *time.Time `db:"deleted_at"`     // Ngày xóa sản phẩm
	HasBom        bool       `db:"has_bom"`        // Indicates if this product has a BOM as parent product
	CustomerPrice *float64   `db:"customer_price"` // Customer-specific price when customerId is provided
}

type productOperationType struct {
	MANUFACTURING string
	PACKAGING     string
	PURCHASE      string
}

var ProductOperationType = productOperationType{
	MANUFACTURING: "MANUFACTURING",
	PACKAGING:     "PACKAGING",
	PURCHASE:      "PURCHASE",
}
