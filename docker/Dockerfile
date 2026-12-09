# Development image: Go toolchain plus lint, vuln and test-data tools.
FROM golang:1.27-trixie

RUN apt-get update \
    && apt-get install -y --no-install-recommends openssh-client putty-tools make git \
    && rm -rf /var/lib/apt/lists/*

ENV GOBIN=/usr/local/bin
RUN go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@latest \
    && go install golang.org/x/vuln/cmd/govulncheck@latest \
    && rm -rf /root/.cache /go/pkg

# Run as the host user so files created in the bind mount keep the right owner.
ARG UID=1000
ARG GID=1000
RUN groupadd -g "${GID}" dev 2>/dev/null || true \
    && useradd -m -u "${UID}" -g "${GID}" -s /bin/bash dev \
    && mkdir -p /home/dev/.cache /home/dev/go \
    && chown -R "${UID}:${GID}" /home/dev
USER dev
ENV GOPATH=/home/dev/go GOCACHE=/home/dev/.cache/go-build GOLANGCI_LINT_CACHE=/home/dev/.cache/golangci-lint
WORKDIR /src
