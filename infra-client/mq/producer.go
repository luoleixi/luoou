package mq

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/IBM/sarama"
	"log"
)

type Producer struct {
	client sarama.SyncProducer
}

// NewProducer 初始化同步生产者
func NewProducer(cfg Config) (*Producer, error) {
	config := sarama.NewConfig()

	if cfg.ClientID != "" {
		config.ClientID = cfg.ClientID
	} else {
		config.ClientID = "seckill-order-producer" // 给一个默认值
	}

	version, err := sarama.ParseKafkaVersion(cfg.KafkaVersion)
	if err != nil {
		return nil, fmt.Errorf("error parsing Kafka version: %w", err)
	}
	config.Version = version

	// 秒杀场景核心配置
	config.Producer.RequiredAcks = cfg.RequiredAcks // 保证不丢消息
	config.Producer.Return.Successes = true         // 同步生产者必须开启
	config.Producer.Idempotent = true               // 开启幂等性，防止重复投递
	config.Net.MaxOpenRequests = 1
	config.Net.DialTimeout = cfg.Timeout
	p, err := sarama.NewSyncProducer(cfg.Brokers, config)

	if err != nil {
		return nil, fmt.Errorf("failed to create sync producer: %w", err)
	}
	log.Printf("[InfraClient] Producer created successfully.")
	return &Producer{client: p}, nil
}

// Publish 发送通用消息
func (p *Producer) Publish(ctx context.Context, topic, key string, value interface{}) error {
	bytes, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal message: %w", err)
	}

	msg := &sarama.ProducerMessage{
		Topic: topic,
		Key:   sarama.StringEncoder(key),
		Value: sarama.ByteEncoder(bytes),
	}
	_, _, err = p.client.SendMessage(msg)
	return err
}

func (p *Producer) Close() error {
	return p.client.Close()
}

func (p *Producer) SendSeckillOrder(topic string, msg map[string]interface{}) error {
	orderSn, _ := msg["order_sn"].(string)
	return p.Publish(context.Background(), topic, orderSn, msg)
}

func (p *Producer) NotifyInventoryDeduction(topic string, msg map[string]interface{}) error {
	productID, _ := msg["product_id"].(string)
	return p.Publish(context.Background(), topic, productID, msg)
}

func (p *Producer) SendTransaction(topic string, msg map[string]interface{}) error {
	transactionSn, _ := msg["transaction_sn"].(string)
	return p.Publish(context.Background(), topic, transactionSn, msg)
}
