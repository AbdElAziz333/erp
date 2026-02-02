#-----------------Build Stage--------------

FROM golang:1.25.5-alpine AS builder

WORKDIR /app

# ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o app ./cmd/auth-service

#---------Runtime Stage--------------

FROM alpine:3.20

WORKDIR /app

# RUN apk add --no-cache ca-certificates
RUN apk add --no-cache

COPY --from=builder /app/app .

EXPOSE 8080

CMD ["./app"]