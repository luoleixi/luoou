package model

import "time"

type OrderItem struct {
	ID              string    `gorm:"primaryKey;column:id"`
	OrderId         string    `gorm:"column:order_id"`
	ProductId       string    `gorm:"column:product_id"`
	ProductName     string    `gorm:"column:product_name"`
	ProductPrice    float64   `gorm:"column:product_price"`
	BuyCount        int64     `gorm:"column:buy_count"`
	ItemTotalAmount float64   `gorm:"column:item_total_amount"`
	CreateTime      time.Time `gorm:"column:create_time;autoCreateTime"`
}
