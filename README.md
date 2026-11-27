# Lord DNS Core

موتور DNS و Relay کم‌مصرف Lord DNS؛ Go تک‌باینری + Unbound برای recursion و DNSSEC. بدون Docker، MySQL یا Redis.

> وضعیت: اسکلت اجرایی اولیه. پیش از Production، بخش Security و محدودیت‌های Relay را بخوانید.

## Quick start

```bash
go test ./...
go build -o bin/lord-dns ./cmd/lord-dns
```

## Repositories

- Control panel: https://github.com/web-elite/lord-dns
- Core engine: https://github.com/web-elite/lord-dns-core

## License

MIT
