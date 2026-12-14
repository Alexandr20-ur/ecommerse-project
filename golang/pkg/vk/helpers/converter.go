package helpers

import "encoding/json"

// makePayload - конвертируем в строку
func MakePayload(data map[string]string) string {
	b, _ := json.Marshal(data)
	return string(b)
}
