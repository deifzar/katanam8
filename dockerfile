# Build
# FROM golang:1.24.0-alpine AS build-env
FROM golang:1.23-alpine3.20 AS builder
# RUN apk add --no-cache git gcc musl-dev
RUN apk update && \ 
    apk add --no-cache git ca-certificates tzdata \
    && adduser -D -g '' appuser
WORKDIR /app
# COPY . /app
# RUN go mod download
# RUN go build .
# Copy go mod files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code (use .dockerignore to exclude sensitive files)
COPY . .
# Build with security flags
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags='-w -s -extldflags "-static"' \
    -a -installsuffix cgo \
    -o katanam8 .

# Release
# FROM alpine:3.22.1
# Release
FROM alpine:3.20

# Security updates and minimal runtime dependencies
RUN apk --no-cache add ca-certificates tzdata \
    && apk --no-cache upgrade \
    && rm -rf /var/cache/apk/* \
    && adduser -D -g '' -s /bin/sh appuser
COPY --from=builder --chown=appuser:appuser /app/katanam8 /usr/local/bin/

USER appuser
# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD katanam8 --help || exit 1

# Expose port (document the port used)
# EXPOSE 8000

CMD ["katanam8","help"]