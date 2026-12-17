package app

import (
	"ecommerce/internal/auth"
	"ecommerce/internal/jwt"
	"ecommerce/internal/product"
	"ecommerce/pkg/vk/client"

	"github.com/google/wire"
)

// ServiceSet Набор провайдеров, которые переиспользуются
var ServiceSet = wire.NewSet(
	jwt.NewJWTManager,
	vkClient.NewClient,
	auth.NewAuthService,
	product.NewService,
)

type Services struct {
	Auth    *auth.Service
	Product *product.Service
}

func NewServices(
	authService *auth.Service,
	productService *product.Service,
) *Services {
	return &Services{
		Auth:    authService,
		Product: productService,
	}
}
