#!/usr/bin/env bash
set -Eeuo pipefail
if [[ "$EUID" -ne 0 ]]; then echo "Run as root: sudo bash deploy/foreign/install.sh"; exit 1; fi
GO_VERSION=$(printenv GO_VERSION || echo 1.27.4)
ARCH=$(dpkg --print-architecture)
case "$ARCH" in amd64) GO_ARCH=amd64 ;; arm64) GO_ARCH=arm64 ;; *) echo "Unsupported architecture: $ARCH"; exit 1 ;; esac
GO_TARBALL="go$GO_VERSION.linux-$GO_ARCH.tar.gz"
apt-get update
DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates curl tar
if ! id -u lorddns >/dev/null 2>&1; then useradd --system --home /var/lib/lord-dns --shell /usr/sbin/nologin lorddns; fi
install -d -o lorddns -g lorddns -m 0750 /var/lib/lord-dns
install -d -o root -g lorddns -m 0750 /etc/lord-dns
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://go.dev/dl/$GO_TARBALL" -o "$tmp/go.tgz"
tar -C /usr/local -xzf "$tmp/go.tgz"
tar -C "$tmp" -xzf "$tmp/go.tgz"
export GOROOT="$tmp/go" PATH="$tmp/go/bin:$PATH"
export GOMODCACHE="$tmp/modcache" GOCACHE="$tmp/buildcache" GOMAXPROCS=1 GOFLAGS=-p=1
cd "$(git rev-parse --show-toplevel)"
go mod tidy
gofmt -w cmd internal
mkdir -p bin
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/lord-dns ./cmd/lord-dns
install -o root -g root -m 0755 bin/lord-dns /usr/local/bin/lord-dns
rm -rf /usr/local/go
if [[ ! -f /etc/lord-dns/relay.env ]]; then install -o root -g lorddns -m 0640 deploy/foreign/relay.env.example /etc/lord-dns/relay.env; fi
if [[ ! -f /etc/lord-dns/relay.json ]]; then install -o root -g lorddns -m 0640 deploy/foreign/relay.json.example /etc/lord-dns/relay.json; fi
install -o root -g root -m 0644 deploy/foreign/lord-dns-relay.service /etc/systemd/system/lord-dns-relay.service
systemctl daemon-reload
systemctl enable lord-dns-relay
echo "Edit /etc/lord-dns/relay.json and replace sample upstreams before starting."
echo "Open only the TCP/UDP ports explicitly configured in relay.json."
