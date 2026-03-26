package utils

import (
	"github.com/bwmarrin/snowflake"
	"log"
)

var node *snowflake.Node

func InitIdGenerator(nodeID int64) {
	var err error
	node, err = snowflake.NewNode(nodeID)
	if err != nil {
		log.Fatalf("Failed to init snowflake node: %v", err)
	}
}

func GenerateOrderId() string {
	return node.Generate().String()
}

func GenerateOrderSn() string {
	return "or" + node.Generate().String()
}

func GenerateSeckillOrderSn() string {
	return "se" + node.Generate().String()
}

func GenerateOrderItemId() string {
	return "it" + node.Generate().String()
}
