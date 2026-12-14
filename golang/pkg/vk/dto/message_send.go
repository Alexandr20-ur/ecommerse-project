package dto

// SendMessageParams описывает параметры для метода messages.send
type SendMessageParams struct {
	// Обязательные параметры
	UserID   *int `json:"user_id,omitempty"` // Идентификатор пользователя (или peer_id)
	RandomID int  `json:"random_id"`         // Уникальный ID для предотвращения дублей (0 - без проверки)

	// Идентификаторы получателя (альтернативы UserID)
	PeerID  *int    `json:"peer_id,omitempty"`
	PeerIDs *string `json:"peer_ids,omitempty"` // Строка через запятую (до 100)
	Domain  *string `json:"domain,omitempty"`
	ChatID  *int    `json:"chat_id,omitempty"`
	UserIDs *string `json:"user_ids,omitempty"` // Строка через запятую (до 100)

	// Контент сообщения
	Message    *string `json:"message,omitempty"`    // Текст (обязателен, если нет attachment)
	Attachment *string `json:"attachment,omitempty"` // Медиавложения

	// Геолокация
	Lat  *string `json:"lat,omitempty"`
	Long *string `json:"long,omitempty"`

	// Ответы и пересылки
	ReplyTo         *int    `json:"reply_to,omitempty"`
	ForwardMessages *string `json:"forward_messages,omitempty"` // ID сообщений через запятую
	Forward         *string `json:"forward,omitempty"`          // JSON-объект (text)

	// Дополнительные элементы
	StickerID     *int    `json:"sticker_id,omitempty"`
	GroupID       *int    `json:"group_id,omitempty"`
	Keyboard      *string `json:"keyboard,omitempty"`       // JSON-объект (text)
	Template      *string `json:"template,omitempty"`       // JSON-объект (text)
	Payload       *string `json:"payload,omitempty"`        // JSON-строка
	ContentSource *string `json:"content_source,omitempty"` // JSON-объект (text)

	// Флаги (0 или 1)
	DontParseLinks  *int `json:"dont_parse_links,omitempty"`
	DisableMentions *int `json:"disable_mentions,omitempty"`

	// Интенты
	Intent      *string `json:"intent,omitempty"`
	SubscribeID *int    `json:"subscribe_id,omitempty"`
}

// SendMessageResponse описывает успешный ответ метода messages.send
type SendMessageResponse struct {
	// Если запрос был на одного получателя (user_id/peer_id), VK вернет число.
	// Если на нескольких (peer_ids/user_ids), VK вернет массив.
	// Поскольку тип может меняться, используем json.RawMessage для кастомного парсинга.
	MessageID interface{} `json:"response"`
}

// SendMessageObject описывает объект ответа (используется при массовой отправке)
type SendMessageObject struct {
	PeerID                int    `json:"peer_id"`
	MessageID             int    `json:"message_id"`
	ConversationMessageID int    `json:"conversation_message_id"`
	Error                 string `json:"error,omitempty"`
}
