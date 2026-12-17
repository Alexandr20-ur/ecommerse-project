package vkClient

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// authTransport обертка, которая каждый раз добавляет токен в запрос
type authTransport struct {
	token string
	next  http.RoundTripper
}

func (t *authTransport) RoundTrip(req *http.Request) (resp *http.Response, err error) {
	req.Header.Set("Authorization", "Bearer "+t.token)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return t.next.RoundTrip(req)
}

// Client Клиент для общения с апи вк
type Client struct {
	httpClient  *http.Client
	baseURL     string
	accessToken string
	apiVersion  string
	vkApiToken  string
	groupID     int
	logger      *log.Logger
}

// NewClient Конструктор клиента
func NewClient(config *config.VKConfig, logger *log.Logger) *Client {
	baseTransport := http.DefaultTransport
	customTransport := &authTransport{
		token: config.VKApiToken,
		next:  baseTransport,
	}

	httpClient := &http.Client{
		Timeout:   10 * time.Second,
		Transport: customTransport,
	}
	return &Client{
		httpClient:  httpClient,
		baseURL:     config.VKApiEndpoint,
		apiVersion:  config.VKApiVersion,
		accessToken: config.AccessToken,
		vkApiToken:  config.VKApiToken,
		groupID:     config.GroupID,
		logger:      logger,
	}
}

// Call выполняет метод VK API и возвращает сырой ответ
func (c *Client) Call(ctx context.Context, method string, params dto.MessageParams) error {

	encoded := params.Encode()
	body, err := c.do(ctx, method, encoded)

	if err != nil {
		return err
	}

	c.logger.Info(string(body))

	var message dto.SendMessageResponse
	err = json.Unmarshal(body, &message)
	if err != nil {
		return err
	}

	return nil
}

// CallEvent - отправка ответа на callback-событие (messages.sendMessageEventAnswer).
func (c *Client) CallEvent(ctx context.Context, method string, params dto.SendMessageEventAnswer) error {
	encoded := params.Encode()
	c.logger.Info("CallEvent params: " + encoded)

	body, err := c.do(ctx, method, encoded)
	if err != nil {
		return err
	}

	c.logger.Info(string(body))

	var apiResp struct {
		Response json.RawMessage `json:"response"`
		Error    *struct {
			Code int    `json:"error_code"`
			Msg  string `json:"error_msg"`
		} `json:"error"`
	}
	if err = json.Unmarshal(body, &apiResp); err != nil {
		return err
	}
	if apiResp.Error != nil {
		return fmt.Errorf("vk api error %d: %s", apiResp.Error.Code, apiResp.Error.Msg)
	}

	return nil
}

func (c *Client) GetUser(ctx context.Context, userID int) (*dto.UserVk, error) {
	params := url.Values{}
	params.Set("user_ids", strconv.Itoa(userID))
	params.Set("fields", "contacts, city")
	params.Set("v", c.apiVersion)
	encoded := params.Encode()

	c.logger.Info("Отправляем: " + encoded) // Смотрим в консоль

	body, err := c.do(ctx, "users.get", encoded)

	if err != nil {
		return nil, err
	}

	c.logger.Info(string(body))

	var resp struct {
		Response []dto.UserVk `json:"response"`
	}
	err = json.Unmarshal(body, &resp)

	if err != nil {
		return nil, err
	}

	return &resp.Response[0], nil
}

// do выполняет POST запрос и возвращает сырые байты ответа
func (c *Client) do(ctx context.Context, method string, encodedParams string) ([]byte, error) {
	fullURL := c.baseURL + method

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		fullURL,
		strings.NewReader(encodedParams),
	)
	if err != nil {
		return nil, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	// Полезно логировать здесь, чтобы не дублировать логирование в каждом методе
	c.logger.Info("Ответ от VK: " + string(body))

	return body, nil
}
