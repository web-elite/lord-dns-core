# نصب روی سرور ایران — Ubuntu 24.04

یک رکورد A برای panel.lorddns.ir به IP عمومی سرور ایران بسازید. برای DNS عمومی، IP سرور ایران را مستقیماً به کاربران می‌دهید؛ نیازی به NS record برای این مدل نیست.

```bash
sudo apt-get update
sudo apt-get install -y git
git clone https://github.com/web-elite/lord-dns-core.git
cd lord-dns-core
sudo bash deploy/iran/install.sh
```

Installer نسخه Go را موقتاً نصب، باینری را build و Unbound را فقط روی 127.0.0.1:5335 تنظیم می‌کند. پس از Build، toolchain و cache از سرور حذف می‌شوند.

در /etc/lord-dns/core.env مقدارهای LORD_DNS_CONFIG_URL، LORD_DNS_NODE_TOKEN و LORD_DNS_PUBLIC_KEY را تنظیم کنید.

Firewall:

```bash
sudo ufw allow 53/udp
sudo ufw allow 53/tcp
```

پورت 5335 را عمومی نکنید. همین دو پروتکل را در Firewall پنل ارائه‌دهنده نیز باز کنید. پیش از فعال‌سازی UFW مطمئن شوید SSH باز می‌ماند.

تست:

```bash
sudo systemctl restart lord-dns
sudo systemctl status lord-dns --no-pager
dig @SERVER_IRAN_IP example.com
dig +tcp @SERVER_IRAN_IP example.com
```
