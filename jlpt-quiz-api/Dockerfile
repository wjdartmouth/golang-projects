FROM golang:1.27-alpine AS builder
ARG GO_TAGS=""
RUN --mount=type=bind,target=/src \
    --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=secret,id=build_ca \
    set -eu; \
    if [ -f /run/secrets/build_ca ]; then export SSL_CERT_FILE=/run/secrets/build_ca; fi; \
    cd /src/jlpt-quiz-api; \
    CGO_ENABLED=0 GOOS=linux go build -mod=readonly -tags "$GO_TAGS" -trimpath -ldflags="-s -w" -o /app/server .

FROM scratch
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /app/server /server
USER 65532:65532
EXPOSE 8083
ENV PORT=8083
ENTRYPOINT ["/server"]
