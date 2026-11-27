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
DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates curl tar unbound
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
if [[ ! -f /etc/lord-dns/core.env ]]; then
  echo "=== Iran DNS node setup ==="
  read -r -p "Panel config API URL [https://panel.example.com/api/v1/config]: " CONFIG_URL </dev/tty
  CONFIG_URL=${CONFIG_URL:-https://panel.example.com/api/v1/config}
  read -r -p "Paste LORD_DNS_NODE_TOKEN from panel installer: " NODE_TOKEN </dev/tty
  read -r -p "Paste LORD_DNS_PUBLIC_KEY from panel installer: " PUBLIC_KEY </dev/tty
  [[ ${#NODE_TOKEN} -ge 32 && -n "$PUBLIC_KEY" ]] || { echo "Invalid token or public key."; exit 1; }
  umask 077
  cat > /etc/lord-dns/core.env <<EOF
LORD_DNS_LISTEN=:53
LORD_DNS_UPSTREAM=127.0.0.1:5335
LORD_DNS_CONFIG_URL=$CONFIG_URL
LORD_DNS_NODE_TOKEN=$NODE_TOKEN
LORD_DNS_PUBLIC_KEY=$PUBLIC_KEY
LORD_DNS_CACHE=/var/lib/lord-dns/config.cache.json
LORD_DNS_POLL_INTERVAL=60s
LORD_DNS_RATE_PER_SECOND=25
LORD_DNS_RATE_BURST=50
EOF
  chown root:lorddns /etc/lord-dns/core.env; chmod 0640 /etc/lord-dns/core.env
else echo "Keeping existing /etc/lord-dns/core.env"; fi
install -o root -g root -m 0644 deploy/iran/unbound-lord-dns.conf /etc/unbound/unbound.conf.d/lord-dns.conf
unbound-checkconf
systemctl enable --now unbound
install -o root -g root -m 0644 deploy/iran/lord-dns.service /etc/systemd/system/lord-dns.service
systemctl daemon-reload
systemctl enable --now lord-dns
echo "DNS service is enabled and running. Allow UDP/TCP 53 in both host and provider firewalls; never expose 5335."
systemctl --no-pager --full status lord-dns || true
