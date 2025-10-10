# Этап сборки
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Копируем модули и код
COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .

# Собираем бинарник
RUN go build -o ascii-art-web ./cmd

# Этап выполнения (чистый образ)
FROM alpine:latest

WORKDIR /app

# Копируем бинарник
COPY --from=builder /app/ascii-art-web .

# Копируем шаблоны и статические файлы
COPY templates ./templates
COPY static ./static

# Метаданные
LABEL maintainer="Даулет"
LABEL project="ascii-art-web"
LABEL description="ASCII Art Web server in Go with Docker"

EXPOSE 8080

CMD ["./ascii-art-web"]
