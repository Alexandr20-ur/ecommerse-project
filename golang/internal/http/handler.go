package http

import (
	"ecommerce/internal/auth"
	"ecommerce/internal/product"
	"ecommerce/internal/vk"
)

type Handlers struct {
	Auth    *auth.Handler
	Product *product.Handler
	Vk      *vk.Handler
}
