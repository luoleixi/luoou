package utils

import (
	"github.com/bwmarrin/snowflake"
	"log"
)

var node *snowflake.Node

// InitIdGenerator 初始化雪花算法节点
func InitIdGenerator(nodeID int64) {
	var err error
	node, err = snowflake.NewNode(nodeID)
	if err != nil {
		log.Fatalf("Failed to init snowflake node: %v", err)
	}
}

// GeneratePaymentId 生成支付记录 ID
func GeneratePaymentId() string {
	return "pay" + node.Generate().String()
}

// GenerateRefundSn 生成退款单号
func GenerateRefundSn() string {
	return "re" + node.Generate().String()
}
