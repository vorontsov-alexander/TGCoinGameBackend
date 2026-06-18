FROM golang:1.24 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# backend HTTP-сервер
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o server ./cmd/app

# telegram-бот
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o telegram-bot ./cmd/bot

FROM alpine:3.20
WORKDIR /app
RUN apk add --no-cache ca-certificates

COPY --from=builder /app/server       /app/server
COPY --from=builder /app/telegram-bot /app/telegram-bot

# образ по умолчанию будет запускать backend
CMD ["/app/server"]
