# Stage 1: Build lightweight static Go backend
FROM golang:1.23-alpine AS builder
WORKDIR /build
COPY server/go.mod server/main.go ./
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64} \
    go build -trimpath -ldflags="-s -w" -o /zeus-server .

# Stage 2: Minimal runtime image (keeps /usr/share/nginx/html/data for backward-compatible volumes)
FROM alpine:3.21
WORKDIR /app

COPY --from=builder /zeus-server /app/zeus-server
COPY public/ /app/public/
COPY data/items.json /app/defaults/items.json

ENV PORT=3001
ENV DATA_DIR=/usr/share/nginx/html/data
ENV PUBLIC_DIR=/app/public
ENV DEFAULT_DIR=/app/defaults

EXPOSE 3001

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD pgrep -x zeus-server >/dev/null || exit 1

ENTRYPOINT ["/app/zeus-server"]
