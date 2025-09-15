# Go-Order

Микросервис для управления заказами на Go с использованием PostgreSQL и Kafka.

## Развертывание (Deployment)

### 1. Установка зависимостей

#### Установите сервис для миграций:

```bash
# Установка migrate (выберите подходящий вариант для вашей ОС)

# macOS
brew install golang-migrate

# Linux
curl -L https://github.com/golang-migrate/migrate/releases/download/v4.16.2/migrate.linux-amd64.tar.gz | tar xvz
sudo mv migrate /usr/local/bin/

# Windows (Chocolatey)
choco install migrate

# Или скачайте с официального GitHub:
# https://github.com/golang-migrate/migrate/releases
```

### 2. Запуск инфраструктуры

```bash
# Запустите Docker Compose
docker-compose up -d
```

### 3. Применение миграций

# Примените миграции базы данных

```bash
migrate -path ./internal/adapter/persistence/schema -database 'postgres://postgres:root@localhost:5436/postgres?sslmode=disable' up
```

### 4. Настройка Kafka

```bash
# Создайте топик для Kafka
docker exec -it -w /opt/kafka/bin broker sh ./kafka-topics.sh --create --topic my-topic --bootstrap-server broker:29092
```

### 5. Конфигурация

```bash
# configs/config.yml

kafka:
    topic: "my-topic"

# остальные настройки...
```

### 6. Тестирование

```bash
#Для проверки брокера сообщений можно запустить скрипты.

.\scripts\all.sh
```
