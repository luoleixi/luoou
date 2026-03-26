package model

import "time"

type Order struct {
	ID               string     `gorm:"primaryKey;column:id"`
	PromoID          string     `gorm:"column:promo_id"`
	UID              string     `gorm:"column:uid;index:idx_uid"`
	OrderSn          string     `gorm:"column:order_sn;uniqueIndex:idx_order_sn"`
	Status           int8       `gorm:"column:status;default:0"` // 0-待付款...
	TotalAmount      float64    `gorm:"column:total_amount"`
	PayAmount        float64    `gorm:"column:pay_amount"`
	CouponID         int        `gorm:"column:coupon_id"`
	PaymentMethod    int8       `gorm:"column:payment_method"`
	PayTime          *time.Time `gorm:"column:pay_time"` // 使用指针处理 null
	ConsigneeName    string     `gorm:"column:consignee_name"`
	ConsigneePhone   string     `gorm:"column:consignee_phone"`
	ConsigneeAddress string     `gorm:"column:consignee_address"`
	CreateTime       time.Time  `gorm:"column:create_time;autoCreateTime"`
	UpdateTime       time.Time  `gorm:"column:update_time;autoUpdateTime"`
}

func (Order) TableName() string {
	return "order"
}
