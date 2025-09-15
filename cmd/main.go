package main

import (
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/joho/godotenv"
	"github.com/lastlife77/go-order/internal/adapter/broker"
	"github.com/lastlife77/go-order/internal/adapter/cache"
	"github.com/lastlife77/go-order/internal/adapter/handler"
	"github.com/lastlife77/go-order/internal/adapter/persistence"
	"github.com/lastlife77/go-order/internal/app"
	"github.com/lastlife77/go-order/internal/service"
	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func main() {
	logrus.SetFormatter(new(logrus.JSONFormatter))

	if err := initConfig(); err != nil {
		logrus.Fatalf("error initializing config: %s", err.Error())
	}

	if err := godotenv.Load(); err != nil {
		logrus.Fatalf("error loading env variables: %s", err.Error())
	}

	db, err := persistence.NewPostgresDB(persistence.Config{
		Host:     viper.GetString("db.host"),
		Port:     viper.GetString("db.port"),
		Username: viper.GetString("db.username"),
		Password: os.Getenv("DB_PASSWORD"),
		DBName:   viper.GetString("db.dbname"),
		SSLMode:  viper.GetString("db.sslmode"),
	})
	if err != nil {
		logrus.Fatalf("failed to initialize db: %s", err.Error())
	}

	port := viper.GetString("port")
	repos := persistence.NewOrderRepository(db)
	cache := cache.New(0, 2*time.Hour)
	orderService := service.NewOrderService(repos, cache)
	orderService.InitCache()
	corsConfig := cors.Config{
		AllowOrigins:     viper.GetStringSlice("cors.allow_origins"),
		AllowMethods:     viper.GetStringSlice("cors.allow_methods"),
		AllowHeaders:     viper.GetStringSlice("cors.allow_headers"),
		AllowCredentials: viper.GetBool("cors.allow_credentials"),
	}
	handlers := handler.NewHandler(orderService).InitRoutes(corsConfig)
	consumerConfig := broker.Config{
		Topic:         viper.GetString("kafka.topic"),
		BrokerAddress: viper.GetString("kafka.broker_address"),
		GroupID:       viper.GetString("kafka.group_id"),
	}

	app := app.NewApp()

	stopCh := make(chan os.Signal, 1)
	signal.Notify(stopCh, os.Interrupt, syscall.SIGTERM)

	go func() {
		if err := app.Start(port, handlers, consumerConfig, orderService); err != nil {
			if err != http.ErrServerClosed {
				log.Fatalf("Ошибка запуска: %v", err)
			}
			log.Println("Сервер корректно остановлен")
		}
	}()

	time.Sleep(2 * time.Second)
	log.Println("Приложение запущено. Нажмите Ctrl+C для остановки")

	<-stopCh
	log.Println("Получен сигнал остановки")

	app.Stop()
}

func initConfig() error {
	viper.AddConfigPath("configs")
	viper.SetConfigName("config")

	return viper.ReadInConfig()
}
