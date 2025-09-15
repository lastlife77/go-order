package domain

type Payment struct {
	Transaction  string `json:"transaction" db:"transaction"`     // уникальный id транзакции
	RequestID    string `json:"request_id" db:"request_id"`       // id запроса для отслеживания
	Currency     string `json:"currency" db:"currency"`           // валюта платежа
	Provider     string `json:"provider" db:"provider"`           // платёжный провайдер
	Amount       int    `json:"amount" db:"amount"`               // общая сумма платежа (допустим, что в копейках или центах, чтобы не использовать float)
	PaymentDt    int    `json:"payment_dt" db:"payment_dt"`       // дата и время платежа
	Bank         string `json:"bank" db:"bank"`                   // банк
	DeliveryCost int    `json:"delivery_cost" db:"delivery_cost"` // стоимость доставки (допустим, что в копейках или центах, чтобы не использовать float)
	GoodsTotal   int    `json:"goods_total" db:"goods_total"`     // стоимость товаров (допустим, что в копейках или центах, чтобы не использовать float)
	CustomFee    int    `json:"custom_fee" db:"custom_fee"`       // дополнительные коммиссии (допустим, что в копейках или центах, чтобы не использовать float)
}
