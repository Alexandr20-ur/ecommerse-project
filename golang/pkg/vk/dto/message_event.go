package dto

import (
	"ecommerce/internal/vk/enums"
	"encoding/json"
	"net/url"
	"strconv"
)

// MessageEventObject информация об эвенте
type MessageEventObject struct {
	UserID                int     `json:"user_id"`
	PeerID                int     `json:"peer_id"`
	EventID               string  `json:"event_id"`
	Payload               Payload `json:"payload"`
	ConversationMessageID int     `json:"conversation_message_id"`
}

// Payload Команда действия, используем как роут экшен
type Payload struct {
	Action enums.Action `json:"action"`
}

type SendMessageEventAnswer struct {
	EventID   string     `json:"event_id"`
	UserID    int        `json:"user_id"`
	PeerID    int        `json:"peer_id"`
	EventData *EventData `json:"event_data"`
}

type EventData struct {
	*ShowSnackbar `json:"show_snackbar"`
	*OpenLink     `json:"open_link"`
}

type ShowSnackbar struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type OpenLink struct {
	Type string `json:"type"`
	Link string `json:"link"`
}

func (event *SendMessageEventAnswer) Encode() string {
	v := url.Values{}
	v.Set("user_id", strconv.Itoa(event.UserID))
	v.Set("peer_id", strconv.Itoa(event.PeerID))
	v.Set("event_id", event.EventID)

	if event.EventData != nil {
		jsonKb, err := json.Marshal(event.EventData)
		if err == nil {
			v.Set("event_data", string(jsonKb))
		}
	}

	return v.Encode()
}
