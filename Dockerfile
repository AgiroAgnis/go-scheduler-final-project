# === Этап сборки ===
FROM golang:1.25 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o scheduler_server .

# === Финальный образ ===
FROM ubuntu:latest

WORKDIR /app

# Копируем бинарник и веб-файлы
COPY --from=builder /app/scheduler_server ./scheduler_server
COPY --from=builder /app/web ./web

# Порт по умолчанию
ENV TODO_PORT=7540
ENV TODO_DBFILE=/app/scheduler.db

EXPOSE 7540

CMD ["./scheduler_server"]
