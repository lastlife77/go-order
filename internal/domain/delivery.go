package domain

type Delivery struct {
	Name    string `json:"name" db:"name"`       // имя получателя
	Phone   string `json:"phone" db:"phone"`     // телефон получателя
	Zip     string `json:"zip" db:"zip"`         // почтовый индекс доставки
	City    string `json:"city" db:"city"`       // город доставки
	Address string `json:"address" db:"address"` // полный адрес доставки
	Region  string `json:"region" db:"region"`   // регион доставки
	Email   string `json:"email" db:"email"`     // email получателя
}
