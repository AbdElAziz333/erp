#-----------------Build Stage--------------
FROM golang:1.25.6-alpine AS builder

WORKDIR /app

ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

COPY go.* ./
RUN go mod download

COPY . .
RUN go build -o app ./cmd/auth-service

#---------Runtime Stage--------------
FROM scratch

WORKDIR /app

COPY --from=builder /app/app .

EXPOSE 8083

CMD ["./app"]