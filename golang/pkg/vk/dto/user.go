package dto

type UserVk struct {
	ID        int         `json:"id"`
	City      CityVk      `json:"city"`
	FirstName string      `json:"first_name"`         //Имя
	LastName  string      `json:"last_name"`          //Фамилия
	Contacts  *ContactsVk `json:"contacts,omitempty"` //Контакты
}

type CityVk struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// ContactsVk Структура контактов
type ContactsVk struct {
	MobilePhone string `json:"mobile_phone"` // номер мобильного телефона пользователя
	HomePhone   string `json:"home_phone"`   // дополнительный номер телефона пользователя.
}
