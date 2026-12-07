# ---- Этап сборки ----
FROM golang:1.22-alpine AS builder

WORKDIR /app

# Кэшируем зависимости отдельным слоем
COPY go.mod go.sum* ./
RUN go mod download

COPY . .

# Статический бинарник без CGO — минимальный размер и быстрый старт
ENV CGO_ENABLED=0 GOOS=linux
RUN go build -ldflags="-s -w" -o /app/server .

# ---- Этап исполнения ----
FROM alpine:3.20

RUN apk add --no-cache ca-certificates wget && \
    adduser -D -u 10001 appuser

WORKDIR /app
COPY --from=builder /app/server .

USER appuser
EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --retries=3 \
    CMD wget -qO- http://localhost:8080/health || exit 1

ENTRYPOINT ["./server"]