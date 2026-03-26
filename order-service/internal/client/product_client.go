package client

import (
	"context"
)

type ProductClient struct {
	BaseURL string
}

type ProductInfo struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Pic   string  `json:"pic"`
}

func NewProductClient() *ProductClient {
	return &ProductClient{
		BaseURL: "",
	}
}

func (c *ProductClient) GetProductInfo(ctx context.Context, pid string) (*ProductInfo, error) {
	return &ProductInfo{ID: pid, Name: "测试商品", Price: 99.0}, nil
}
