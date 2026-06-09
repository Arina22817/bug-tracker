# Шаг 1: Сборка приложения
FROM golang:1.25-alpine AS builder

# Устанавливаем необходимые системные пакеты
RUN apk add --no-cache git gcc musl-dev

WORKDIR /app

# Копируем файлы зависимостей
COPY go.mod go.sum ./
RUN go mod download

# Копируем весь исходный код проекта
COPY . .

# Собираем бинарный файл приложения
RUN CGO_ENABLED=0 GOOS=linux go build -o bug-tracker-app ./cmd/main.go

# Шаг 2: Финальный легковесный образ для запуска
FROM alpine:latest
RUN apk add --no-cache ca-certificates

WORKDIR /root/

# Копируем исполняемый файл из шага сборки
COPY --from=builder /app/bug-tracker-app .

# ОБЯЗАТЕЛЬНО копируем папку docs со спецификацией swagger.json, иначе роутер её не найдет!
COPY --from=builder /app/docs ./docs

# Открываем порт 8080 для Gin сервера
EXPOSE 8080

# Команда для запуска приложения
CMD ["./bug-tracker-app"]