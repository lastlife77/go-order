package domain

import (
	"time"
)

type Order struct {
	OrderUID          string      `json:"order_uid" db:"order_uid"`                   // уникальный идентификатор заказа
	TrackNumber       string      `json:"track_number" db:"track_number"`             // трек для отслеживания
	Entry             string      `json:"entry" db:"entry"`                           // код точки входа
	Delivery          Delivery    `json:"delivery" db:"delivery"`                     // данные о доставке
	Payment           Payment     `json:"payment" db:"payment"`                       // данные о платеже
	Items             []OrderItem `json:"items" db:"items"`                           // данные о товарах
	Locale            string      `json:"locale" db:"locale"`                         // регион заказа
	InternalSignature string      `json:"internal_signature" db:"internal_signature"` // внутренняя подпись
	CustomerID        string      `json:"customer_id" db:"customer_id"`               // id покупателя
	DeliveryService   string      `json:"delivery_service" db:"delivery_service"`     // служба доставки
	ShardKey          string      `json:"shardkey" db:"shardkey"`                     // ключ шардинга (пока шардинг не используется)
	SmID              int         `json:"sm_id" db:"sm_id"`                           // id склада
	DateCreated       time.Time   `json:"date_created" db:"date_created"`             // дата создания заказа
	OofShard          string      `json:"oof_shard" db:"oof_shard"`                   // дополнительный ключ шардинга (пока шардинг не используется)
}
