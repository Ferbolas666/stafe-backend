# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS builder
WORKDIR /src

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build para a plataforma do builder (evita amarrar em amd64)
RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" -o /out/api .

FROM alpine:3.20
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata curl \
    && adduser -D -H -s /sbin/nologin appuser

COPY --from=builder /out/api /app/api

USER appuser

EXPOSE 3000
ENV PORT=3000

CMD ["/app/api"]