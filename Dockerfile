# Multi-stage build for LayerLint CLI
FROM golang:1.27.3-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/layerlint ./cmd/layerlint

FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=builder /out/layerlint /usr/local/bin/layerlint

LABEL io.modelcontextprotocol.server.name="io.github.vviveksharma/layerlint"

USER nonroot:nonroot

ENTRYPOINT ["layerlint"]
