package mq

import (
	"github.com/IBM/sarama"
	"time"
)

// KafkaConfig 定义了初始化 Sarama 客户端所需的配置
type Config struct {
	Brokers      []string            `mapstructure:"brokers"`       // Kafka Broker 地址列表 (e.g., ["kafka:9092"])
	ClientID     string              `mapstructure:"client_id"`     // 客户端唯一 ID
	KafkaVersion string              `mapstructure:"kafka_version"` // Kafka Cluster 版本 (e.g., "2.6.0")
	Timeout      time.Duration       `mapstructure:"timeout"`       // 连接超时时间
	RequiredAcks sarama.RequiredAcks `mapstructure:"required_acks"` // 生产者的确认机制
}
