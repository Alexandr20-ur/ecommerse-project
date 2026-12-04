package vk

import (
	"context"
	"ecommerce/pkg/log"
	vkClient "ecommerce/pkg/vk/client"
)

type Service struct {
	logger *log.Logger
	client *vkClient.Client
}

func NewService(logger *log.Logger, client *vkClient.Client) *Service {
	return &Service{
		logger,
		client,
	}
}

func (s *Service) SendMessage(ctx context.Context, userID int, text string) error {
	return nil
}
