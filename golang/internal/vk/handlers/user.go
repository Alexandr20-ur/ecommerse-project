package handlers

import (
	"ecommerce/internal/vk/services"
	"ecommerce/pkg/log"
)

type UserHandler struct {
	logger      *log.Logger
	userService *services.UserService
}

func NewUserHandler(logger *log.Logger, userService *services.UserService) *UserHandler {
	return &UserHandler{
		logger:      logger,
		userService: userService,
	}
}
