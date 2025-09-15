package persistence

import (
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/lastlife77/go-order/internal/domain"
)

const (
	ordersTable     = "orders"
	deliveriesTable = "deliveries"
	paymentsTable   = "payments"
	orderItemsTable = "order_items"
)

type OrderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) GetForCache() ([]domain.Order, error) {
	orders, err := getOrdersForCache(r.db)
	if err != nil {
		return orders, err
	}

	for i := range orders {
		orders[i].Items, err = getOrderItems(r.db, orders[i].OrderUID)
		if err != nil {
			return orders, err
		}
	}

	return orders, nil
}

func (r *OrderRepository) Create(order domain.Order) (string, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return "", err
	}

	err = createOrder(tx, order)
	if err != nil {
		return "", err
	}

	err = createDelivery(tx, order.Delivery, order.OrderUID)
	if err != nil {
		return "", err
	}

	err = createPayment(tx, order.Payment, order.OrderUID)
	if err != nil {
		return "", err
	}

	err = createOrderItems(tx, order.Items, order.OrderUID)
	if err != nil {
		return "", err
	}

	return order.OrderUID, tx.Commit()
}

func (r *OrderRepository) Get(orderUID string) (domain.Order, error) {
	order, err := getOrder(r.db, orderUID)
	if err != nil {
		return order, err
	}

	order.Items, err = getOrderItems(r.db, orderUID)
	if err != nil {
		return order, err
	}

	return order, err
}

func getOrdersForCache(db *sqlx.DB) ([]domain.Order, error) {
	var orders []domain.Order

	query := fmt.Sprintf(`
		SELECT 
			t1.*,
			t2.name as "delivery.name",
			t2.phone as "delivery.phone",
			t2.zip as "delivery.zip",
			t2.city as "delivery.city",
			t2.address as "delivery.address",
			t2.region as "delivery.region",
			t2.email as "delivery.email",
			t3.transaction as "payment.transaction",
			t3.request_id as "payment.request_id",
			t3.currency as "payment.currency",
			t3.provider as "payment.provider",
			t3.amount as "payment.amount",
			t3.payment_dt as "payment.payment_dt",
			t3.bank as "payment.bank",
			t3.delivery_cost as "payment.delivery_cost",
			t3.goods_total as "payment.goods_total",
			t3.custom_fee as "payment.custom_fee"
		FROM %s t1
		LEFT JOIN %s t2 ON t1.order_uid = t2.order_uid
		LEFT JOIN %s t3 ON t1.order_uid = t3.order_uid
		ORDER BY t1.date_created DESC
		LIMIT 20`,
		ordersTable,
		deliveriesTable,
		paymentsTable)

	err := db.Select(&orders,
		query)
	if err != nil {
		return orders, err
	}

	return orders, nil
}

func getOrder(db *sqlx.DB, orderUID string) (domain.Order, error) {
	var order domain.Order

	query := fmt.Sprintf(`
		SELECT 
			t1.*,
			t2.name as "delivery.name",
			t2.phone as "delivery.phone",
			t2.zip as "delivery.zip",
			t2.city as "delivery.city",
			t2.address as "delivery.address",
			t2.region as "delivery.region",
			t2.email as "delivery.email",
			t3.transaction as "payment.transaction",
			t3.request_id as "payment.request_id",
			t3.currency as "payment.currency",
			t3.provider as "payment.provider",
			t3.amount as "payment.amount",
			t3.payment_dt as "payment.payment_dt",
			t3.bank as "payment.bank",
			t3.delivery_cost as "payment.delivery_cost",
			t3.goods_total as "payment.goods_total",
			t3.custom_fee as "payment.custom_fee"
		FROM %s t1
		LEFT JOIN %s t2 ON t1.order_uid = t2.order_uid
		LEFT JOIN %s t3 ON t1.order_uid = t3.order_uid
		WHERE t1.order_uid = $1`,
		ordersTable,
		deliveriesTable,
		paymentsTable)
	err := db.Get(&order,
		query,
		orderUID)
	if err != nil {
		return order, err
	}

	return order, nil
}

// func getDelivery(db *sqlx.DB, orderUID string) (domain.Delivery, error) {
// 	var delivery domain.Delivery

// 	query := fmt.Sprintf(`
// 		SELECT name, phone, zip, city, address, region, email FROM %s
// 		WHERE %s.order_uid = $1`,
// 		deliveriesTable,
// 		deliveriesTable)
// 	err := db.Get(&delivery,
// 		query,
// 		orderUID)
// 	if err != nil {
// 		return delivery, err
// 	}

