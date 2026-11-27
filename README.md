# Lord DNS Core

هسته DNS و Relay سبک Lord DNS؛ Go و Unbound، بدون Docker، MySQL، Redis یا Node.js.

## نصب یک‌خطی

روی سرور ایران یا خارج Ubuntu 24.04 فقط این دستور را اجرا کنید. نصب‌کننده نقش سرور را می‌پرسد و بر اساس انتخاب شما تنظیمات لازم را دریافت و سرویس systemd را فعال می‌کند:

```bash
curl -fsSL https://raw.githubusercontent.com/web-elite/lord-dns-core/main/install.sh | sudo bash
```

### سرور ایران
گزینه 1 را انتخاب کنید. آدرس API پنل، Node Token و کلید عمومی Ed25519 را که نصب‌کننده پنل نمایش داده، وارد کنید. سپس سرویس DNS روی UDP/TCP پورت 53 اجرا می‌شود. Unbound فقط روی `127.0.0.1:5335` است و نباید در Firewall عمومی باز شود.

### سرور خارج
گزینه 2 را انتخاب کنید. پورت TCP، دامنه SNI و upstream را وارد کنید. تنظیم Relay در `/etc/lord-dns/relay.json` ذخیره می‌شود. این تنظیمات نمونه اولیه‌اند و فقط مقصدهایی را وارد کنید که مجاز به استفاده از آن‌ها هستید و قبلاً تست کرده‌اید.

## systemd

هر دو سرویس با `Restart=always`، `enable --now` و اجرای خودکار پس از reboot نصب می‌شوند:

```bash
sudo systemctl status lord-dns
sudo journalctl -u lord-dns -f
sudo systemctl restart lord-dns

# روی سرور خارج:
sudo systemctl status lord-dns-relay
sudo journalctl -u lord-dns-relay -f
sudo systemctl restart lord-dns-relay
```

## امنیت و محدودیت‌ها

- پورت عمومی DNS: UDP/TCP 53 روی سرور ایران.
- پورت Unbound یعنی 5335 فقط localhost است.
- Relay فقط پورت‌هایی را گوش می‌دهد که در relay.json تعیین کرده‌اید.
- DNS به‌تنهایی محدودیت Region را دور نمی‌زند؛ Relay باید با پروتکل و پورت واقعی سرویس مقصد سازگار باشد.
- UDP در نسخه فعلی برای هر listener یک upstream ثابت دارد؛ UDP/QUIC SNI routing و ECH-aware routing وجود ندارد.
- پیش از استفاده عمومی، روی مقصدهای واقعی تست و DDoS protection سمت ارائه‌دهنده را فعال کنید.

License: MIT
