# syntax=docker/dockerfile:1

# --- build stage ---
FROM golang:1.26-alpine AS build
WORKDIR /src

# Cache dependencies first.
COPY go.mod go.sum ./
RUN go mod download

# Build a static, pure-Go binary (modernc.org/sqlite needs no cgo).
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/cosloter .

# --- runtime stage ---
FROM alpine:3.21

# Default config; override at run time with -e.
ENV COSLOTER_ADDR=:8080 \
    COSLOTER_DB=/data/cosloter.db

# curl is used by the container health check (and by orchestrators like Coolify).
# Non-root user owns /data so the app can write the SQLite file.
RUN apk add --no-cache curl \
    && adduser -D -u 10001 cosloter \
    && mkdir -p /data \
    && chown cosloter:cosloter /data

COPY --from=build /out/cosloter /usr/local/bin/cosloter

USER cosloter
WORKDIR /data
EXPOSE 8080
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD curl -fsS "http://localhost:8080/" || exit 1

ENTRYPOINT ["/usr/local/bin/cosloter"]
