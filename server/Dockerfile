# syntax=docker/dockerfile:1.6
FROM golang:1.22-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o cinetrack ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=builder /app/cinetrack ./cinetrack
COPY --from=builder /app/.env.example ./

ENV PORT=8080
EXPOSE 8080

ENTRYPOINT ["/app/cinetrack"]
