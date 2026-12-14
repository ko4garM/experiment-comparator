# Stage 1: Build the application
FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./

RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/

RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/experiment-comparator \
    ./cmd/server


# Stage 2: Runtime environment
FROM alpine:3.23 AS runtime

WORKDIR /app

COPY --from=builder /out/experiment-comparator /app/experiment-comparator

COPY docs/ ./docs/

ENV GIN_MODE=release \
    PORT=8080

EXPOSE 8080

HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -q -O /dev/null "http://127.0.0.1:${PORT}/health" || exit 1

ENTRYPOINT ["/app/experiment-comparator"]