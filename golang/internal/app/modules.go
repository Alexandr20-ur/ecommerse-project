package app

import (
	"ecommerce/internal/auth"
	"ecommerce/internal/product"
	"ecommerce/internal/transport"
	"ecommerce/internal/vk"
)

type Modules struct {
	Auth    *auth.Module
	Product *product.Module
	Vk      *vk.Module
}

func newModules(auth *auth.Module, product *product.Module, vk *vk.Module) *Modules {
	return &Modules{
		Auth:    auth,
		Product: product,
		Vk:      vk,
	}
}

func (m *Modules) All() []transport.Module {
	return []transport.Module{
		m.Auth,
		m.Product,
		m.Vk,
	}
}
