package service

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"log"
	"luoou/infra-client/common/apperr"
	"luoou/infra-client/mq"
	"luoou/order-service/config"
	"luoou/order-service/internal/client"
	"luoou/order-service/internal/model"
	"luoou/order-service/internal/repository"
	"luoou/order-service/internal/utils"
	"sync"
	"time"
)

type OrderService struct {
	repo          *repository.OrderRepository
	producer      *mq.Producer
	seckill       *config.Seckill
	productClient *client.ProductClient
}

func NewOrderService(repo *repository.OrderRepository, producer *mq.Producer, seckill *config.Seckill, productClient *client.ProductClient) *OrderService {
	return &OrderService{
		repo:          repo,
		producer:      producer,
		seckill:       seckill,
		productClient: productClient,
	}
}

type CreateOrderRequest struct {
	UID              string `json:"uid"`
	ProductID        string `json:"product_id"`
	BuyCount         int    `json:"buy_count"`
	ConsigneeName    string `json:"consignee_name"`
	ConsigneePhone   string `json:"consignee_phone"`
	ConsigneeAddress string `json:"consignee_address"`
}

func (s *OrderService) CreateOrder(c context.Context, req *CreateOrderRequest) (string, error) {
	pInfo, err := s.productClient.GetProductInfo(c, req.ProductID)
	if err != nil {
		return "", apperr.Newf(apperr.ErrClientBadParam, "商品信息不存在")
	}

	orderId := utils.GenerateOrderId()
	orderSn := utils.GenerateOrderSn()
	orderItemId := utils.GenerateOrderItemId()
	totalAmount := pInfo.Price * float64(req.BuyCount)

	order := &model.Order{
		ID:               orderId,
		OrderSn:          orderSn,
		UID:              req.UID,
		TotalAmount:      totalAmount,
		Status:           0,
		ConsigneeName:    req.ConsigneeName,
		ConsigneePhone:   req.ConsigneePhone,
		ConsigneeAddress: req.ConsigneeAddress,
	}
	orderItem := &model.OrderItem{
		ID:              orderItemId,
		OrderId:         orderId,
		ProductId:       pInfo.ID,
		ProductName:     pInfo.Name,
		ProductPrice:    pInfo.Price,
		BuyCount:        int64(req.BuyCount),
		ItemTotalAmount: totalAmount,
	}

	return order.OrderSn, s.repo.CreateOrder(c, order, orderItem, s.producer, s.seckill)
}

type SeckillOrderRequest struct {
	UID              string `json:"uid"`
	ConsigneeName    string `json:"consignee_name"`
	ConsigneePhone   string `json:"consignee_phone"`
	ConsigneeAddress string `json:"consignee_address"`
	PromoID          string `json:"promo_id"`
	Token            string `json:"token"`
}

var localPromoCache sync.Map

func (s *OrderService) getPromoConfig(c context.Context, promoID string) (map[string]string, error) {
	if val, ok := localPromoCache.Load(promoID); ok {
		return val.(map[string]string), nil
	}
	promoKey := fmt.Sprintf("seckill:promo:%s", promoID)
	info, err := s.repo.Rdb.RDB.HGetAll(c, promoKey).Result()
	if err == nil && len(info) > 0 {
		localPromoCache.Store(promoID, info)
	}
	return info, err
}

