package service

import (
	"context"
	"fmt"
	"github.com/smartwalle/alipay/v3"
	"log"
	"luoou/infra-client/common/apperr"
	"luoou/infra-client/mq"
	"luoou/payment-service/config"
	"luoou/payment-service/internal/client"
	"luoou/payment-service/internal/model"
	"luoou/payment-service/internal/repository"
	"luoou/payment-service/internal/utils"
	"net/http"
	"net/url"
	"time"
)

type AlipayService struct {
	alipayclient *alipay.Client
	conf         *config.AlipayConfig
	orderClient  *client.OrderClient
	producer     *mq.Producer
	repo         *repository.PaymentRepository
	httpClient   *http.Client
}

func NewAlipayService(conf *config.AlipayConfig, orderClient *client.OrderClient, repo *repository.PaymentRepository) *AlipayService {
	client, err := alipay.New(conf.AppID, conf.PrivateKey, false)
	if err != nil {
		log.Printf("[AlipayService]初始化客户端失败: %s \n", err)
		return nil
	}

	if err := client.LoadAliPayPublicKey(conf.PublicKey); err != nil {
		log.Printf("[AlipayService]加载公钥失败:%s\n", err)
		return nil
	}

	return &AlipayService{
		alipayclient: client,
		conf:         conf,
		orderClient:  orderClient,
		repo:         repo,
	}
}

func (s *AlipayService) GeneratePayURL(ctx context.Context, tx *model.PaymentTransaction, order *client.OrderInfo) (string, error) {
	var p = alipay.TradePagePay{}
	p.NotifyURL = s.conf.NotifyUrl
	p.Subject = fmt.Sprintf("订单支付：%s", tx.OrderSn)
	p.ProductCode = "FAST_INSTANT_TRADE_PAY"
	now := time.Now()
	expirTime := order.CreateTime.Add(15 * time.Minute)
	remainingSeconds := expirTime.Sub(now).Seconds()
	if remainingSeconds <= 0 {
		return "", apperr.Newf(apperr.ErrBusinessConflict, "订单已超过15分钟支付时限，请重新下单")
	}
	p.TimeExpire = order.CreateTime.Add(15 * time.Minute).Format("2006-01-02 15:04:05")

	url, err := s.alipayclient.TradePagePay(p)
	if err != nil {
		return "", err
	}
	return url.String(), nil
}

func (s *AlipayService) HandleNotify(ctx context.Context, notifyData map[string]string, uid string) error {
	values := url.Values{}
	for k, v := range notifyData {
		values.Set(k, v)
	}
	if err := s.alipayclient.VerifySign(ctx, values); err != nil {
		return apperr.Newf(apperr.ErrAuthUnauthorized, "验签失败，非法请求")
	}
	orderSn := notifyData["out_trade_no"]
	tradeNo := notifyData["trade_no"]
	tradeStatus := notifyData["trade_status"]
	callbackAmount := utils.ToFloat64(notifyData["total_amount"])
	order, err := s.orderClient.GetOrderDetails(ctx, orderSn, uid)
	if err != nil || order == nil {
		log.Printf("[AlipayService]: 订单不存在，执行退款逻辑: %s\n", orderSn)
		s.execAutoRefund(ctx, orderSn, tradeNo, callbackAmount, "订单不存在")
		return nil
	}

	if order.Amount != callbackAmount {
		log.Printf("[AlipayService]: 金额不一致，库:%v, 回调:%v\n", order.Amount, callbackAmount)
		s.execAutoRefund(ctx, orderSn, tradeNo, callbackAmount, "金额篡改风险")
		return nil
	}

	// 3. 订单状态判定 (已取消状态执行退款)
	if order.Status == 4 {
		log.Printf("[AlipayService]: 订单 %s 已取消，执行自动退款\n", orderSn)
		s.execAutoRefund(ctx, orderSn, tradeNo, callbackAmount, "订单已取消")
		return nil
	}

	// 4. 幂等性检查 (已支付状态直接返回)
	if order.Status != 0 {
		return nil
	}

	if tradeStatus == "TRADE_SUCCESS" || tradeStatus == "TRADE_FINISHED" {
		trans := &model.PaymentTransaction{
			ID:                "",
			OrderSn:           orderSn,
			TransactionSn:     tradeNo,
			TransactionStatus: 1,
			Amount:            callbackAmount,
			CallbackTime:      time.Now(),
		}

		//异步通知 order-service 模块订单状态修改
		msg := map[string]interface{}{
			"order_sn":       orderSn,
			"status":         1, // 修改为：待发货
			"pay_time":       time.Now().Format("2006-01-02 15:04:05"),
			"transaction_sn": tradeNo,
		}
		if err := s.repo.CreateTransactionWithMQ(ctx, trans, msg); err != nil {
			log.Printf("[CRITICAL]: 支付流水入库或发送 MQ 失败: %v\n", err)
			return apperr.Newf(apperr.ErrInternalSystem, "系统繁忙")
		}
	}
	return nil
}

func (s *AlipayService) execAutoRefund(ctx context.Context, orderSn, tradeNo string, callbackAmount float64, reason string) {
	refundSn := utils.GenerateRefundSn()
	refund := &model.RefundRecord{
		ID:                   utils.GeneratePaymentId(),
		OrderSn:              orderSn,
		RefundSn:             refundSn,
		PaymentTransactionSn: tradeNo,
		RefundAmount:         callbackAmount,
		RefundStatus:         0,
	}
	s.repo.CreateRefundRecord(ctx, refund)
	go func() {
		err := s.InitateRefund(context.Background(), refundSn, callbackAmount, tradeNo, reason)
		status := int8(1)
		if err != nil {
			log.Printf("调用第三方退款接口失败: %v", err)
			status = 2
		}
		s.repo.UpdateRefundStatus(context.Background(), refundSn, status)
	}()
}

func (s *AlipayService) InitateRefund(ctx context.Context, refundSn string, amount float64, tradeNo string, reason string) error {
	var p = alipay.TradeRefund{}
	p.TradeNo = tradeNo
	p.RefundAmount = fmt.Sprintf("%.2f", amount) // 确保金额保留两位小数
	p.OutRequestNo = refundSn
	p.RefundReason = reason

	rsp, err := s.alipayclient.TradeRefund(ctx, p)
	if err != nil {
		return apperr.Wrap(apperr.ErrServiceUnavailable, err)
	}

	if rsp.Code != "10000" {
		log.Printf("[Alipay-Refund] 业务失败: Code=%s, Msg=%s, SubMsg=%s",
			rsp.Code, rsp.Msg, rsp.SubMsg)
		return apperr.Newf(apperr.ErrBusinessConflict, "退款失败: %s", rsp.SubMsg)
	}
	return nil
}
