# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /workspace

# Install git for fetching dependencies
RUN apk add --no-cache git

# Copy go modules first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the binary
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-w -s -X main.version=${VERSION}" \
    -o garage-cosi-driver \
    ./cmd/garage-cosi-driver

# Runtime stage
FROM gcr.io/distroless/static:nonroot

LABEL org.opencontainers.image.source="https://github.com/iolson/garage-cosi-driver"
LABEL org.opencontainers.image.description="COSI driver for Garage object storage"
LABEL org.opencontainers.image.licenses="Apache-2.0"

WORKDIR /

COPY --from=builder /workspace/garage-cosi-driver /garage-cosi-driver

USER 65532:65532

ENTRYPOINT ["/garage-cosi-driver"]
