# Lord DNS Core

هسته سبک DNS و Relay پروژه Lord DNS؛ نوشته‌شده با Go و قابل Build به یک باینری مستقل.

- DNS Policy روی سرور ایران، UDP و TCP پورت 53
- Unbound محلی برای Recursive DNS، Cache و DNSSEC
- دریافت Snapshot تنظیمات از پنل با HTTPS و Bearer token
- بررسی امضای Ed25519، ذخیره اتمیک آخرین Snapshot معتبر و رد نسخه قدیمی‌تر
- Rule عمومی و Rule وابسته به IP برای A و AAAA
- Rate limit محدود به IP مبدأ با سقف تعداد bucket
- Relay در سرور خارج: TCP static، TCP TLS-SNI و UDP با یک upstream ثابت برای هر listener
- systemd و Installer برای Ubuntu 24.04؛ بدون Docker، MySQL، Redis یا Node.js

## نصب روی سرور ایران

راهنمای کامل: [docs/INSTALL-IRAN.md](docs/INSTALL-IRAN.md)

```bash
sudo apt-get update
sudo apt-get install -y git
git clone https://github.com/web-elite/lord-dns-core.git
cd lord-dns-core
sudo bash deploy/iran/install.sh
```

پس از نصب، فایل زیر را ویرایش کنید و URL پنل، Node Token و کلید عمومی Ed25519 را قرار دهید:

```bash
sudo nano /etc/lord-dns/core.env
sudo systemctl restart lord-dns
```

Unbound فقط روی `127.0.0.1:5335` گوش می‌دهد. پورت عمومی DNS فقط UDP/TCP 53 است. پورت 5335 را در Firewall باز نکنید.

## نصب روی سرور خارج

راهنما: [docs/INSTALL-FOREIGN.md](docs/INSTALL-FOREIGN.md)

```bash
sudo apt-get update
sudo apt-get install -y git
git clone https://github.com/web-elite/lord-dns-core.git
cd lord-dns-core
sudo bash deploy/foreign/install.sh
```

بعد از نصب، `/etc/lord-dns/relay.json` را با مقصدهای واقعی و تست‌شده تنظیم کنید. آدرس‌های موجود در فایل نمونه TEST-NET هستند و در اینترنت عمومی کار نمی‌کنند.

## فرمان‌های توسعه

```bash
go mod tidy
go test ./...
go vet ./...
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o bin/lord-dns ./cmd/lord-dns
```

فرمان‌های باینری:

```bash
lord-dns dns
lord-dns relay
lord-dns version
```

## محدودیت‌های مهم نسخه فعلی

- DNS به‌تنهایی محدودیت Region یا IP را دور نمی‌زند؛ برای ترافیک مقصد باید Relay درست و منطبق با پروتکل و پورت بازی پیکربندی شود.
- Relay TCP می‌تواند بر اساس TLS SNI مقصد را انتخاب کند؛ UDP در این نسخه بر اساس listener/port به یک upstream ثابت می‌رود.
- UDP/QUIC SNI routing و ECH-aware routing پیاده نشده است.
- یک DNS node عمومی در ایران، نقطه شکست واحد است؛ سرور خارج در نسخه فعلی Relay است، نه DNS failover دوم.
- Ruleهای ثبت‌شده بر اساس IP عمومی مبدأ هستند؛ CGNAT ممکن است چند کاربر را پشت یک IP قرار دهد.
- قبل از فعال‌سازی عمومی، روی بازی‌ها/پروتکل‌های واقعی تست و DDoS protection سمت ارائه‌دهنده را فعال کنید.

## ساختار

- `cmd/lord-dns`: ورودی DNS و Relay
- `internal/dnsserver`: DNS policy و forwarding به Unbound
- `internal/config`: اعتبارسنجی و Snapshot
- `internal/syncer`: دریافت و امضای تنظیمات
- `internal/policy`: تطبیق Ruleها
- `internal/relay`: TCP/UDP relay
- `deploy/iran`: سرویس DNS، Unbound و Installer
- `deploy/foreign`: Relay و Installer
- `docs/`: راهنمای نصب، امنیت و عملیات

## پنل

پنل مدیریت در مخزن جداگانه است:

https://github.com/web-elite/lord-dns

## License

MIT
