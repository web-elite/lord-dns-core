#!/usr/bin/env bash
set -Eeuo pipefail
[[ "$EUID" -eq 0 ]] || { echo "Run as root."; exit 1; }
[[ -r /dev/tty ]] || { echo "Interactive SSH terminal required."; exit 1; }
. /etc/os-release
[[ "$ID" == ubuntu ]] || { echo "Ubuntu is required."; exit 1; }
command -v ss >/dev/null || { echo "ss is required (iproute2)."; exit 1; }
command -v python3 >/dev/null || { echo "Python 3 is required."; exit 1; }

SOURCE_DIR="$PWD"
GO_VERSION="${GO_VERSION:-1.27.4}"
ARCH=$(dpkg --print-architecture)
case "$ARCH" in amd64) GO_ARCH=amd64 ;; arm64) GO_ARCH=arm64 ;; *) echo "Unsupported architecture: $ARCH"; exit 1 ;; esac

echo "=== Lord DNS Iran node: isolated installation ==="
echo "No existing web server, Docker, VPN, tunnel, firewall, or resolver configuration will be modified."
mapfile -t IPS < <(ip -o -4 addr show scope global | awk '{split($4,a,"/"); print a[1]}' | sort -u)
if (("${#IPS[@]}")); then
  echo "Detected global IPv4 addresses:"
  printf '  %s\n' "${IPS[@]}"
fi
read -r -p "DNS bind IP [127.0.0.1; enter a public IP to serve clients]: " BIND_IP </dev/tty
BIND_IP=${BIND_IP:-127.0.0.1}
read -r -p "DNS listen port [53]: " DNS_PORT </dev/tty
DNS_PORT=${DNS_PORT:-53}
read -r -p "Upstream DNS host:port [1.1.1.1:53]: " UPSTREAM </dev/tty
UPSTREAM=${UPSTREAM:-1.1.1.1:53}
read -r -p "Enable UDP? [Y/n]: " ENABLE_UDP </dev/tty
ENABLE_UDP=${ENABLE_UDP:-Y}
read -r -p "Enable TCP? [Y/n]: " ENABLE_TCP </dev/tty
ENABLE_TCP=${ENABLE_TCP:-Y}
[[ "$ENABLE_UDP" =~ ^[Yy]$ || "$ENABLE_UDP" =~ ^[Nn]$ ]] || { echo "Invalid UDP choice."; exit 1; }
[[ "$ENABLE_TCP" =~ ^[Yy]$ || "$ENABLE_TCP" =~ ^[Nn]$ ]] || { echo "Invalid TCP choice."; exit 1; }
[[ "$ENABLE_UDP" =~ ^[Yy]$ || "$ENABLE_TCP" =~ ^[Yy]$ ]] || { echo "At least one transport must be enabled."; exit 1; }
read -r -p "Panel config API URL [https://panel.lorddns.ir/api/v1/config]: " CONFIG_URL </dev/tty
CONFIG_URL=${CONFIG_URL:-https://panel.lorddns.ir/api/v1/config}
read -r -p "Paste LORD_DNS_NODE_TOKEN: " NODE_TOKEN </dev/tty
read -r -p "Paste LORD_DNS_PUBLIC_KEY (base64 Ed25519): " PUBLIC_KEY </dev/tty
read -r -p "Config sync interval [60s]: " POLL_INTERVAL </dev/tty
POLL_INTERVAL=${POLL_INTERVAL:-60s}
read -r -p "Rate limit per source IP, queries/second [25]: " RATE </dev/tty
RATE=${RATE:-25}
read -r -p "Rate limit burst [50]: " BURST </dev/tty
BURST=${BURST:-50}

python3 - "$BIND_IP" "$DNS_PORT" "$UPSTREAM" "$CONFIG_URL" "$NODE_TOKEN" "$PUBLIC_KEY" "$POLL_INTERVAL" "$RATE" "$BURST" <<'PY'
import base64, ipaddress, re, sys, urllib.parse
ip, port, upstream, url, token, pub, interval, rate, burst = sys.argv[1:]
try:
    ipaddress.ip_address(ip)
    p=int(port); assert 1 <= p <= 65535
    host, up_port=upstream.rsplit(':',1); assert host and 1 <= int(up_port) <= 65535
    u=urllib.parse.urlparse(url); assert u.scheme == 'https' and u.hostname
    assert len(token) >= 32
    assert len(base64.b64decode(pub, validate=True)) == 32
    assert re.fullmatch(r'[1-9][0-9]*(ms|s|m|h)', interval)
    assert 0 < float(rate) <= 100000 and 1 <= float(burst) <= 1000000
except Exception as e:
    raise SystemExit(f"Invalid configuration: {e}")
PY

# Bind-test only the selected address/port. No service is stopped or reconfigured.
python3 - "$BIND_IP" "$DNS_PORT" "$ENABLE_UDP" "$ENABLE_TCP" <<'PY'
import socket, sys
ip, port, udp, tcp = sys.argv[1], int(sys.argv[2]), sys.argv[3].lower().startswith('y'), sys.argv[4].lower().startswith('y')
family=socket.AF_INET6 if ':' in ip else socket.AF_INET
for enabled, typ, label in ((udp,socket.SOCK_DGRAM,'UDP'),(tcp,socket.SOCK_STREAM,'TCP')):
    if not enabled: continue
    s=socket.socket(family,typ)
    try:
        s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,0)
        s.bind((ip,port))
    except OSError as e:
        raise SystemExit(f"SAFE STOP: {label} {ip}:{port} is unavailable ({e}). Nothing has been installed or changed. Choose another IP/port or resolve the conflict manually.")
    finally: s.close()
