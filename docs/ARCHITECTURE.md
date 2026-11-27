# معماری

- یک پردازش Go برای DNS policy روی سرور ایران.
- Unbound فقط روی loopback و پورت 5335 برای recursion، cache و DNSSEC.
- همان باینری Go در حالت Relay روی سرور خارج.
- فایل Snapshot امضاشده برای ادامه کار DNS هنگام قطع پنل.
- دریافت تنظیمات با HTTPS و Bearer token؛ اعتبارسنجی بدنه با Ed25519.

## مسیر درخواست

1. درخواست UDP/TCP روی پورت 53 به Lord DNS می‌رسد.
2. محدودکننده نرخ، IP منبع را بررسی می‌کند.
3. اگر Query از نوع A یا AAAA باشد و DO/DNSSEC نخواسته باشد، policy بررسی می‌شود.
4. Rule عمومی برای همه و Rule ثبت‌شده فقط برای IP متناظر اعمال می‌شود.
5. درخواست بدون Rule به Unbound محلی Forward می‌شود.

## دو سرور

- ایران: Panel + DNS policy + Unbound.
- خارج: Relay؛ در نسخه نخست Resolver عمومی دوم نیست.

این طراحی یک نقطه شکست برای DNS دارد. برای دسترس‌پذیری واقعی باید در فاز بعدی DNS node دوم یا failover مستقل اضافه شود.

## محدوده Relay

Relay از TLS SNI برای TCP و از port mapping ثابت برای UDP پشتیبانی می‌کند. UDP/QUIC مبتنی بر SNI در این نسخه پیاده نشده است. در UDP هر listener تنها یک upstream ثابت دارد.
