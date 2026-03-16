# Stage 1: Build the application
# Using golang:alpine for a smaller build footprint
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Copy only dependency files first to leverage Docker layer caching
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the binary with CGO disabled for a static executable
RUN CGO_ENABLED=0 GOOS=linux go build -o monitor-bot main.go

# Stage 2: Final lightweight image
FROM alpine:latest
WORKDIR /root/

# Install security certificates for Telegram Bot API (HTTPS)
RUN apk --no-cache add ca-certificates

# Copy the compiled binary from the builder stage
COPY --from=builder /app/monitor-bot .

# Copy HTML templates needed for the Web UI
COPY --from=builder /app/templates ./templates

# Note: We do NOT copy the .env file here to keep the image secure.
# Users should provide their own .env at runtime.

# Command to run the bot
CMD ["./monitor-bot"]