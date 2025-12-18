FROM golang:1.23-alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

WORKDIR /app

COPY go-unzip.go .

RUN go build -o go-unzip go-unzip.go

FROM alpine:latest

WORKDIR /app

COPY --from=builder /app/go-unzip /usr/local/bin/go-unzip

ENTRYPOINT ["go-unzip"]
