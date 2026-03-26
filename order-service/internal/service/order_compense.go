package service

import (
	"context"
	"fmt"
	"log"
	"luoou/infra-client/common/apperr"
	"luoou/order-service/internal/model"
)

func (s *OrderService) CleanTimeOrders(ctx context.Context) {
	orders, err := s.repo.FindTimeOrders(ctx, 15)
	if err != nil {
		log.Println("[Compense] 扫描超时订单失败: %v", err)
		return
	}

	for _, order := range orders {
		log.Printf("[Compense] 正在处理超时订单: %s", order.OrderSn)
		err := s.handleOrderRollback(ctx, order)
		if err != nil {
			log.Printf("[Compense] 订单 %s 回滚失败: %v", order.OrderSn, err)
			continue
		}
	}
}

func (s *OrderService) handleOrderRollback(ctx context.Context, order *model.Order) error {
	err := s.repo.RollbackOrder(ctx, order.OrderSn, s.producer, s.seckill)
	if err != nil {
		return err
	}

	if order.OrderSn[0:2] == "se" {
		if err := s.SecRollback(ctx, order); err != nil {
			return err
		}
	}
	return nil
}

func (s *OrderService) SecRollback(ctx context.Context, order *model.Order) error {
	promoID := order.PromoID
	stockKey := fmt.Sprintf("seckill:stock:%s", promoID)
	boughtKey := fmt.Sprintf("seckill:bought_list:%s", promoID)

	pipe := s.repo.Rdb.RDB.Pipeline()
	pipe.Incr(ctx, stockKey)
	pipe.SRem(ctx, boughtKey, order.UID)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return apperr.Newf(apperr.ErrInternalSystem, "[Compense] Redis 补偿失败")
	}
	return nil
}
