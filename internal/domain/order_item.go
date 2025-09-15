package domain

type OrderItem struct {
	ChrtID      int    `json:"chrt_id" db:"chrt_id"`           // уникальный id товара
	TrackNumber string `json:"track_number" db:"track_number"` // трек для отслеживания
	Price       int    `json:"price" db:"price"`               // цена (допустим, что в копейках или центах, чтобы не использовать float)
	Rid         string `json:"rid" db:"rid"`                   // уникальный id товара в заказе
	Name        string `json:"name" db:"name"`                 // название товара
	Sale        int    `json:"sale" db:"sale"`                 // скидка в процентах
	Size        string `json:"size" db:"size"`                 // размер заказа
	TotalPrice  int    `json:"total_price" db:"total_price"`   // итоговая цена (допустим, что в копейках или центах, чтобы не использовать float)
	NmID        int    `json:"nm_id" db:"nm_id"`               // артикул товара
	Brand       string `json:"brand" db:"brand"`               // бренд товара
	Status      int    `json:"status" db:"status"`             // статус товара
}
