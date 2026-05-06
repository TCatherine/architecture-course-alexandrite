FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod main.go go.sum .

RUN go build -o service-a .

FROM alpine:latest

WORKDIR /app
COPY --from=builder /app/service-a .

EXPOSE 8081
CMD ["./service-a"]
