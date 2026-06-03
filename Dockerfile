# Build stage
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN go build -o grpc-realtime-chat ./cmd/server

# Runtime stage
FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/grpc-realtime-chat .
COPY --from=builder /app/web ./web

EXPOSE 50051
EXPOSE 8080
EXPOSE 8090

CMD ["./grpc-realtime-chat"]