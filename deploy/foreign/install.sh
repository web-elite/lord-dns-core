#!/usr/bin/env bash
set -Eeuo pipefail
[[ "$EUID" -eq 0 ]] || { echo "Run as root."; exit 1; }
[[ -r /dev/tty ]] || { echo "Interactive terminal required."; exit 1; }
. /etc/os-release
[[ "$ID" == ubuntu ]] || { echo "Ubuntu is required."; exit 1; }
GO_VERSION="${GO_VERSION:-1.27.4}"
ARCH=$(dpkg --print-architecture)
case "$ARCH" in amd64) GO_ARCH=amd64 ;; arm64) GO_ARCH=arm64 ;; *) echo "Unsupported architecture: $ARCH"; exit 1 ;; esac
if ! apt-get update; then
  echo "WARNING: Some third-party APT repositories failed. Continuing with available signed package indexes."
fi
DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates curl tar
if ! id -u lorddns >/dev/null 2>&1; then useradd --system --home /var/lib/lord-dns --shell /usr/sbin/nologin lorddns; fi
install -d -o lorddns -g lorddns -m 0750 /var/lib/lord-dns
install -d -o root -g lorddns -m 0750 /etc/lord-dns
tmp=$(mktemp -d); trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz" -o "$tmp/go.tgz"
tar -C "$tmp" -xzf "$tmp/go.tgz"
export GOROOT="$tmp/go" PATH="$tmp/go/bin:$PATH" GOMODCACHE="$tmp/modcache" GOCACHE="$tmp/buildcache" GOMAXPROCS=1 GOFLAGS=-p=1
go mod tidy
mkdir -p bin
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/lord-dns ./cmd/lord-dns
install -o root -g root -m 0755 bin/lord-dns /usr/local/bin/lord-dns
if [[ ! -f /etc/lord-dns/relay.env ]]; then
  echo "=== Foreign relay setup ==="
  read -r -p "TCP listen port [443]: " TCP_PORT </dev/tty; TCP_PORT=${TCP_PORT:-443}
  [[ "$TCP_PORT" =~ ^[0-9]+$ ]] && (( TCP_PORT >= 1 && TCP_PORT <= 65535 )) || { echo "Invalid port."; exit 1; }
  read -r -p "TLS SNI domain to route (e.g. game.example.com): " DOMAIN </dev/tty
  read -r -p "TCP upstream host:port: " UPSTREAM </dev/tty
  [[ -n "$DOMAIN" && "$UPSTREAM" == *:* ]] || { echo "Domain and host:port upstream are required."; exit 1; }
  umask 027
  cat > /etc/lord-dns/relay.json <<EOF
{
  "tcp": [{
    "listen": ":$TCP_PORT",
    "mode": "tls-sni",
    "targets": [{
      "domain": "$DOMAIN",
      "include_subdomains": true,
      "upstream": "$UPSTREAM"
    }]
  }],
  "udp": []
}
EOF
  echo 'LORD_RELAY_CONFIG=/etc/lord-dns/relay.json' > /etc/lord-dns/relay.env
  chown root:lorddns /etc/lord-dns/relay.env /etc/lord-dns/relay.json
  chmod 0640 /etc/lord-dns/relay.env /etc/lord-dns/relay.json
else echo "Keeping existing relay configuration"; fi
install -o root -g root -m 0644 deploy/foreign/lord-dns-relay.service /etc/systemd/system/lord-dns-relay.service
systemctl daemon-reload
systemctl enable --now lord-dns-relay
echo "Relay service is enabled and running. Open only configured TCP/UDP ports in the firewalls."
systemctl --no-pager --full status lord-dns-relay || true
