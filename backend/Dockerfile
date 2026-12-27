# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder
WORKDIR /app

RUN apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /server ./cmd/server

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=builder /server /app/server
COPY data/staticData.zip /app/data/staticData.zip

EXPOSE 8080
ENTRYPOINT ["/app/server"]
