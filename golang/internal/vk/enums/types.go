package enums

type Type string

const (
	CallbackMessageNew   Type = "message_new"
	CallbackMessageEvent Type = "message_event"
)

func (t Type) String() string {
	return string(t)
}
