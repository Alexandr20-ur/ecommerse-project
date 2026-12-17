package vk

import (
	"context"
	"ecommerce/internal/config"
	"ecommerce/internal/vk/enums"
	"ecommerce/pkg/log"
	"ecommerce/pkg/vk/dto"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/google/uuid"
)

const (
	callbackProcessTimeout = 90 * time.Second
)

// MessageProcessor - интерфейс поставки данных
type MessageProcessor interface {
	ProcessNewMessage(ctx context.Context, msg *dto.MessageDetails) error
	ProcessMessageEvent(ctx context.Context, event *dto.MessageEventObject) error
}

// ActPDFHTTP — HTTP-выдача PDF акта по подписанной ссылке.
type ActPDFHTTP interface {
	ReadPDFIfValid(ctx context.Context, actID uuid.UUID, exp int64, sig string) ([]byte, string, error)
}

type Handler struct {
	logger    *log.Logger
	processor MessageProcessor
	config    *config.VKConfig
	actPDF    ActPDFHTTP
}

func NewHandler(
	logger *log.Logger,
	processor MessageProcessor,
	config *config.VKConfig,
	actPDF ActPDFHTTP,
) *Handler {
	return &Handler{
		logger:    logger,
		processor: processor,
		config:    config,
		actPDF:    actPDF,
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
	if h.config.AccessToken != message.Secret {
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
			ctx, cancel := context.WithTimeout(context.Background(), callbackProcessTimeout)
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
			ctx, cancel := context.WithTimeout(context.Background(), callbackProcessTimeout)
			defer cancel()

			err = h.processor.ProcessMessageEvent(ctx, &object)
			if err != nil {
				h.logger.Error(fmt.Sprintf("Error processing message: %s", err))
			}
		}()
		return
	default:
		h.logger.Error("Unknown callback type: " + message.Type)
	}
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Hello World")
}

// DownloadActPDF отдаёт PDF по HMAC-ссылке (?id=&exp=&sig=).
func (h *Handler) DownloadActPDF(w http.ResponseWriter, r *http.Request) {
	if h.actPDF == nil {
		http.Error(w, "not available", http.StatusNotFound)
		return
	}

	idStr := r.URL.Query().Get("id")
	expStr := r.URL.Query().Get("exp")
	sig := r.URL.Query().Get("sig")
	if idStr == "" || expStr == "" || sig == "" {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	actID, err := uuid.Parse(idStr)
	if err != nil {
		http.Error(w, "bad id", http.StatusBadRequest)
		return
	}
	exp, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil {
		http.Error(w, "bad exp", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	data, name, err := h.actPDF.ReadPDFIfValid(ctx, actID, exp, sig)
	if err != nil {
		h.logger.Error("DownloadActPDF: " + err.Error())
		http.Error(w, "forbidden", http.StatusForbidden)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, name))
	w.Header().Set("Content-Length", strconv.Itoa(len(data)))
	_, _ = w.Write(data)
}
