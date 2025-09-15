package broker

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/lastlife77/go-order/internal/domain"
	"github.com/lastlife77/go-order/internal/service"
	"github.com/segmentio/kafka-go"
)

type Config struct {
	Topic         string
	BrokerAddress string
	GroupID       string
}

type Consumer struct {
	reader       *kafka.Reader
	shutdownCh   chan struct{}
	messagesCh   chan kafka.Message
	config       Config
	orderService *service.OrderService
}

func NewConsumer(config Config, orderService *service.OrderService) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: []string{config.BrokerAddress},
			Topic:   config.Topic,
			GroupID: config.GroupID,
		}),
		shutdownCh:   make(chan struct{}),
		messagesCh:   make(chan kafka.Message, 100),
		config:       config,
		orderService: orderService,
	}
}

func (c *Consumer) Start() {
	go c.readMsg()
}

func (c *Consumer) readMsg() {
	defer c.reader.Close()

	for {
		select {
		case <-c.shutdownCh:
			log.Println("Consumer: получен сигнал остановки")
			return

		default:
			m, err := c.reader.ReadMessage(context.Background())
			if err != nil {
				if err == context.DeadlineExceeded {
					continue
				}
				log.Printf("Ошибка чтения из kafka: %v\n", err)
				time.Sleep(1 * time.Second)
				continue
			}

			if err := c.processMessage(m); err != nil {
				log.Printf("Ошибка обработки сообщения: %v\n", err)
			}

			select {
			case c.messagesCh <- m:
			case <-c.shutdownCh:
				return
			}
		}
	}
}

func (c *Consumer) Stop() {
	log.Println("Consumer: отправка сигнала остановки...")
	close(c.shutdownCh)
}

func (c *Consumer) GetMessages() <-chan kafka.Message {
	return c.messagesCh
}

func (c *Consumer) CheckConnection() error {
	conn, err := kafka.Dial("tcp", c.config.BrokerAddress)
	if err != nil {
		return fmt.Errorf("не удалось подключиться к Kafka: %v", err)
	}
	defer conn.Close()

	partitions, err := conn.ReadPartitions()
	if err != nil {
		return fmt.Errorf("не удалось получить partitions: %v", err)
	}

	topicExists := false
	for _, p := range partitions {
		if p.Topic == c.config.Topic {
			topicExists = true
			break
		}
	}

	if !topicExists {
		return fmt.Errorf("топик %s не существует", c.config.Topic)
	}

	log.Println("Подключние к Kafka работает")

	return nil
}

func (c *Consumer) processMessage(msg kafka.Message) error {
	log.Println("Получено сообщение из Kafka")
	var data domain.Order
	if err := json.Unmarshal(msg.Value, &data); err != nil {
		return fmt.Errorf("ошибка парсинга JSON: %v", err)
	}

	if err := c.saveToDatabase(data); err != nil {
		return fmt.Errorf("ошибка сохранения в БД: %v", err)
	}

	log.Printf("Сообщение успешно обработано: %s", string(msg.Value))
	return nil
}

func (c *Consumer) saveToDatabase(order domain.Order) error {
	_, err := c.orderService.Create(order)

	return err
}
