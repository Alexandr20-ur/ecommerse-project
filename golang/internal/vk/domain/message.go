package domain

import "encoding/json"

const AccessToken = "Nqoh6T5ZS1zeNke2DdYJ34G1qe18Wt5hcrl2Pj3en8g"

type Message struct {
	Type    string          `json:"type"`     //Тип события
	EventID string          `json:"event_id"` //Идентификатор события
	V       string          `json:"v"`        //Версия API, для которой сформировано событие
	Object  json.RawMessage `json:"object"`
	GroupID int             `json:"group_id"` //ID сообщества, в котором произошло событие\
	Secret  string          `json:"secret"`   //Секретный ключ сообщества, чтоб было понимание, откуда идет сообщение.
}
