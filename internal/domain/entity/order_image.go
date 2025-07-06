package entity

type OrderImage struct {
	ID       int    `db:"id"`
	OrderID  int    `db:"order_id"`
	ImageKey string `db:"image_key"`
}
