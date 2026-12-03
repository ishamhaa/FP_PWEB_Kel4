# ==============================
# Build Stage
# ==============================
FROM golang:1.23-alpine AS builder

WORKDIR /app

RUN apk add --no-cache ca-certificates

# Download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy application source
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" \
    -o /app/bin/hotelku .

# ==============================
# Runtime Stage
# ==============================
FROM alpine:3.21

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S app \
    && adduser -S app -G app

# Copy binary
COPY --from=builder /app/bin/hotelku ./hotelku

# Copy frontend assets and templates
COPY --chown=app:app frontend ./frontend

USER app

EXPOSE 3000

ENTRYPOINT ["./hotelku"]