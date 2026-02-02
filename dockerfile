FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -o subscription-service \
    ./cmd/app

FROM alpine:3.19

WORKDIR /app

RUN apk add --no-cache ca-certificates
COPY --from=builder /app/subscription-service .
COPY .env ./env

EXPOSE 8080

CMD ["./subscription-service"]
