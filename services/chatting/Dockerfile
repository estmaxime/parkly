FROM golang:1.26.12-alpine AS builder

ENV CGO_ENABLED=0 GOWORK=off

WORKDIR /src/chatting

COPY protos/go.mod protos/go.sum /src/protos/
COPY shared/go.mod shared/go.sum /src/shared/
COPY chatting/go.mod chatting/go.sum ./
RUN go mod download

COPY protos/ /src/protos/
COPY shared/ /src/shared/
COPY chatting/ ./
RUN go build -trimpath -ldflags="-s -w" -o /out/chatting ./cmd

FROM alpine:3.25

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -H -u 10001 chatting

WORKDIR /app

COPY --from=builder /out/chatting ./chatting
COPY chatting/db/migrations ./db/migrations
COPY chatting/configs/config.example.yaml ./configs/config.yaml

# The example configuration logs for a person at a terminal.
ENV LOG_FORMAT=json

USER chatting

EXPOSE 8085 9468

ENTRYPOINT ["/app/chatting"]
CMD ["-config", "configs/config.yaml"]
