# Build it from services/, because it needs shared/ and protos/:
#   docker build -f notification/Dockerfile -t parkly/notification .

FROM --platform=$BUILDPLATFORM golang:1.26.12-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build

ENV CGO_ENABLED=0 GOWORK=off

WORKDIR /src/notification

# Its own layer, so modules are only downloaded again when a go.mod or go.sum changes.
COPY protos/go.mod protos/go.sum /src/protos/
COPY shared/go.mod shared/go.sum /src/shared/
COPY notification/go.mod notification/go.sum ./
RUN go mod download

COPY protos/ /src/protos/
COPY shared/ /src/shared/
COPY notification/ ./

# The compiler runs on the building machine and builds for the target one, without emulation.
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/root/.cache/go-build \
    GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o /out/notification ./cmd

# No shell and no package manager: CA certificates, time zones and an unprivileged user.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

# Root owns /app, so the service can't change its own program or migrations. WORKDIR has to
# come after: it would create /app for the image's user.
COPY --from=build --chown=0:0 --chmod=0555 /out/notification /app/
COPY --chown=0:0 notification/db/migrations/ /app/db/migrations/

WORKDIR /app

# The nonroot user as a number: Kubernetes can't check runAsNonRoot against a name.
USER 65532:65532

# HTTP and metrics.
EXPOSE 8080 9469

# There is no configuration in the image, because the example one holds default passwords.
# Mount it at /app/configs/config.yaml, and the keys it names; without it the service stops.
ENTRYPOINT ["/app/notification"]
