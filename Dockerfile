# Samakan GO_VERSION dengan baris "go x.y" di go.mod (minimal sama)
ARG GO_VERSION=1.26

FROM golang:${GO_VERSION}-alpine AS builder
RUN apk add --no-cache git ca-certificates tzdata
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bin/api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bin/migrate ./cmd/migrate \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /bin/seed ./cmd/seed

# Untuk migrate & seed: source ikut, jadi file .sql/.json dengan path relatif tetap terbaca
FROM builder AS tools

# Image runtime untuk API (kecil, non-root)
FROM alpine:3.22 AS api
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
WORKDIR /app
COPY --from=builder /bin/api ./api
COPY --from=builder /src/docs ./docs
RUN mkdir -p uploads logs && chown -R app:app uploads logs
USER app
EXPOSE 1323
ENTRYPOINT ["./api"]