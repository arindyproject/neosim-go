# ---- Build stage ----
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o main ./cmd/api

# ---- Runtime stage ----
FROM alpine:3.21

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata

# Binary hasil build
COPY --from=builder /app/main .

# Folder config (berisi .env.dev)
COPY --from=builder /app/config ./config

EXPOSE 1323

CMD ["./main"]