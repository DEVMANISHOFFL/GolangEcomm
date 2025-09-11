# -------------------------
# Stage 1 — builder (Go >=1.24)
# -------------------------
FROM golang:1.24-bullseye AS builder

WORKDIR /app

# Cache modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build static binary for the api entrypoint
# - CGO_ENABLED=0 avoids linking to glibc -> no GLIBC runtime requirements
# - -ldflags "-s -w" strips debug info to shrink binary
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -a -installsuffix cgo -o /app/bin/api ./cmd/api

# -------------------------
# Stage 2 — tiny runtime
# -------------------------
FROM gcr.io/distroless/static:nonroot

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/bin/api /app/bin/api

# Run as non-root (distroless nonroot image already sets user, but we use nonroot user)
USER nonroot:nonroot

ENTRYPOINT ["/app/bin/api"]
