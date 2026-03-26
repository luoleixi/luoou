package mq

import (
	"context"
	"fmt"
	"github.com/IBM/sarama"
	"log"
)

type Consumer struct {
	group sarama.ConsumerGroup
}

// NewConsumer 初始化消费组
func NewConsumer(cfg Config, groupID string) (*Consumer, error) {
	config := sarama.NewConfig()
	version, err := sarama.ParseKafkaVersion(cfg.KafkaVersion)
	if err != nil {
		return nil, fmt.Errorf("error parsing Kafka version: %w", err)
	}
	config.Version = version

	// 消费者核心配置
	config.Consumer.Offsets.Initial = sarama.OffsetOldest // 从最早开始消费，保证数据完整
	config.Consumer.Return.Errors = true

	cg, err := sarama.NewConsumerGroup(cfg.Brokers, groupID, config)
	if err != nil {
		return nil, fmt.Errorf("failed to create consumer group: %w", err)
	}
	log.Printf("[InfraClient] Consumer created successfully")
	return &Consumer{group: cg}, nil
}

// Start 开始消费消息，需要传入业务逻辑处理器 handler
func (c *Consumer) Start(ctx context.Context, topics []string, handler sarama.ConsumerGroupHandler) {
	go func() {
		for {
			// Consume 会阻塞，直到会话结束或出错
			if err := c.group.Consume(ctx, topics, handler); err != nil {
				log.Printf("[MQ] Error from consumer group: %v", err)
			}
			// 如果 context 被取消，说明需要优雅退出
			if ctx.Err() != nil {
				return
			}
		}
	}()
}

func (c *Consumer) Close() error {
	return c.group.Close()
}
