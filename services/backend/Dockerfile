FROM golang:1.26.12-alpine AS builder

WORKDIR /go/src/parkly

RUN apk add --no-cache ca-certificates git tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p out/ && go build -o ./out/parkly-web ./cmd/parkly-web/main.go || exit 1

FROM alpine:3.21 AS production

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /go/src/parkly

COPY --from=builder /go/src/parkly/out/parkly-web ./out/parkly-web
COPY --from=builder /go/src/parkly/configs ./configs
COPY --from=builder /go/src/parkly/db ./db

RUN addgroup -g 1001 nonroot && \
    adduser -D -u 1001 -G nonroot nonroot && \
    chown -R nonroot:nonroot /go/src/parkly && \
    chmod 755 /go/src/parkly && \
    chmod 755 /go/src/parkly/out/parkly-web

USER nonroot

EXPOSE 8080

HEALTHCHECK --interval=30s --timeout=5s --start-period=15s --retries=3 \
    CMD wget -qO- http://localhost:8080/health || exit 1

ENTRYPOINT ["/go/src/parkly/out/parkly-web"]

CMD ["--config", "/go/src/parkly/configs/config.yaml"]
