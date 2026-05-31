# syntax=docker/dockerfile:1

# --- build stage ---
FROM golang:1.26 AS build
WORKDIR /src

# Cache dependencies first.
COPY go.mod go.sum ./
RUN go mod download

# Build a static, pure-Go binary (modernc.org/sqlite needs no cgo).
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/cosloter .

# Pre-create the data dir owned by the runtime nonroot user (uid 65532).
# distroless has no shell, so we cannot mkdir/chown in the runtime stage.
RUN mkdir -p /data && chown 65532:65532 /data

# --- runtime stage ---
FROM gcr.io/distroless/static-debian12:nonroot

# Default config; override at run time with -e.
ENV COSLOTER_ADDR=:8080 \
    COSLOTER_DB=/data/cosloter.db

# /data holds the SQLite file; mount a volume here to persist it.
# Copied from the build stage already owned by nonroot (uid 65532).
COPY --from=build --chown=65532:65532 /data /data
COPY --from=build /out/cosloter /usr/local/bin/cosloter
WORKDIR /data

EXPOSE 8080
VOLUME ["/data"]

ENTRYPOINT ["/usr/local/bin/cosloter"]
