FROM golang:1.21-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /subscription-service ./cmd/api

FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /subscription-service .
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/config.yaml .

EXPOSE 8080

CMD ["./subscription-service"]
