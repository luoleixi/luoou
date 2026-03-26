package client

import (
	"context"
	"encoding/json"
	"fmt"
	"luoou/infra-client/common/apperr"
	"net/http"
	"time"
)

type OrderClient struct {
	BaseURL string
	Client  *http.Client
}

func NewOrderClient() *OrderClient {
	return &OrderClient{
		BaseURL: "",
	}
}

type OrderInfo struct {
	OrderSn    string    `json:"order_sn"`
	UID        string    `json:"uid"`
	Amount     float64   `json:"amount"`
	Status     int8      `json:"status"`
	CreateTime time.Time `json:"create_time"`
}

func (c *OrderClient) GetOrderDetails(ctx context.Context, orderSn string, uid string) (*OrderInfo, error) {

	url := fmt.Sprintf("%s/api/v1/orders/%s", c.BaseURL, orderSn)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, apperr.Wrap(apperr.ErrServiceUnavailable, err)
	}
	resp, err := c.Client.Do(req)
	if err != nil {
		return nil, apperr.Newf(apperr.ErrServiceUnavailable, "订单服务连接失败")
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, apperr.Newf(apperr.ErrServiceUnavailable, "订单服务异常")
	}
	if resp.StatusCode == http.StatusNotFound {
		return nil, apperr.Newf(apperr.ErrBusinessNotFound, "订单不存在")
	}

	var result struct {
		Code    int       `json:"code"`
		Data    OrderInfo `json:"data"`
		Message string    `json:"msg"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, apperr.Wrap(apperr.ErrServiceUnavailable, err)
	}

	if result.Data.UID != uid {
		return nil, apperr.Newf(apperr.ErrClientBadParam, "无权支付该订单")
	}

	return &result.Data, nil
}
