package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/IBM/sarama"
	"log"
	"luoou/infra-client/mq"
	"luoou/order-service/config"
	"luoou/order-service/internal/model"
	"luoou/order-service/internal/repository"
	"luoou/order-service/internal/utils"
	"strconv"
	"time"
)

type SeckillOrderConsumer struct {
	repo     *repository.OrderRepository
	producer *mq.Producer    // 新增
	seckill  *config.Seckill // 新增
}

func NewSeckillOrderConsumer(repo *repository.OrderRepository, pro *mq.Producer, sec *config.Seckill) *SeckillOrderConsumer {
	return &SeckillOrderConsumer{
		repo:     repo,
		producer: pro,
		seckill:  sec,
	}
}

func (h *SeckillOrderConsumer) Setup(sarama.ConsumerGroupSession) error   { return nil }
func (h *SeckillOrderConsumer) Cleanup(sarama.ConsumerGroupSession) error { return nil }
func (h *SeckillOrderConsumer) ConsumeClaim(session sarama.ConsumerGroupSession, claim sarama.ConsumerGroupClaim) error {
	ctx := context.Background()
	for msg := range claim.Messages() {
		log.Printf("收到秒杀订单消息: Topic=%s, Partition=%d, Offset=%d", msg.Topic, msg.Partition, msg.Offset)
		var data map[string]interface{}
		if err := json.Unmarshal(msg.Value, &data); err != nil {
			log.Println("消息解析失败：%v", err)
			session.MarkMessage(msg, "")
			continue
		}

		//redis 检查消息是否回滚
		promoID := data["promoID"].(string)
		uid := data["uid"].(string)
		orderSn := data["orderSn"].(string)
		boughtKey := fmt.Sprintf("seckill:bought_list:%s", promoID)
		isMember, err := h.repo.Rdb.RDB.SIsMember(ctx, boughtKey, uid).Result()
		if err != nil {
			log.Printf("Redis 查询失败 : %v", err)
			continue
		}
		if !isMember {
			log.Printf("发现无效抢购消息 (已在 Redis 回滚): UID=%s, OrderSn=%s", uid, orderSn)
			session.MarkMessage(msg, "")
			continue
		}

		log.Printf("收到原始消息体: %#v", msg)
		if err := h.persistOrder(context.Background(), data); err != nil {
			log.Println("订单持久化失败", err)
			h.repo.Rdb.RDB.Set(ctx, "seckill:order_status:"+orderSn, -1, time.Minute*30)
			continue
		}
		h.repo.Rdb.RDB.Set(ctx, "seckill:order_status:"+orderSn, 1, time.Minute*30)
		inventoryMsg := map[string]interface{}{
			"order_sn":   data["order_sn"],
			"product_id": data["product_id"],
			"num":        data["buy_count"],
		}

		if err := h.producer.NotifyInventoryDeduction(h.seckill.InventoryDeduct, inventoryMsg); err != nil {
			log.Println("[ERROR]通知库存模块失败: %v", err)
		}

		session.MarkMessage(msg, "")
	}
	return nil
}

func ToFloat64(val interface{}) float64 {
	switch v := val.(type) {
	case float64:
		return v
	case string:
		f, _ := strconv.ParseFloat(v, 64)
		return f
	case int:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return 0.0
	}
}

func ToInt64(val interface{}) int64 {
	switch v := val.(type) {
	case float64:
		return int64(v)
	case string:
		i, _ := strconv.ParseInt(v, 10, 64)
		return i
	case int:
		return int64(v)
	case int64:
		return v
	default:
		return 0
	}
}

func (h *SeckillOrderConsumer) persistOrder(c context.Context, data map[string]interface{}) error {
	order := &model.Order{
		ID:               data["order_id"].(string),
		PromoID:          data["promo_id"].(string),
		UID:              data["uid"].(string),
		OrderSn:          data["order_sn"].(string),
		Status:           0,
		TotalAmount:      ToFloat64(data["item_total_amount"]),
		PayAmount:        ToFloat64(data["item_total_amount"]),
		ConsigneeName:    data["consignee_name"].(string),
		ConsigneePhone:   data["consignee_phone"].(string),
		ConsigneeAddress: data["consignee_address"].(string),
	}

	orderItem := &model.OrderItem{
		ID:              utils.GenerateOrderItemId(),
		OrderId:         data["order_id"].(string),
		ProductId:       data["product_id"].(string),
		ProductName:     data["product_name"].(string),
		ProductPrice:    ToFloat64(data["product_price"]),
		BuyCount:        ToInt64(data["buy_count"]),
		ItemTotalAmount: ToFloat64(data["item_total_amount"]),
	}

	return h.repo.CreateSeckillOrderTransaction(c, order, orderItem)
}
