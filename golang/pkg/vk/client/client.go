package vkClient

import (
	"context"
	"ecommerce/internal/config"
	"encoding/json"
	"net/http"
	"time"
)

// Client Клиент для общения с апи вк
type Client struct {
	httpClient  *http.Client
	baseURL     string
	accessToken string
	apiVersion  string
}

// NewClient Конструктор клиента
func NewClient(config *config.VKConfig) *Client {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	return &Client{
		httpClient:  httpClient,
		baseURL:     config.VKApiEndpoint,
		apiVersion:  config.VKApiVersion,
		accessToken: config.AccessToken,
	}
}

// Call выполняет метод VK API и возвращает сырой ответ
func (c *Client) Call(ctx context.Context, method string, params map[string]string) (json.RawMessage, error) {

	return json.Marshal("sadasdad")
}
