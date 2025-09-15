package app

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/lastlife77/go-order/internal/adapter/broker"
	"github.com/lastlife77/go-order/internal/adapter/server"
	"github.com/lastlife77/go-order/internal/service"
)

type App struct {
	server   *server.Server
	consumer *broker.Consumer
	wg       sync.WaitGroup
}

func NewApp() *App {
	return &App{}
}

func (app *App) Start(port string, handlers http.Handler, consumerConfig broker.Config, orderService *service.OrderService) error {
	app.server = server.NewServer()
	app.consumer = broker.NewConsumer(consumerConfig, orderService)

	app.wg.Add(1)
	go func() {
		defer app.wg.Done()
		app.consumer.Start()
	}()

	app.wg.Add(1)
	go func() {
		defer app.wg.Done()
		app.processMessages()
	}()

	log.Println("Запуск HTTP сервера")
	return app.server.Run(port, handlers)
}

func (app *App) processMessages() {
	for {
		select {
		case _, ok := <-app.consumer.GetMessages():
			if !ok {
				log.Println("Канал сообщений закрыт")
				return
			}

		case <-app.server.ShutdownCh:
			log.Println("Обработчик сообщений остановлен")
			return
		}
	}
}

func (app *App) Stop() {
	log.Println("Остановка приложения...")

	if app.consumer != nil {
		app.consumer.Stop()
	}

	if app.server != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		app.server.Shutdown(ctx)
	}

	app.wg.Wait()
	log.Println("Приложение остановлено")
}
