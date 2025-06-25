FROM --platform=$BUILDPLATFORM golang:latest AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build for multiple platforms
ARG TARGETARCH    # arm64 for Mac M1/M2/M3 (Apple Silicon), amd64 for Intel Macs
ARG TARGETOS      # darwin for MacOS, linux for Linux
# For Docker containers we always use linux as TARGETOS, but architecture varies:
# - arm64 for Mac M1/M2/M3 (Apple Silicon)
# - amd64 for Intel Macs and most Linux servers
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o main .

# Use Ubuntu as the runtime image
FROM --platform=$TARGETPLATFORM ubuntu:22.04

# Install SSL certificates
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy the binary, .env file and public directory from builder stage
COPY --from=builder /app/main .
COPY --from=builder /app/.env .
COPY --from=builder /app/public ./public

EXPOSE 8080

CMD ["./main"]
