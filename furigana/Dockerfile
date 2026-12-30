FROM golang:1.26-alpine AS builder
RUN --mount=type=bind,target=/src \
    --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=secret,id=build_ca \
    set -eu; \
    if [ -f /run/secrets/build_ca ]; then export SSL_CERT_FILE=/run/secrets/build_ca; fi; \
    cd /src/furigana; \
    CGO_ENABLED=0 GOOS=linux go build -mod=readonly -trimpath -ldflags="-s -w" -o /app/furigana .

FROM scratch
COPY --from=builder /app/furigana /furigana
USER 65532:65532
EXPOSE 8086
ENTRYPOINT ["/furigana", "serve"]
