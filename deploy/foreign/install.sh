#!/usr/bin/env bash
set -Eeuo pipefail
[[ "$EUID" -eq 0 ]] || { echo "Run as root."; exit 1; }
[[ -r /dev/tty ]] || { echo "Interactive SSH terminal required."; exit 1; }
. /etc/os-release
[[ "$ID" == ubuntu ]] || { echo "Ubuntu is required."; exit 1; }
command -v python3 >/dev/null || { echo "Python 3 is required."; exit 1; }

SOURCE_DIR="$PWD"
GO_VERSION="${GO_VERSION:-1.27.4}"
ARCH=$(dpkg --print-architecture)
case "$ARCH" in amd64) GO_ARCH=amd64 ;; arm64) GO_ARCH=arm64 ;; *) echo "Unsupported architecture: $ARCH"; exit 1 ;; esac

echo "=== Lord DNS foreign relay: isolated installation ==="
echo "No existing web server, Docker, VPN, tunnel, firewall, or resolver configuration will be modified."
read -r -p "Relay bind IP [127.0.0.1; enter 0.0.0.0 to listen on all IPv4]: " BIND_IP </dev/tty
BIND_IP=${BIND_IP:-127.0.0.1}
read -r -p "TCP listen port [18443; choose 443 only if it is free]: " TCP_PORT </dev/tty
TCP_PORT=${TCP_PORT:-18443}
read -r -p "TCP mode [tls-sni/static] (default tls-sni): " TCP_MODE </dev/tty
TCP_MODE=${TCP_MODE:-tls-sni}
if [[ "$TCP_MODE" == "tls-sni" ]]; then
  read -r -p "TLS SNI domain: " DOMAIN </dev/tty
else
  DOMAIN=""
fi
read -r -p "TCP upstream host:port: " TCP_UPSTREAM </dev/tty
read -r -p "Enable UDP listener? [y/N]: " ENABLE_UDP </dev/tty
ENABLE_UDP=${ENABLE_UDP:-N}
if [[ "$ENABLE_UDP" =~ ^[Yy]$ ]]; then
  read -r -p "UDP listen port [3478]: " UDP_PORT </dev/tty
  UDP_PORT=${UDP_PORT:-3478}
  read -r -p "UDP upstream host:port: " UDP_UPSTREAM </dev/tty
else
  UDP_PORT=""
  UDP_UPSTREAM=""
fi

python3 - "$BIND_IP" "$TCP_PORT" "$TCP_MODE" "$DOMAIN" "$TCP_UPSTREAM" "$ENABLE_UDP" "$UDP_PORT" "$UDP_UPSTREAM" <<'PY'
import ipaddress, re, sys
ip, tcp_port, mode, domain, tcp_up, udp_on, udp_port, udp_up = sys.argv[1:]
def endpoint(v):
    host, port=v.rsplit(':',1); assert host and 1 <= int(port) <= 65535
try:
    ipaddress.ip_address(ip)
    assert 1 <= int(tcp_port) <= 65535
    assert mode in ('tls-sni','static')
    endpoint(tcp_up)
    if mode == 'tls-sni':
        assert domain and len(domain) <= 253 and re.fullmatch(r'(?i)([a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)*[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?',domain)
    if udp_on.lower().startswith('y'):
        assert 1 <= int(udp_port) <= 65535
        endpoint(udp_up)
except Exception as e:
    raise SystemExit(f"Invalid relay configuration: {e}")
PY

python3 - "$BIND_IP" "$TCP_PORT" "$ENABLE_UDP" "$UDP_PORT" <<'PY'
import socket, sys
ip, tcp_port, udp_on, udp_port=sys.argv[1],int(sys.argv[2]),sys.argv[3].lower().startswith('y'),int(sys.argv[4] or 0)
family=socket.AF_INET6 if ':' in ip else socket.AF_INET
for port,typ,label in ((tcp_port,socket.SOCK_STREAM,'TCP'),(udp_port,socket.SOCK_DGRAM,'UDP')):
    if not port: continue
    s=socket.socket(family,typ)
    try:
        s.setsockopt(socket.SOL_SOCKET,socket.SO_REUSEADDR,0)
        s.bind((ip,port))
    except OSError as e:
        raise SystemExit(f"SAFE STOP: {label} {ip}:{port} unavailable ({e}). Nothing has been installed or changed. Choose another port.")
    finally: s.close()
PY

echo
TCP_LISTEN=$(python3 - "$BIND_IP" "$TCP_PORT" <<'PYADDR'
import ipaddress,sys
ip=ipaddress.ip_address(sys.argv[1])
print(f"[{ip}]:{sys.argv[2]}" if ip.version == 6 else f"{ip}:{sys.argv[2]}")
PYADDR
)
echo "Review: TCP $TCP_LISTEN ($TCP_MODE) -> $TCP_UPSTREAM; UDP enabled=$ENABLE_UDP"
read -r -p "Continue? [y/N]: " CONFIRM </dev/tty
[[ "$CONFIRM" =~ ^[Yy]$ ]] || { echo "Cancelled; no changes made."; exit 0; }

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
# Build in a temporary source copy: module operations must not dirty /opt/lord-dns-core.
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

if [[ -e /etc/lord-dns/relay.env || -e /etc/lord-dns/relay.json ]]; then
  echo "Existing Lord DNS relay configuration found; preserving it."
  echo "Binary updated. Review existing config and restart manually after validation."
  exit 0
fi
python3 - "$BIND_IP" "$TCP_PORT" "$TCP_MODE" "$DOMAIN" "$TCP_UPSTREAM" "$ENABLE_UDP" "$UDP_PORT" "$UDP_UPSTREAM" > /etc/lord-dns/relay.json <<'PY'
import json,sys
ip,port,mode,domain,upstream,udp_on,udp_port,udp_up=sys.argv[1:]
tcp={"listen":(f"[{ip}]:{port}" if ":" in ip else f"{ip}:{port}"),"mode":mode}
if mode=="static": tcp["upstream"]=upstream
else: tcp["targets"]=[{"domain":domain.lower().rstrip('.'),"include_subdomains":True,"upstream":upstream}]
data={"tcp":[tcp],"udp":[]}
if udp_on.lower().startswith('y'):
    data["udp"].append({"listen":(f"[{ip}]:{udp_port}" if ":" in ip else f"{ip}:{udp_port}"),"upstream":udp_up})
print(json.dumps(data,indent=2))
PY
printf 'LORD_RELAY_CONFIG=/etc/lord-dns/relay.json\n' > /etc/lord-dns/relay.env
chown root:lorddns /etc/lord-dns/relay.env /etc/lord-dns/relay.json
chmod 0640 /etc/lord-dns/relay.env /etc/lord-dns/relay.json
install -o root -g root -m 0644 deploy/foreign/lord-dns-relay.service /etc/systemd/system/lord-dns-relay.service
systemctl daemon-reload
if ! systemctl enable --now lord-dns-relay; then
  systemctl disable --now lord-dns-relay >/dev/null 2>&1 || true
  echo "Relay failed to start. Existing unrelated services were not changed."
  journalctl -u lord-dns-relay -n 60 --no-pager || true
  exit 1
fi
systemctl is-active --quiet lord-dns-relay || { echo "Relay is not active."; exit 1; }
echo "Lord DNS Relay installed and active."
echo "No firewall rules were changed. Open only configured ports after reviewing them."
