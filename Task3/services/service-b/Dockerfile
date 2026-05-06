FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod main.go go.sum .

RUN go build -o service-b .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/service-b .

EXPOSE 8080
CMD ["./service-b"]
