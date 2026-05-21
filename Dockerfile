FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/api ./cmd/api

FROM alpine:3.20
WORKDIR /app

COPY --from=builder /bin/api /bin/api
COPY --from=builder /app/migrations ./migrations

EXPOSE 8080
ENTRYPOINT ["/bin/api"]
