FROM --platform=$BUILDPLATFORM golang:1.24-alpine3.20 AS builder

ARG TARGETPLATFORM
ARG TARGETARCH
ARG TARGETOS

WORKDIR /code

RUN apk add --no-cache curl ca-certificates build-base 

COPY ./internal /code/internal
COPY ./cmd /code/cmd
COPY ./go.* /code

RUN go mod download

RUN case "${TARGETPLATFORM}" in \
        "linux/amd64")  GOARCH=amd64 ;; \
        "linux/arm64")  GOARCH=arm64 ;; \
        "linux/arm/v7") GOARCH=arm  ;; \
        *) echo "Unsupported platform: ${TARGETPLATFORM}" && exit 1 ;; \
    esac && \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$GOARCH go build \
        -o build/sonarrproxy \
        -ldflags='-s -w -extldflags "-static"' \
        cmd/sonarrproxy/main.go

FROM --platform=$BUILDPLATFORM alpine:3.20
ENV CERT_PATH "/certs/skyhook.sonarr.tv.crt"
ENV CERT_KEY_PATH "/certs/skyhook.sonarr.tv.key"
COPY --from=builder /etc/ssl/certs /etc/ssl/certs
COPY --from=builder /code/build/sonarrproxy /bin/sonarrproxy

ENTRYPOINT ["/bin/sonarrproxy"]