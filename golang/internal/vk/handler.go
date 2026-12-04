package vk

import (
	"ecommerce/internal/response"
	"ecommerce/internal/vk/domain"
	"ecommerce/pkg/log"
	"encoding/json"
	"fmt"
	"net/http"
)

type Handler struct {
	logger  *log.Logger
	service *Service
}

func NewHandler(logger *log.Logger, service *Service) *Handler {
	return &Handler{logger, service}
}

func (h *Handler) Handler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var message domain.Message

	err := json.NewDecoder(r.Body).Decode(&message)
	if err != nil {
		h.logger.Error("Error decoding message")
		response.WriteJson(w, http.StatusBadRequest, "Failder to parse body:"+err.Error())
		return
	}

	if domain.AccessToken != message.Secret {
		h.logger.Error("Invalid access token")
		response.WriteJson(w, http.StatusUnauthorized, "Invalid access token")
		return
	}

	fmt.Fprintf(w, "4a07ce13")

}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}
