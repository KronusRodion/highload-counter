FROM golang:1.24.5 AS builder

WORKDIR /app

COPY . .


FROM alpine:latest

CMD ["./main"]