package services

import (
	"context"
	"ecommerce/pkg/vk/dto"
)

type ActService struct {
	*BaseService
}

func NewActService() *ActService {
	return &ActService{

	}
}


// handleShowActs - Отображаем список актов
func (s *ActService) handleShowActs(ctx context.Context, msg dto.MessageDetails) error {
	// Здесь вы бы достали акты из БД и отправили их
	return s.SendMessage(ctx, msg.FromID, msg.PeerID, "Загружаю историю актов...", nil)
}