PY

echo
LISTEN_ADDR=$(python3 - "$BIND_IP" "$DNS_PORT" <<'PYADDR'
import ipaddress,sys
ip=ipaddress.ip_address(sys.argv[1])
print(f"[{ip}]:{sys.argv[2]}" if ip.version == 6 else f"{ip}:{sys.argv[2]}")
PYADDR
)
echo "Review: DNS=$LISTEN_ADDR UDP=$ENABLE_UDP TCP=$ENABLE_TCP upstream=$UPSTREAM"
read -r -p "Continue? [y/N]: " CONFIRM </dev/tty
[[ "$CONFIRM" =~ ^[Yy]$ ]] || { echo "Cancelled; no changes made."; exit 0; }

# Only install build prerequisites. No Unbound, firewall, Docker, or web-server packages.
if ! apt-get update; then
  echo "WARNING: Some third-party APT indexes failed; continuing with available signed indexes."
fi
DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends ca-certificates curl tar
if ! id -u lorddns >/dev/null 2>&1; then
  useradd --system --home /var/lib/lord-dns --shell /usr/sbin/nologin lorddns
fi
install -d -o lorddns -g lorddns -m 0750 /var/lib/lord-dns
install -d -o root -g lorddns -m 0750 /etc/lord-dns

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-${GO_ARCH}.tar.gz" -o "$tmp/go.tgz"
tar -C "$tmp" -xzf "$tmp/go.tgz"
export GOROOT="$tmp/go" PATH="$tmp/go/bin:$PATH" GOMODCACHE="$tmp/modcache" GOCACHE="$tmp/buildcache" GOMAXPROCS=1
export GOPROXY="https://proxy.golang.org,direct"
# Build in a temporary source copy: go mod tidy/go build must not dirty /opt/lord-dns-core.
mkdir -p "$tmp/src"
cp go.mod "$tmp/src/go.mod"
[[ ! -f go.sum ]] || cp go.sum "$tmp/src/go.sum"
cp -a cmd internal "$tmp/src/"
cd "$tmp/src"
go mod download codeberg.org/miekg/dns@v0.6.147
go mod tidy
go mod verify
GOFLAGS="-mod=mod -p=1" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$tmp/lord-dns" ./cmd/lord-dns
install -o root -g root -m 0755 "$tmp/lord-dns" /usr/local/bin/lord-dns
cd "$SOURCE_DIR"

# Refuse to overwrite an existing Lord DNS installation's config.
if [[ -e /etc/lord-dns/core.env ]]; then
  echo "Existing /etc/lord-dns/core.env found; preserving it."
  echo "Binary updated. Review the existing config and restart manually after validation."
  exit 0
fi
umask 027
cat > /etc/lord-dns/core.env <<EOF
LORD_DNS_LISTEN=$LISTEN_ADDR
LORD_DNS_ENABLE_UDP=$ENABLE_UDP
LORD_DNS_ENABLE_TCP=$ENABLE_TCP
LORD_DNS_UPSTREAM=$UPSTREAM
LORD_DNS_CONFIG_URL=$CONFIG_URL
LORD_DNS_NODE_TOKEN=$NODE_TOKEN
LORD_DNS_PUBLIC_KEY=$PUBLIC_KEY
LORD_DNS_CACHE=/var/lib/lord-dns/config.cache.json
LORD_DNS_POLL_INTERVAL=$POLL_INTERVAL
LORD_DNS_RATE_PER_SECOND=$RATE
LORD_DNS_RATE_BURST=$BURST
EOF
chown root:lorddns /etc/lord-dns/core.env
chmod 0640 /etc/lord-dns/core.env
install -o root -g root -m 0644 deploy/iran/lord-dns.service /etc/systemd/system/lord-dns.service
systemctl daemon-reload
if ! systemctl enable --now lord-dns; then
  systemctl disable --now lord-dns >/dev/null 2>&1 || true
  echo "Lord DNS failed to start. Existing unrelated services were not changed."
  journalctl -u lord-dns -n 60 --no-pager || true
  exit 1
fi
systemctl is-active --quiet lord-dns || { echo "Lord DNS is not active."; exit 1; }
echo "Lord DNS installed and active on $BIND_IP:$DNS_PORT."
echo "No firewall rules were changed. Do not expose the selected port until you explicitly configure your firewall."
