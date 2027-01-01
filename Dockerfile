FROM golang:1.22-alpine AS builder
LABEL authors="Rafael Leonan"

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/server .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H appuser

WORKDIR /app
COPY --from=builder /app/server /app/server
USER appuser

ENV PORT=8080
EXPOSE 8080
ENTRYPOINT ["/app/server"]
