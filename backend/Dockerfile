FROM golang:1.27.4-alpine3.23 AS builder

WORKDIR /app

ARG SERVICE
ENV CGO_ENABLED=0 GOOS=linux GOARCH=amd64

COPY go.work go.work.sum ./

COPY pkg/go.mod pkg/go.sum pkg/
COPY gateway/go.mod gateway/go.sum gateway/
COPY auth/go.mod auth/go.sum auth/
COPY inventory/go.mod inventory/go.sum inventory/
COPY sales/go.mod sales/go.sum sales/
COPY finance/go.mod finance/go.sum finance/

RUN --mount=type=cache,target=go/pkg/mod go mod download

COPY pkg/ pkg/
COPY ${SERVICE}/ ${SERVICE}/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -trimpath -ldflags="-s -w" -o /out/app ./${SERVICE}/cmd

#---------Runtime Stage--------------
FROM scratch

WORKDIR /app

COPY --from=builder /out/app .
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

CMD ["./app"]