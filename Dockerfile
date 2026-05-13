FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o finance-tracker ./cmd/server

FROM alpine:3.20

WORKDIR /app

COPY --from=builder /app/finance-tracker ./finance-tracker
COPY --from=builder /app/docs ./docs
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080

CMD ["./finance-tracker"]
