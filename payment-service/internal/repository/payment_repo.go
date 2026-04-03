package repository

import (
	"context"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"luoou/infra-client/common/apperr"
	"luoou/infra-client/mq"
	"luoou/payment-service/config"
	"luoou/payment-service/internal/model"
	"time"
)

type PaymentRepository struct {
	db       *gorm.DB
	producer *mq.Producer
	payment  *config.Payment
}

func NewPaymentRepository(db *gorm.DB, producer *mq.Producer, payment *config.Payment) *PaymentRepository {
	return &PaymentRepository{
		db:       db,
		producer: producer,
		payment:  payment,
	}
}

func (r *PaymentRepository) CreateTransaction(ctx context.Context, transaction *model.PaymentTransaction) (*model.PaymentTransaction, error) {
	// 使用 Clause 实现 "存在即获取，不存在即创建" 的原子操作
	// OnConflict 定义了当 order_sn 冲突时，不执行插入操作
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "order_sn"}},
			DoNothing: true,
		}).
		Create(transaction).Error

	if err != nil {
		return nil, apperr.Wrap(apperr.ErrServiceUnavailable, err)
	}
	err = r.db.WithContext(ctx).Where("order_sn = ?", transaction.OrderSn).First(transaction).Error
	return transaction, err
}

func (r *PaymentRepository) CreateTransactionWithMQ(ctx context.Context, trans *model.PaymentTransaction, msg map[string]interface{}) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 1. 记录支付交易流水
		result := tx.Model(&model.PaymentTransaction{}).
			Where("order_sn = ? AND transaction_status = ?", trans.OrderSn, 0).
			Updates(map[string]interface{}{
				"transaction_sn":     trans.TransactionSn,
				"transaction_status": 1, // 成功
				"callback_time":      time.Now(),
			})
		if result.Error != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, result.Error)
		}

		if result.RowsAffected == 0 {
			// 先查一下现在的状态
			var current model.PaymentTransaction
			tx.Where("order_sn = ?", trans.OrderSn).First(&current)
			if current.TransactionStatus == 1 {
				return nil // 已经处理过了，直接成功返回
			}
			return apperr.Newf(apperr.ErrBusinessNotFound, "交易记录不存在或状态异常")
		}

		// 2. 执行传入的发送 MQ 闭包逻辑
		// 如果 MQ 发送失败，事务会回滚，确保流水记录与状态变更通知一致
		if err := r.producer.SendTransaction(r.payment.PaymentTopic, msg); err != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}
		return nil
	})
}

func (r *PaymentRepository) CreateRefundRecord(ctx context.Context, refundRecord *model.RefundRecord) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(refundRecord).Error; err != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}
		return tx.Model(&model.PaymentTransaction{}).
			Where("order_sn = ?", refundRecord.OrderSn).
			Update("transaction_status", 3).Error
	})
}

func (r *PaymentRepository) UpdateRefundStatus(ctx context.Context, refundSn string, status int8) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var refund model.RefundRecord
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where("refund_sn = ?", refundSn).First(&refund).Error; err != nil {
			return apperr.Wrap(apperr.ErrServiceUnavailable, err)
		}

		if refund.RefundStatus == status {
			return nil
		}

		updateData := map[string]interface{}{
			"refund_status": status,
		}
		if status == 1 || status == 2 {
			updateData["finish_time"] = time.Now()
		}

		if err := tx.Model(&model.RefundRecord{}).
			Where("refund_sn = ?", refundSn).
			Updates(updateData).Error; err != nil {
			return err
		}

		// 4. 联动更新：如果退款成功，修改交易表状态为 4-已退款
		if status == 1 {
			// transaction_status: 3-退款中 -> 4-已退款
			err := tx.Model(&model.PaymentTransaction{}).
				Where("order_sn = ?", refund.OrderSn).
				Update("transaction_status", 4).Error
			if err != nil {
				return err
			}
		} else if status == 2 {
			// 如果退款失败，将交易状态改回 1-支付成功，方便后续人工介入或重新发起
			err := tx.Model(&model.PaymentTransaction{}).
				Where("order_sn = ?", refund.OrderSn).
				Update("transaction_status", 1).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
}
