.PHONY: up down build test unit-test integration-test tidy

# Поднять Postgres и сервис в Docker
up:
	docker compose up --build -d

# Остановить контейнеры
down:
	docker compose down

# Локальная сборка бинарника
build:
	go build -o bin/url-shortener ./cmd/url-shortener

# Запуск всех тестов (интеграционные требуют запущенного сервиса)
test:
	go test -v ./...

# Запуск только юнит-тестов (не требуют БД)
unit-test:
	go test -v ./internal/...

# Запуск интеграционных тестов
integration-test:
	go test -v ./tests/...

# Очистка и обновление зависимостей
tidy:
	go mod tidy
