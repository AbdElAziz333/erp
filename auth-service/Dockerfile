#-----------------Build Stage--------------
FROM golang:1.25.0-alpine AS builder

WORKDIR /app

# ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o app ./cmd/auth-service

#---------Runtime Stage--------------
FROM alpine:3.21

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY --from=builder /app/app .

EXPOSE 8081

CMD ["./app"]