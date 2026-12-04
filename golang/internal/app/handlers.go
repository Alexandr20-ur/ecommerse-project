package app

import (
	"ecommerce/internal/auth"
	"ecommerce/internal/http"
	"ecommerce/internal/product"
	"ecommerce/internal/vk"
)

func newHandlers(auth *auth.Handler, product *product.Handler, vk *vk.Handler) *http.Handlers {
	return &http.Handlers{
		Auth:    auth,
		Product: product,
		Vk:      vk,
	}
}
