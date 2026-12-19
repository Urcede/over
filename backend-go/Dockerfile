# syntax=docker/dockerfile:1
FROM golang:1.27.5-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o server .

FROM alpine:3.25
RUN apk add --no-cache \
    ca-certificates \
    'busybox>=1.38.0-r12' \
    'busybox-binsh>=1.38.0-r12' \
    'ssl_client>=1.38.0-r12'
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 5000
USER 65534:65534
CMD ["./server"]
