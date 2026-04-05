.PHONY: test run-mock clean

# Запуск тестов
test:
	go test -v ./pkg/...

# Запуск мокового проекта
run-mock:
	cd examples/mock-project && go run main.go

# Очистка
clean:
	go clean -cache
	rm -f coverage.out

# Сборка
build:
	go build -o bin/insales-auth ./pkg/auth

# Проверка зависимостей
deps:
	go mod download
	cd examples/mock-project && go mod download

# Запуск с hot-reload (требуется air)
dev:
	air