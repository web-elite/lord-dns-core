# نصب سرور خارج

نصب‌کننده تعاملی:

```bash
curl -fsSL https://raw.githubusercontent.com/web-elite/lord-dns-core/main/install.sh | sudo bash
```
نقش 2 را انتخاب کنید. IP، پورت TCP (پیش‌فرض 18443)، حالت SNI/static و Upstream را وارد کنید. UDP اختیاری است.

پیش‌فرض عمداً 18443 است تا با HTTPS وب‌سایت‌ها، aaPanel، Docker یا VPN تداخل نکند. اگر می‌خواهید 443 را انتخاب کنید، ابتدا مطمئن شوید آزاد است. نصب‌کننده قبل از نصب پورت‌ها را bind-test می‌کند و هرگز سرویس متعارض را متوقف نمی‌کند.

پس از نصب: systemctl status lord-dns-relay و journalctl -u lord-dns-relay -n 100 --no-pager

هیچ Firewall rule به‌صورت خودکار ایجاد نمی‌شود. فقط پورت‌های پیکربندی‌شده را در Firewall باز کنید.
