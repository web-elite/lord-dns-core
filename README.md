# Lord DNS Core

هسته DNS Policy و Relay سبک با Go؛ بدون Laravel، Node.js، Docker، MySQL، Redis یا تغییر در وب‌سرور و Firewall سیستم.

## نصب تعاملی

```bash
curl -fsSL https://raw.githubusercontent.com/web-elite/lord-dns-core/main/install.sh | sudo bash
```

نصب‌کننده قبل از هر تغییری تنظیمات شبکه را می‌پرسد، IP و پورت انتخابی را با socket واقعی بررسی می‌کند و در صورت تداخل متوقف می‌شود. هیچ سرویس موجودی را stop/restart نمی‌کند و هیچ قانون Firewall نمی‌سازد.

### سرور ایران

- IP و پورت DNS (پیش‌فرض امن 127.0.0.1:53؛ برای سرویس عمومی IP عمومی را صریحاً وارد کنید)
- فعال‌سازی مستقل UDP و TCP
- Upstream DNS با قالب host:port
- URL پنل، Node Token و کلید عمومی Ed25519
- بازه sync و rate limit

در این نسخه Unbound نصب یا پیکربندی نمی‌شود. Resolver به Upstream انتخابی شما متصل می‌شود؛ بنابراین سرویس Unbound یا systemd-resolved موجود دست‌نخورده می‌ماند. برای استفاده عمومی، IP عمومی و پورت 53 را انتخاب کنید. اگر پورت 53 اشغال باشد، نصب متوقف می‌شود؛ نصب‌کننده سرویس اشغال‌کننده را متوقف نمی‌کند.

### سرور خارج

- IP و پورت TCP (پیش‌فرض 18443، نه 443)
- حالت TLS SNI یا TCP ثابت
- دامنه SNI و upstream
- UDP اختیاری با پورت و upstream مستقل

اگر 443 توسط Nginx، aaPanel، Docker، VPN یا تونل استفاده شود، نصب‌کننده بدون تغییر آن سرویس متوقف می‌شود. می‌توانید پورت آزاد دیگری انتخاب کنید.

## ایزولاسیون و رفتار

- هیچ دستکاری در Nginx، Apache، aaPanel، Docker، VPN، Xray، تونل‌ها، UFW/iptables/nftables یا تنظیمات DNS سیستم انجام نمی‌شود.
- Unbound/systemd-resolved موجود تغییر نمی‌کنند.
- سرویس‌ها با کاربر محدود lorddns اجرا می‌شوند.
- فایل‌های موجود /etc/lord-dns حفظ می‌شوند؛ نصب‌کننده آن‌ها را overwrite نمی‌کند.
- نصب‌کننده اگر پوشه پروژه موجود تغییر محلی داشته باشد، از reset مخرب خودداری می‌کند.
- هیچ Firewall rule به‌صورت خودکار اضافه نمی‌شود.
- در صورت اشغال پورت، نصب قبل از تغییر سیستم متوقف می‌شود.
- Relay ابتدا همه listenerها را bind می‌کند؛ اگر یکی fail شود، سرویس خطا می‌دهد و موفق اعلام نمی‌شود.

## مدیریت سرویس

ایران: systemctl status lord-dns و journalctl -u lord-dns -f
خارج: systemctl status lord-dns-relay و journalctl -u lord-dns-relay -f

## محدودیت‌ها

DNS به‌تنهایی محدودیت Region را رفع نمی‌کند. Relay TCP در حالت TLS SNI به SNI قابل مشاهده وابسته است؛ ECH و QUIC/UDP SNI routing در این نسخه پشتیبانی نمی‌شوند. UDP listener فقط یک upstream ثابت دارد.

## امنیت

- فقط پورت‌های انتخاب‌شده را در Firewall باز کنید.
- قبل از public کردن DNS، rate limit و محافظت DDoS ارائه‌دهنده را متناسب با ترافیک تنظیم کنید.
- Upstream باید مورد اعتماد باشد.
- Node Token را محرمانه نگه دارید.
- هیچ پورت مدیریتی یا Resolver داخلی نباید عمومی شود.

License: MIT
