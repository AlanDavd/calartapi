# syntax=docker/dockerfile:1
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY . .
RUN go mod download
RUN go build -o calartapi ./cmd

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/calartapi .
EXPOSE 8080
CMD ["./calartapi"] 