# Stage 1: Build React + Vite frontend
FROM node:22-alpine AS frontend-builder
WORKDIR /src/frontend
COPY frontend/package*.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build pure-Go backend (cross-compilable for amd64 & arm64)
FROM golang:alpine AS backend-builder
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /out/cowscloud ./cmd/server

# Stage 3: Minimal non-root runtime image
FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget \
    && addgroup -S cowscloud \
    && adduser -S -G cowscloud cowscloud

WORKDIR /app
COPY --from=backend-builder /out/cowscloud /app/cowscloud
COPY --from=frontend-builder /src/frontend/dist /app/static

RUN mkdir -p /data && chown -R cowscloud:cowscloud /app /data

USER cowscloud

ENV PORT=8080 \
    DB_PATH=/data/cowscloud.db \
    STATIC_DIR=/app/static

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD wget -qO- http://localhost:8080/health || exit 1

ENTRYPOINT ["/app/cowscloud"]
