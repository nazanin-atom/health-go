# health-go

پایلوت مستقل Go برای مهاجرت تدریجی از `h-dashboard`. این مخزن عمداً از برنامهٔ Laravel جدا نگه داشته می‌شود؛ تا زمان تأیید و آزمون هر مرحله، `h-dashboard` منبع اصلی و قابل‌استفاده باقی می‌ماند.

## وضعیت فعلی: مرحلهٔ صفر

این مرحله فقط یک سرویس HTTP کوچک با `GET /healthz` می‌سازد تا اجرای Go، تست و استقرار مستقل بررسی شود. فعلاً هیچ کد دامنه‌ای از Laravel، اتصال دیتابیس، دادهٔ سلامت، احراز هویت یا مسیر تولیدی منتقل نشده است.

```sh
go test ./...
go run ./cmd/health-go
curl -i http://localhost:8080/healthz
```

آدرس گوش‌دادن به‌صورت پیش‌فرض `:8080` است و با متغیر محیطی `HTTP_ADDR` قابل تغییر است.

## مسیر پیشنهادی، مرحله‌به‌مرحله

1. **پایهٔ مستقل (اکنون):** اجرای سرویس و تست‌های پایه، بدون اثر بر Laravel.
2. **انتخاب پایلوت:** یک قابلیت کوچک و کم‌ریسک انتخاب شود؛ ترجیحاً خواندنی و بدون نوشتن در دیتابیس. قرارداد ورودی/خروجی و رفتارهای فعلی در Laravel ثبت شود.
3. **پیاده‌سازی موازی:** همان قرارداد در Go پیاده‌سازی و با نمونه‌ها و آزمون‌های تطبیقی سنجیده شود؛ فعلاً ترافیک کاربران به Go هدایت نشود.
4. **آزمون محدود:** در محیط آزمایشی، خروجی‌ها و خطاها با Laravel مقایسه شوند و برای بازگشت مسیر قبلی آماده باشد.
5. **انتقال کنترل‌شده:** فقط پس از تأیید نتایج، قابلیت پشت یک سوییچ یا مسیر جدا فعال شود. احراز هویت، نوشتن داده، تغییر schema و انتقال داده مراحل مستقل و بعدی هستند.

در هر مرحله تغییرات باید کوچک، قابل‌بازبینی و قابل‌برگشت باشند. تا پیش از تصمیم جداگانه، `main` و مخزن `h-dashboard` تغییر نمی‌کنند.

---

# English

An isolated Go pilot for a gradual migration from `h-dashboard`. Laravel remains the source of truth; this repository is intentionally independent.

**Current milestone:** a minimal HTTP service exposing `GET /healthz`, with tests and no Laravel domain code, database, health data, authentication, or production traffic. Run `go test ./...` and `go run ./cmd/health-go`; the default address is `:8080` and can be overridden with `HTTP_ADDR`.

**Next stages:** choose one small, low-risk preferably read-only capability; document the Laravel contract; implement it in parallel in Go; compare outputs in a test environment; then use a reversible, gated cutover only after approval. Authentication, writes, schema changes, and data migration remain separate future decisions.
