#-----------------Build Stage--------------
FROM golang:1.25.6-alpine AS builder

WORKDIR /app

ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

COPY go.work ./
COPY pkg ./pkg/
COPY api-gateway ./api-gateway/
COPY auth-service ./auth-service/
COPY inventory-service ./inventory-service/
COPY notification-service ./notification-service/

WORKDIR /app/notification-service

RUN go mod download
RUN go build -o app ./cmd/notification-service

#---------Runtime Stage--------------
FROM scratch

WORKDIR /app

COPY --from=builder /app/notification-service/app .

EXPOSE 8082

CMD ["./app"]