// 	return delivery, nil
// }

// func getPayment(db *sqlx.DB, orderUID string) (domain.Payment, error) {
// 	var payment domain.Payment

// 	query := fmt.Sprintf(`
// 		SELECT transaction, request_id, currency, provider, amount, payment_dt,
// 			bank, delivery_cost, goods_total, custom_fee  FROM %s
// 		WHERE %s.order_uid = $1`,
// 		paymentsTable,
// 		paymentsTable)
// 	err := db.Get(&payment,
// 		query,
// 		orderUID)
// 	if err != nil {
// 		return payment, err
// 	}

// 	return payment, nil
// }

func getOrderItems(db *sqlx.DB, orderUID string) ([]domain.OrderItem, error) {
	var orderItems []domain.OrderItem

	query := fmt.Sprintf(`
		SELECT chrt_id, track_number, price, rid, name, sale, 
			size, total_price, nm_id, brand, status  FROM %s
		WHERE %s.order_uid = $1`,
		orderItemsTable,
		orderItemsTable)
	err := db.Select(&orderItems,
		query,
		orderUID)
	if err != nil {
		return orderItems, err
	}

	return orderItems, nil
}

func createOrder(tx *sql.Tx, order domain.Order) error {
	createOrderQuery := fmt.Sprintf(`
		INSERT INTO %s (
			order_uid,
			track_number, 
			entry, 
			locale, 
			internal_signature, 
			customer_id, 
			delivery_service, 
			shardkey, 
			sm_id, 
			date_created, 
			oof_shard
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) 
		RETURNING order_uid`, ordersTable)
	_, err := tx.Exec(createOrderQuery,
		order.OrderUID,
		order.TrackNumber,
		order.Entry,
		order.Locale,
		order.InternalSignature,
		order.CustomerID,
		order.DeliveryService,
		order.ShardKey,
		order.SmID,
		order.DateCreated,
		order.OofShard)
	if err != nil {
		tx.Rollback()
		return err
	}

	return nil
}

func createDelivery(tx *sql.Tx, delivery domain.Delivery, orderUID string) error {
	createDeliveryQuery := fmt.Sprintf(`
		INSERT INTO %s (
			order_uid, 
			name, 
			phone, 
			zip, 
			city, 
			address, 
			region, 
			email
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`, deliveriesTable)
	_, err := tx.Exec(createDeliveryQuery,
		orderUID,
		delivery.Name,
		delivery.Phone,
		delivery.Zip,
		delivery.City,
		delivery.Address,
		delivery.Region,
		delivery.Email)
	if err != nil {
		tx.Rollback()
		return err
	}

	return nil
}

func createPayment(tx *sql.Tx, payment domain.Payment, orderUID string) error {
	createPaymentQuery := fmt.Sprintf(`
		INSERT INTO %s (
			order_uid, 
			transaction, 
			request_id, 
			currency, 
			provider, 
			amount, 
			payment_dt, 
			bank,
			delivery_cost,
			goods_total,
			custom_fee
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`, paymentsTable)
	_, err := tx.Exec(createPaymentQuery,
		orderUID,
		payment.Transaction,
		payment.RequestID,
		payment.Currency,
		payment.Provider,
		payment.Amount,
		payment.PaymentDt,
		payment.Bank,
		payment.DeliveryCost,
		payment.GoodsTotal,
		payment.CustomFee)
	if err != nil {
		tx.Rollback()
		return err
	}

	return nil
}

func createOrderItems(tx *sql.Tx, orderItems []domain.OrderItem, orderUID string) error {
	for i := 0; i < len(orderItems); i++ {
		createOrderItemQuery := fmt.Sprintf(`
		INSERT INTO %s (
			order_uid, 
			chrt_id, 
			track_number, 
			price, 
			rid, 
			name, 
			sale, 
			size,
			total_price,
			nm_id,
			brand,
			status
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`, orderItemsTable)
		_, err := tx.Exec(createOrderItemQuery,
			orderUID,
			orderItems[i].ChrtID,
			orderItems[i].TrackNumber,
			orderItems[i].Price,
			orderItems[i].Rid,
			orderItems[i].Name,
			orderItems[i].Sale,
			orderItems[i].Size,
			orderItems[i].TotalPrice,
			orderItems[i].NmID,
			orderItems[i].Brand,
			orderItems[i].Status)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	return nil
}
