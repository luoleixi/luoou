package repository

import (
	"errors"
	"golang.org/x/net/context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"luoou/infra-client/common/apperr"
	"luoou/infra-client/mq"
	"luoou/infra-client/redis"
	"luoou/order-service/config"
	"luoou/order-service/internal/model"
)

type OrderRepository struct {
	db  *gorm.DB
	Rdb *redis.Client
}

func NewOrderRepository(db *gorm.DB, rdb *redis.Client) *OrderRepository {
	return &OrderRepository{
		db:  db,
		Rdb: rdb,
	}
}

func (r *OrderRepository) CreateOrder(c context.Context, order *model.Order, orderItem *model.OrderItem, producer *mq.Producer, seckill *config.Seckill) error {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}
		if err := tx.Create(orderItem).Error; err != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}
		return nil
	})

	if err != nil {
		return err
	}

	msg := map[string]interface{}{
		"order_sn":   order.OrderSn,
		"product_id": orderItem.ProductId,
		"num":        1,
	}
	if err := producer.NotifyInventoryDeduction(seckill.InventoryDeduct, msg); err != nil {
		return err
	}
	return nil
}

func (r *OrderRepository) CreateSeckillOrderTransaction(c context.Context, order *model.Order, orderItem *model.OrderItem) error {
	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}

		if err := tx.Create(orderItem).Error; err != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return nil
}

func (r *OrderRepository) RollbackOrder(ctx context.Context, orderSn string, producer *mq.Producer, seckill *config.Seckill) error {
	var item model.OrderItem
	var order model.Order
	// 使用事务保证状态变更的原子性
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("order_sn = ? AND status = ?", orderSn, 0).
			First(&order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return apperr.Newf(apperr.ErrBusinessConflict, "订单已处理或不可取消")
			}
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}

		if err := tx.Model(&order).Update("status", 2).Error; err != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}

		if err := tx.Where("order_id = ?", order.ID).First(&item).Error; err != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}

		return nil
	})

	if err != nil {
		return err
	}
	msg := map[string]interface{}{
		"order_sn":   orderSn,
		"product_id": item.ProductId,
		"num":        item.BuyCount,
		"action":     "ROLLBACK",
	}
	return producer.NotifyInventoryDeduction(seckill.InventoryDeduct, msg)
}

func (r *OrderRepository) FindTimeOrders(ctx context.Context, timeoutMinutes int) ([]*model.Order, error) {
	var orders []*model.Order
	err := r.db.WithContext(ctx).
		Where("status = ? AND create_time < SUBDATE(NOW(), INTERVAL ? MINUTE)", 0, timeoutMinutes).
		Limit(100).Find(&orders).Error
	if err != nil {
		return nil, apperr.Wrap(apperr.ErrServiceUnavailable, err)
	}
	return orders, nil
}

func (r *OrderRepository) GetOrderBySn(ctx context.Context, orderSn string, uid string) (*model.Order, error) {
	var order model.Order
	err := r.db.WithContext(ctx).
		Where("order_sn = ? AND uid = ?", orderSn, uid).
		First(&order).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperr.Newf(apperr.ErrBusinessNotFound, "订单不存在或无权访问")
		}
		return nil, apperr.Wrap(apperr.ErrServiceUnavailable, err)
	}
	return &order, nil
}
