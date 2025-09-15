cmd/
   myservice/           // entrypoint
       main.go
internal/
   app/                 // сборка зависимостей, lifecycle (wiring)
       app.go
   domain/              // бизнес-логика (ядро)
       user.go          // сущности
       order.go
   usecase/             // сценарии использования
       user_service.go
       order_service.go
   adapter/             // внешние адаптеры (I/O)
       http/            // REST/gRPC API
           handler/
               user_handler.go
               order_handler.go
           server.go
       broker/          // Kafka, RabbitMQ, NATS
           consumer.go
       persistence/     // база данных, кеши
           repository.go
           schema.go
           model.go
pkg/                   // утилиты и либы, которые можно переиспользовать вне сервиса
   logger/
   config/
