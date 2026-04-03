package service

import (
	"context"
	"luoou/infra-client/common/apperr"
	"luoou/payment-service/internal/client"
	"luoou/payment-service/internal/model"
	"luoou/payment-service/internal/repository"
	"luoou/payment-service/internal/utils"
	"time"
)

type PaymentService struct {
	repo        *repository.PaymentRepository
	OrderClient *client.OrderClient
	alipaySvc   *AlipayService
}

type PayInitiateReq struct {
	OrderSn       string `json:"order_sn" binding:"required"`
	PaymentMethod int8   `json:"payment_method" binding:"required"`
}

type PayInitiateResp struct {
	PaymentID string `json:"payment_id"`
	PayURL    string `json:"pay_url"`
}

func NewPaymentService(repo *repository.PaymentRepository, alipaySvc *AlipayService, orderClient *client.OrderClient) *PaymentService {
	return &PaymentService{
		repo:        repo,
		alipaySvc:   alipaySvc,
		OrderClient: orderClient,
	}
}

func (s *PaymentService) InitiatePay(ctx context.Context, req *PayInitiateReq, uid string) (*PayInitiateResp, error) {
	order, err := s.OrderClient.GetOrderDetails(ctx, req.OrderSn, uid)
	if err != nil {
		return nil, apperr.Newf(apperr.ErrBusinessNotFound, "获取订单失败")
	}
	if order.Status != 0 {
		return nil, apperr.Newf(apperr.ErrBusinessConflict, "订单当前状态不可支付")
	}

	transaction := &model.PaymentTransaction{
		ID:                utils.GeneratePaymentId(),
		OrderSn:           order.OrderSn,
		UID:               uid,
		PaymentMethod:     int8(req.PaymentMethod),
		TransactionStatus: 0,
		Amount:            order.Amount,
	}
	now := time.Now()
	expirTime := order.CreateTime.Add(15 * time.Minute)
	remainingSeconds := expirTime.Sub(now).Seconds()
	if remainingSeconds <= 0 {
		return nil, apperr.Newf(apperr.ErrBusinessConflict, "订单已超过15分钟支付时限，请重新下单")
	}

	transaction, err = s.repo.CreateTransaction(ctx, transaction)
	if err != nil {
		return nil, err
	}
	//对接第三方支付
	payURL, err := s.alipaySvc.GeneratePayURL(ctx, transaction, order)

	if err != nil {
		return nil, err
	}

	return &PayInitiateResp{
		PaymentID: transaction.ID,
		PayURL:    payURL,
	}, nil
}
