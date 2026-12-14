package dto

type Keyboard struct {
	Inline  bool       `json:"inline,omitempty"`
	OneTime bool       `json:"one_time" json:"one_time,omitempty"` //Скрывать клавиатуру после нажатия. Работает только при inline:false
	Buttons [][]Button `json:"buttons,omitempty"`
}

type Button struct {
	Action Action `json:"action"`
	Color  string `json:"color,omitempty"`
}

type Action struct {
	Type    string `json:"type"`
	Label   string `json:"label"`
	Payload string `json:"payload"`
}
