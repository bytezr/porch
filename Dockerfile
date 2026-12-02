FROM oven/bun:1 AS frontend
WORKDIR /src/web
COPY web/package.json web/bun.lock ./
RUN bun install --frozen-lockfile
COPY web/ ./
RUN bun --bun run build

FROM golang:1.26-bookworm AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/web/dist ./web/dist
ARG VERSION=0.1.0
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/porch ./cmd/porch

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --gid 10001 porch \
    && useradd --uid 10001 --gid porch --no-create-home --shell /usr/sbin/nologin porch
WORKDIR /app
COPY --from=backend /out/porch /app/porch
COPY config.yaml /app/config.yaml
USER 10001:10001
EXPOSE 7680
ENTRYPOINT ["/app/porch"]
CMD ["-config", "/app/config.yaml", "-listen", "0.0.0.0:7680"]
