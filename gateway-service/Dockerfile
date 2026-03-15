FROM golang:1.25 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o gateway-service ./cmd/app

FROM debian:stable-slim

WORKDIR /app

COPY --from=builder /app/gateway-service .

EXPOSE 8080

CMD ["./gateway-service"]