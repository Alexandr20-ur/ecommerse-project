package vk

import (
	"context"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

type Handler struct {
	logger    *log.Logger
	service   *Service
	processor *Processor
}

func NewHandler(logger *log.Logger, service *Service, processor *Processor) *Handler {
	return &Handler{
		logger,
		service,
		processor,
	}
}

// Handler - главный обработчик
func (h *Handler) Handler(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var message dto.Message

	err := json.NewDecoder(r.Body).Decode(&message)
	if err != nil {
		h.logger.Error("Error decoding message")
		return
	}

	//Защита от подделки токена
	if h.service.config.AccessToken != message.Secret {
		h.logger.Error("Invalid access token")
		return
	}

	//Vk требует моментального ответа "ok"
	fmt.Fprintf(w, "ok")

	switch message.Type {
	case enums.CallbackMessageNew.String():
		var object dto.MessageNewObject
		if err = json.Unmarshal(message.Object, &object); err != nil {
			h.logger.Error("Error decoding message")
			return
		}

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
			defer cancel()
			if err = h.processor.ProcessNewMessage(ctx, &object.Message); err != nil {
				h.logger.Error(fmt.Sprintf("Error processing message: %s", err))
				return
			}
		}()
		return
	case enums.CallbackMessageEvent.String():
		var object dto.MessageEventObject
		if err = json.Unmarshal(message.Object, &object); err != nil {
			h.logger.Error("Error decoding message")
			return
		}

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
			defer cancel()

			err = h.processor.ProcessMessageEvent(ctx, &object)
			if err != nil {
				h.logger.Error(fmt.Sprintf("Error processing message: %s", err))
			}
			return
		}()
		return
	default:
		h.logger.Error("Unknown callback type: " + message.Type)
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}
