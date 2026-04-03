package model

import "time"

type RefundRecord struct {
	ID                   string    `gorm:"column:id"`
	OrderSn              string    `gorm:"column:order_sn"`
	RefundSn             string    `gorm:"column:refund_sn"`
	PaymentTransactionSn string    `gorm:"column:payment_transaction_sn"`
	RefundAmount         float64   `gorm:"column:refund_amount"`
	RefundStatus         int8      `gorm:"column:refund_status"`
	CreateTime           time.Time `gorm:"column:create_time;autoCreateTime"`
	FinishTime           time.Time `gorm:"column:finish_time"`
}
