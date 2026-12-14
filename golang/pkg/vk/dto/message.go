package dto

import (
	"encoding/json"
	"net/url"
	"strconv"
)

// Message — общая обертка для всех событий
type Message struct {
	Type    string          `json:"type"`
	EventID string          `json:"event_id"`
	V       string          `json:"v"`
	Object  json.RawMessage `json:"object"`
	GroupID int             `json:"group_id"`
	Secret  string          `json:"secret"`
}

// MessageNewObject — структура для события message_new (API >= 5.103)
type MessageNewObject struct {
	Message    MessageDetails  `json:"message"`
	ClientInfo json.RawMessage `json:"client_info,omitempty"` // Можно не парсить, если не нужно
}

// MessageDetails — данные о сообщении
type MessageDetails struct {
	ID       int             `json:"id"`
	Date     int             `json:"date"`
	PeerID   int             `json:"peer_id"`
	FromID   int             `json:"from_id"`
	Payload  json.RawMessage `json:"payload"`
	Text     string          `json:"text"`
	RandomID int             `json:"random_id"`
	// добавьте только те поля, которые вам нужны
}

type MessageParams struct {
	UserID   int       `json:"user_id"`
	PeerID   int       `json:"peer_id"`
	Message  string    `json:"message"`
	RandomID int       `json:"random_id"`
	V        string    `json:"v"`
	Keyboard *Keyboard `json:"keyboard"`
}

func (params *MessageParams) Encode() string {
	v := url.Values{}
	v.Set("user_id", strconv.Itoa(params.UserID))
	v.Set("peer_id", strconv.Itoa(params.PeerID))
	v.Set("message", params.Message)
	v.Set("random_id", strconv.Itoa(params.RandomID))
	v.Set("v", params.V)

	if params.Keyboard != nil {
		jsonKb, err := json.Marshal(params.Keyboard)
		if err == nil {
			v.Set("keyboard", string(jsonKb))
		}
	}

	return v.Encode()
}
