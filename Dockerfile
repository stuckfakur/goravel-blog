FROM docker.io/library/golang:1.25.6-alpine AS builder

ENV CGO_ENABLED=0

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -ldflags="-s -w" -o main

FROM docker.io/library/alpine:latest

WORKDIR /www

COPY --from=builder /build/main .
COPY --from=builder /build/public ./public
COPY --from=builder /build/storage ./storage
COPY --from=builder /build/resources ./resources

EXPOSE 3000
ENTRYPOINT ["/www/main"]
