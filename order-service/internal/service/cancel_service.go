package service

import (
	"github.com/gin-gonic/gin"
	"luoou/infra-client/common/apperr"
)

func (s *OrderService) CancelOrder(c *gin.Context, uid string, orderSn string) error {
	order, err := s.repo.GetOrderBySn(c, orderSn, uid)
	if err != nil {
		return apperr.Newf(apperr.ErrBusinessNotFound, "订单不存在")
	}
	if order.UID != uid {
		return apperr.Newf(apperr.ErrClientBadParam, "无权操作此订单")
	}
	if order.Status != 0 {
		return apperr.Newf(apperr.ErrClientBadParam, "当前订单状态不可取消")
	}

	if err := s.repo.RollbackOrder(c, orderSn, s.producer, s.seckill); err != nil {
		return err
	}

	if order.OrderSn[0:2] == "se" {
		if err := s.SecRollback(c, order); err != nil {
			return err
		}
	}
	return nil
}
