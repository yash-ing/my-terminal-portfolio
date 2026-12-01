# ── Build stage ──────────────────────────────────────────
FROM golang:1.25-alpine AS builder

RUN apk add --no-cache git

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o terminal-website .

# ── Final stage ───────────────────────────────────────────
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /app/terminal-website .
COPY ascii-art.txt* .
COPY photo.jpg* .

EXPOSE 2222

ENV PORT=2222

CMD ["./terminal-website"]
