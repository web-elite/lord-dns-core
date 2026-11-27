# نصب روی سرور خارج — Ubuntu 24.04

این سرور فقط Relay است؛ پنل، SQLite و Unbound نصب نمی‌شوند.

```bash
sudo apt-get update
sudo apt-get install -y git
git clone https://github.com/web-elite/lord-dns-core.git
cd lord-dns-core
sudo bash deploy/foreign/install.sh
```

فایل /etc/lord-dns/relay.json را ویرایش کنید. قبل از اجرا مقصدهای نمونه را با سرورهای واقعی مورد تأیید خودتان جایگزین کنید.

TLS SNI برای چند دامنه روی یک listener:

```json
{
  "tcp": [{
    "listen": ":443",
    "mode": "tls-sni",
    "targets": [
      {"domain":"login.example.net","include_subdomains":true,"upstream":"198.51.100.10:443"},
      {"domain":"cdn.example.org","include_subdomains":true,"upstream":"198.51.100.20:443"}
    ]
  }],
  "udp": [{"listen":":3478","upstream":"198.51.100.30:3478"}]
}
```

برای TCP، TLS تا مقصد اصلی end-to-end باقی می‌ماند. برای UDP هر listener فقط یک upstream دارد؛ QUIC SNI در نسخه فعلی route نمی‌شود.

```bash
sudo systemctl restart lord-dns-relay
sudo systemctl status lord-dns-relay --no-pager
```

فقط پورت‌هایی را در Firewall باز کنید که در relay.json تعریف شده‌اند. آدرس‌های TEST-NET نمونه قابل استفاده در اینترنت عمومی نیستند.
