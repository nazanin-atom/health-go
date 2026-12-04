# health-go

پایلوت مستقل Go برای مهاجرت تدریجی از `h-dashboard`. مخزن `h-dashboard` دست‌نخورده می‌ماند و فعلاً منبع اصلی سامانه است.

## وضعیت فعلی

این پروژه با اسکفولد پیش‌فرض **Laravel Go رسمی** و Laravel CLI ساخته شده است؛ Laravel Go در حال حاضر بتاست و ممکن است در نسخه‌های ۰.x تغییرات ناسازگار داشته باشد. اسکفولد شامل Inertia، React، TypeScript، Tailwind، Vite Plus، مدل و مهاجرت اولیهٔ کاربر، PostgreSQL و تست‌های نمونه است.

این مرحله هنوز احراز هویت با کد ملی، صفحه‌ها و مسیرهای ورود/ثبت‌نام، یا انتقال قابلیت‌های دامنه‌ای و داده‌های سلامت را پیاده‌سازی نمی‌کند. پشتیبانی احراز هویت در خود framework وجود دارد، اما مسیرها و فرم‌های ورود باید در برنامه ساخته شوند.

## پیش‌نیازها

- Go نسخهٔ ۱.۲۷ یا بالاتر
- Node.js نسخهٔ `22.18+`، `24.11+` یا `26+` (مطابق `package.json`)
- Git
- یک PostgreSQL در دسترس؛ تنظیم پیش‌فرض `DATABASE_URL` در `.env.example` به `postgres://postgres@127.0.0.1/laravel` اشاره می‌کند.
- Laravel CLI رسمی؛ راهنمای [نصب Laravel Go](https://laravel.com/go/docs/installation)

## اجرا پس از کلون

در macOS/Linux ابتدا CLI رسمی را نصب کنید و یک ترمینال تازه باز کنید:

```sh
curl -fsSL https://laravel.com/install.sh | sh
```

سپس مخزن را کلون و اجرا کنید:

```sh
git clone https://github.com/nazanin-atom/health-go.git
cd health-go
cp .env.example .env
laravel key:generate
npm ci
laravel migrate
laravel dev
```

در Windows PowerShell، نصب CLI با `powershell -ExecutionPolicy Bypass -c "irm https://laravel.com/install.ps1 | iex"` و ساخت فایل محیطی با `Copy-Item .env.example .env` انجام می‌شود.

PostgreSQL باید روشن باشد و کاربر مشخص‌شده در `DATABASE_URL` اجازهٔ ایجاد دیتابیس داشته باشد؛ اگر تنظیمات محلی‌تان متفاوت است، مقدار `DATABASE_URL` را در `.env` عوض کنید. دستور `laravel dev` سرور Go، صف و Vite را اجرا می‌کند؛ برنامه در `http://127.0.0.1:8000` در دسترس است و مسیر سلامت پیش‌فرض `/up` است.

فایل `.env` و کلید رمزنگاری محلی با Git ثبت نمی‌شوند. برای تست‌های پیش‌فرض هم PostgreSQL لازم است:

```sh
go test ./...
go vet ./...
npm run types:check
npm run build
```

## مرحلهٔ بعد: احراز هویت با کد ملی

پیش از پیاده‌سازی باید روش اثبات هویت مشخص شود: **کد ملی + گذرواژه**، **کد ملی + کد یک‌بارمصرف پیامکی**، یا اتصال به **سرویس رسمی‌ای که تطبیق کد ملی و شمارهٔ موبایل را تأیید کند**. کد ملی به‌تنهایی راز یا مدرک اثبات هویت نیست؛ پیامک معمولی فقط دسترسی به شماره را نشان می‌دهد، مگر اینکه سرویس مربوطه مالکیت شماره را به کد ملی پیوند دهد. ورود پیامکی همچنین به انتخاب و پیکربندی ارائه‌دهندهٔ پیامک نیاز دارد.

## مجوزها

فایل `LICENSE` موجود مخزن (Apache-2.0) بدون تغییر حفظ شده است؛ فایل `LICENSE.md` نیز اعلان MIT اسکفولد بالادستی Laravel را نگه می‌دارد.

---

# English

An isolated Go pilot for a gradual migration from `h-dashboard`. That repository remains untouched and continues to be the source of truth for now.

## Current milestone

This project was generated from the official **Laravel Go** default scaffold with Laravel CLI. Laravel Go is currently in beta, and 0.x releases may include breaking changes. The scaffold includes Inertia, React, TypeScript, Tailwind, Vite Plus, a starter user model and migration, PostgreSQL, and sample tests.

National-ID authentication, login/registration pages and routes, health-domain features, and health-data migration are not implemented in this phase. The framework provides authentication support, but the application still needs its own login flows.

## Requirements and quick start

Install Go 1.27+, Node.js `22.18+`, `24.11+`, or `26+`, Git, PostgreSQL, and the [official Laravel CLI](https://laravel.com/go/docs/installation). On macOS/Linux, install the CLI with `curl -fsSL https://laravel.com/install.sh | sh`, then open a new terminal.

```sh
git clone https://github.com/nazanin-atom/health-go.git
cd health-go
cp .env.example .env
laravel key:generate
npm ci
laravel migrate
laravel dev
```

The default database URL is `postgres://postgres@127.0.0.1/laravel`; PostgreSQL must be running and that database user must be allowed to create the database. Change `DATABASE_URL` in `.env` if your local setup differs. `laravel dev` starts the Go server, queue worker, and Vite; visit `http://127.0.0.1:8000`. The default health route is `/up`. On Windows PowerShell, use `Copy-Item .env.example .env` for the environment-file step.

`.env` and its local encryption key are excluded from Git. The default test suite also requires PostgreSQL:

```sh
go test ./...
go vet ./...
npm run types:check
npm run build
```

## Next: national-ID authentication

Before implementing it, choose the proof method: national ID plus password, national ID plus SMS one-time code, or an official service that verifies the national-ID/mobile-number match. A national ID by itself is not proof of identity; ordinary SMS proves access to a phone number unless a provider verifies its link to the national ID. SMS login also requires choosing and configuring a provider.

The repository's original Apache-2.0 `LICENSE` is unchanged; `LICENSE.md` retains the MIT notice from the upstream Laravel scaffold.