func (s *OrderService) CreateSeckillOrder(c context.Context, req *SeckillOrderRequest) (string, error) {
	//Token 验证
	tokenKey := fmt.Sprintf("seckill:url_token:%s:%s", req.UID, req.PromoID)
	savedToken, err := s.repo.Rdb.RDB.Get(c, tokenKey).Result()
	if err != nil || savedToken != req.Token {
		return "", apperr.Newf(apperr.ErrAuthUnauthorized, "非法请求")
	}

	//

	//Redis 预减库存
	promoInfo, err := s.getPromoConfig(c, req.PromoID)
	if err != nil {
		return "", apperr.Newf(apperr.ErrAuthUnauthorized, "获取商品信息失败")
	}

	//活动时间区间校验
	now := time.Now().Unix()
	startTime := utils.StrToInt64(promoInfo["start_time"])
	endTime := utils.StrToInt64(promoInfo["end_time"])
	if now < startTime {
		return "", apperr.Newf(apperr.ErrBusinessConflict, "秒杀活动尚未开始")
	}
	if now > endTime {
		return "", apperr.Newf(apperr.ErrBusinessConflict, "秒杀活动已经结束")
	}
	//Redis 预减库存
	stockKey := fmt.Sprintf("seckill:stock:%s", req.PromoID)
	boughtKey := fmt.Sprintf("seckill:bought_list:%s", req.PromoID)
	result, err := s.repo.Rdb.DecrStock(c, stockKey, boughtKey, req.UID, now, startTime, endTime)
	if err != nil {
		return "", apperr.Newf(apperr.ErrInternalSystem, "系统繁忙")
	}
	if result == -1 {
		return "", apperr.Newf(apperr.ErrClientBadParam, "您已参加过此活动，请勿重复下单")
	}
	if result == 0 {
		return "", apperr.Newf(apperr.ErrClientBadParam, "活动商品已售罄")
	}
	if result == -2 {
		return "", apperr.Newf(apperr.ErrBusinessConflict, "活动已结束")
	}
	orderId := utils.GenerateOrderId()
	orderSn := utils.GenerateSeckillOrderSn()
	//获取单价，计算总价

	msg := map[string]interface{}{
		"uid":               req.UID,
		"promo_id":          req.PromoID,
		"order_id":          orderId,
		"order_sn":          orderSn,
		"product_id":        promoInfo["product_id"],
		"product_price":     promoInfo["product_price"],
		"product_name":      promoInfo["product_name"],
		"buy_count":         1,
		"item_total_amount": promoInfo["product_price"],
		"consignee_name":    req.ConsigneeName,
		"consignee_phone":   req.ConsigneePhone,
		"consignee_address": req.ConsigneeAddress,
	}

	//异步发送消息
	if err := s.producer.SendSeckillOrder(s.seckill.OrderTopic, msg); err != nil {
		log.Printf("[CRITICAL] MQ send failed for order %s: %v", orderSn, err)
		_, err := s.repo.Rdb.IncrStock(c, stockKey, boughtKey, req.UID)
		if err != nil {
			log.Printf("[CRITICAL]%s:%s,%s 订单回滚失败 : %v", req.PromoID, orderSn, req.UID, err)
			return "", apperr.Newf(apperr.ErrInternalSystem, "订单回滚失败")
		}

		return "", apperr.Newf(apperr.ErrInternalSystem, "服务器繁忙，请稍后查看订单结果")
	}

	s.repo.Rdb.RDB.Del(c, tokenKey)
	return orderSn, err
}

func (s *OrderService) GetSeckillResult(c context.Context, orderSn string, uid string) (map[string]interface{}, error) {
	resultKey := fmt.Sprintf("seckill:order_status:%s", orderSn)
	val, err := s.repo.Rdb.RDB.Get(c, resultKey).Result()
	if err == redis.Nil {
		status := utils.StrToInt64(val)
		switch status {
		case 1:
			return map[string]interface{}{"status": 1, "msg": "抢购成功", "order_sn": orderSn}, nil
		case -1:
			return map[string]interface{}{"status": -1, "msg": "抢购失败，商品已被抢光"}, nil
		case 0:
			return map[string]interface{}{"status": 0, "msg": "排队中..."}, nil
		}
	}
	order, err := s.repo.GetOrderBySn(c, orderSn, uid)
	if err != nil && order != nil {
		if order.Status == 1 {
			return map[string]interface{}{"status": 1, "msg": "抢购成功", "order_sn": orderSn}, nil
		}
		return map[string]interface{}{"status": 1, "msg": "订单已处理", "order_sn": orderSn}, nil
	}
	return map[string]interface{}{"status": 0, "msg": "正在挤进服务器..."}, nil
}
