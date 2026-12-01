ARG ALPINE_VERSION=3.22

FROM alpine:${ALPINE_VERSION}
ARG GO_VERSION

RUN test -n "${GO_VERSION}" \
    && apk add --no-cache nodejs git build-base npm bash zstd brotli gzip rust cargo rust-wasm \
    && apk add --no-cache --virtual .go-bootstrap go \
    && GOBIN=/tmp/go-dl GOTOOLCHAIN=local go install golang.org/dl/go${GO_VERSION}@latest \
    && /tmp/go-dl/go${GO_VERSION} download \
    && mv /root/sdk/go${GO_VERSION} /usr/local/go \
    && rm -f /usr/local/go/*.tar.gz \
    && rm -rf /tmp/go-dl /root/sdk /root/go /root/.cache/go-build \
    && apk del .go-bootstrap

ENV PATH="/usr/local/go/bin:${PATH}"

LABEL org.opencontainers.image.source="https://github.com/TecharoHQ/anubis"
