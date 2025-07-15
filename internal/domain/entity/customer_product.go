package entity

type CustomerProduct struct {
	ID         int     `db:"id"`
	CustomerID int     `db:"customer_id"`
	ProductID  int     `db:"product_id"`
	Price      float64 `db:"price"`
}

type CustomerProductWithProduct struct {
	CustomerProduct
	Product
}
