# Multi-stage build for enterprise Go service
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Dependencies first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o syllable-meter-svc .

# Final stage - minimal runtime
FROM alpine:3.18

RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Copy binary and lexicon
COPY --from=builder /app/syllable-meter-svc .
COPY --from=builder /app/../../packages/lexicon /root/packages/lexicon

# Install grpc health probe for health checks
RUN wget -qO/bin/grpc_health_probe https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/v0.4.19/grpc_health_probe-linux-amd64 && \
    chmod +x /bin/grpc_health_probe

EXPOSE 50051 9102

CMD ["./syllable-meter-svc"]