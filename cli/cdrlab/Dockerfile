# The rules of a service image apply to this image. It has no web stage, because cdrlab has no web UI.
# Keep the Go version the same as in mise.toml; mise run lint checks it.
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS build

ENV CGO_ENABLED=0
WORKDIR /src
ARG TARGETOS TARGETARCH

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY pkg/ pkg/
COPY cli/cdrlab/ cli/cdrlab/
# The release mode's compose project, which the binary embeds.
COPY composeproject.go compose.yaml ./
COPY lab/ lab/
COPY services/register/seed/example.json services/register/seed/

COPY tools/notices/ tools/notices/
# The notices tool runs on the build platform, but it lists the target platform's dependencies.
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -o /tmp/notices ./tools/notices && mkdir -p /out && \
    GOOS=$TARGETOS GOARCH=$TARGETARCH /tmp/notices ./cli/cdrlab/cmd/cdrlab > /out/third-party-notices.txt

ARG BUILD_COMMIT=unknown BUILD_COMMIT_SHORT=unknown BUILD_TIME=unknown BUILD_ID=local
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    buildinfo=github.com/lukemundy/cdr-lab/pkg/platform/buildinfo && \
    GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/cdrlab -ldflags="-s -w \
      -X ${buildinfo}.commit=${BUILD_COMMIT} \
      -X ${buildinfo}.commitShort=${BUILD_COMMIT_SHORT} \
      -X ${buildinfo}.buildTime=${BUILD_TIME} \
      -X ${buildinfo}.id=${BUILD_ID}" \
      ./cli/cdrlab/cmd/cdrlab

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5

LABEL org.opencontainers.image.source=https://github.com/lukemundy/cdr-lab \
      org.opencontainers.image.licenses=Apache-2.0
COPY --from=build /out/cdrlab /cdrlab
# The Apache License 2.0 requires the licence and the NOTICE file with each copy of the work.
COPY LICENSE NOTICE /licenses/
# The Go modules' licences require their notices with each copy of their code.
COPY --from=build /out/third-party-notices.txt /licenses/go/
ENTRYPOINT ["/cdrlab"]
