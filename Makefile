APP_NAME=recipe-storage

# Сборка Go-приложения
build:
	go build -o $(APP_NAME) main.go

# Запуск локально
run: build
	./$(APP_NAME)

# Тесты
test:
	go test ./... -v

# Очистка
clean:
	rm -f $(APP_NAME)

# Сборка Docker-образа
docker-build:
	docker build -t myproject .

# Запуск через docker-compose
docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

# Полная пересборка контейнеров
docker-rebuild: docker-down docker-build docker-up
