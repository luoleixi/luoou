package model

import "time"

type PaymentTransaction struct {
	ID                string    `gorm:"primaryKey;column:id"`
	OrderSn           string    `gorm:"column:order_sn;uniqueIndex"`
	UID               string    `gorm:"column:uid;index"`
	TransactionSn     string    `gorm:"column:transaction_sn;index"`
	PaymentMethod     int8      `gorm:"column:payment_method"`     // 1-支付宝, 2-微信
	TransactionStatus int8      `gorm:"column:transaction_status"` // 0-待付款...
	Amount            float64   `gorm:"column:amount"`
	CallbackTime      time.Time `gorm:"column:callback_time"`
	CreateTime        time.Time `gorm:"column:create_time;autoCreateTime"`
}
