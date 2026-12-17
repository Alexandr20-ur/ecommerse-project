package vk

import "ecommerce/internal/transport"

type Module struct {
	handler *Handler
}

func NewModule(handler *Handler) *Module {
	return &Module{
		handler: handler,
	}
}

func (m *Module) RegisterRoutes(router transport.Router) {

}

func (m *Module) RegisterPublicRoutes(router transport.Router) {
	router.HandleFunc("POST /vk/handle", m.handler.Handler)
	router.HandleFunc("GET /vk/health", m.handler.Health)
	router.HandleFunc("GET /vk/acts/pdf", m.handler.DownloadActPDF)
}
