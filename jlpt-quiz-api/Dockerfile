FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
ARG GO_TAGS=""
RUN if [ -n "$GO_TAGS" ]; then \
      CGO_ENABLED=0 GOOS=linux go build -tags "$GO_TAGS" -ldflags="-s -w" -o server .; \
    else \
      CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server .; \
    fi

FROM scratch
COPY --from=builder /app/server /server
EXPOSE 8083
ENV PORT=8083
ENTRYPOINT ["/server"]
