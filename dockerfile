# Build
FROM golang:1.23-alpine3.20 AS builder
RUN apk update && \ 
    apk add --no-cache git ca-certificates tzdata gcc musl-dev \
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
# Tree-sitter dependency
RUN CGO_ENABLED=1 GOOS=linux go build \
    -ldflags='-w -s' \
    -a -installsuffix cgo \
    -o katanam8 .

# Release
# FROM alpine:3.22.1
# Release
FROM alpine:3.20

# Security updates and minimal runtime dependencies
RUN apk update \
    apk --no-cache add bind-tools chromium ca-certificates tzdata \
    libx11 libxrandr libxss libxcursor libxi libxcomposite libxdamage \
    libxfixes libxrender libatk-1.0 libatk-bridge-2.0 libdrm libxkbcommon \
    libgtk-3.0 libasound2 \
    && apk --no-cache upgrade \
    && rm -rf /var/cache/apk/* \
    && adduser -D -g '' -s /bin/sh appuser
COPY --from=builder --chown=appuser:appuser /app/katanam8 /usr/local/bin/

# Set environment variables for Chrome
ENV CHROME_BIN=/usr/bin/chromium-browser \
    CHROME_PATH=/usr/bin/chromium-browser 
# CHROMIUM_FLAGS="--no-sandbox --headless --disable-gpu --disable-dev-shm-usage"

USER appuser
# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD katanam8 --help || exit 1

# Metadata
LABEL maintainer="i@deifzar.me" \
    version="1.0" \
    description="KATANAM8 - Hardened Web Crawler Scanner (Runtime)" \
    security.scan="required-non-root-privileges"

# Expose port (document the port used)
# EXPOSE 8001

CMD ["katanam8","help"]