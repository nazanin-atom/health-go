# health-go

پایلوت مستقل Go برای مهاجرت تدریجی از `h-dashboard`. مخزن `h-dashboard` دست‌نخورده می‌ماند و فعلاً منبع اصلی سامانه است.

## وضعیت فعلی

این پروژه با اسکفولد پیش‌فرض **Laravel Go رسمی** و Laravel CLI ساخته شده است؛ Laravel Go در حال حاضر بتاست و ممکن است در نسخه‌های ۰.x تغییرات ناسازگار داشته باشد. اسکفولد شامل Inertia، React، TypeScript، Tailwind، Vite Plus، مدل و مهاجرت اولیهٔ کاربر، PostgreSQL و تست‌های نمونه است.

ورود و خروج با **کد ملی و گذرواژه** انجام می‌شود. ثبت‌نام عمومی غیرفعال است: سوپرادمین اولیه از سیدر ساخته می‌شود و سوپرادمین‌های واردشده می‌توانند از مسیر `/admin/users` حساب‌های عادی بسازند. دسترسی مدیریت کاربران در سمت سرور کنترل می‌شود و حساب‌های ساخته‌شده از پنل، سوپرادمین نیستند. گذرواژهٔ اولیه و گذرواژهٔ حساب‌هایی که از پنل ساخته می‌شوند باید دست‌کم ۱۲ نویسه داشته باشند. رمزها با bcrypt هش می‌شوند و رقم‌های فارسی و عربیِ کد ملی به رقم لاتین تبدیل می‌شوند.

برای ساخت سوپرادمین اولیه، پیش از اجرای seed این متغیرها را در `.env` یا محیط استقرار تنظیم کنید: `SUPERADMIN_NAME`، `SUPERADMIN_NATIONAL_ID` و `SUPERADMIN_PASSWORD`. گذرواژهٔ اولیه باید دست‌کم ۱۲ نویسه داشته باشد. سپس اجرا کنید:

```sh
laravel migrate --seed
```

سیدر با کد ملی به‌عنوان کلید یکتا عمل می‌کند و اجرای مجددش حساب یا رمز موجود را بازنویسی نمی‌کند. اگر کد ملی تنظیم‌شده از قبل متعلق به کاربر عادی باشد، سیدر خطا می‌دهد و آن حساب را خودکار ارتقا نمی‌دهد. مقادیر واقعیِ کد ملی و گذرواژه را در مخزن قرار ندهید.

اعتبارسنجی رقم کنترل فقط شکل کد را بررسی می‌کند و مالکیت یا هویت واقعی شخص را ثابت نمی‌کند؛ در این نسخه هیچ سرویس رسمی یا تطبیق کد ملی و شمارهٔ موبایل وصل نیست. کاربران موجود در دیتابیس پیش از مهاجرت کد ملی، مقدار `national_id` خالی خواهند داشت و تا وقتی جریان جداگانه و قابل‌اعتمادِ پیوند حساب اجرا نشود، با این روش وارد نمی‌شوند؛ هیچ حسابی خودکار به کد ملی نسبت داده نمی‌شود.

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

سپس مخزن را کلون کنید، فایل محیطی را بسازید، سه مقدار سوپرادمین را در `.env` وارد کنید و برنامه را راه بیندازید:

```sh
git clone https://github.com/nazanin-atom/health-go.git
cd health-go
cp .env.example .env
laravel key:generate
npm ci
laravel migrate --seed
laravel dev
```

در Windows PowerShell، نصب CLI با `powershell -ExecutionPolicy Bypass -c "irm https://laravel.com/install.ps1 | iex"` و ساخت فایل محیطی با `Copy-Item .env.example .env` انجام می‌شود.

PostgreSQL باید روشن باشد و کاربر مشخص‌شده در `DATABASE_URL` اجازهٔ ایجاد دیتابیس داشته باشد؛ اگر تنظیمات محلی‌تان متفاوت است، مقدار `DATABASE_URL` در `.env` را عوض کنید. دستور `laravel dev` سرور Go، صف و Vite را اجرا می‌کند؛ برنامه در `http://127.0.0.1:8000` در دسترس است و مسیر سلامت پیش‌فرض `/up` است.

فایل `.env` و کلید رمزنگاری محلی با Git ثبت نمی‌شوند. برای تست‌های پیش‌فرض هم PostgreSQL لازم است:

```sh
go test ./...
go vet ./...
npm run types:check
npm run build
```

## گام بعد: تأیید هویت و پیوند حساب‌های قدیمی

برای استفادهٔ واقعی، یک روش **تأیید هویت** لازم است (برای نمونه، سرویس رسمیِ تأیید تطبیق کد ملی و شمارهٔ موبایل) و باید جریان امنی برای پیوند حساب‌های قدیمی تعریف شود. در حال حاضر هیچ سرویس یا کلید محرمانهٔ دیگری برای اجرای برنامه لازم نیست؛ مهاجرت‌های جدید با `laravel migrate` اجرا می‌شوند.

## مجوزها

فایل `LICENSE` موجود مخزن (Apache-2.0) بدون تغییر حفظ شده است؛ فایل `LICENSE.md` نیز اعلان MIT اسکفولد بالادستی Laravel را نگه می‌دارد.

---

# English

An isolated Go pilot for a gradual migration from `h-dashboard`. That repository remains untouched and continues to be the source of truth for now.

## Current milestone

This project was generated from the official **Laravel Go** default scaffold with Laravel CLI. Laravel Go is currently in beta, and 0.x releases may include breaking changes. The project uses Inertia, React, TypeScript, Tailwind, Vite Plus, PostgreSQL, and Laravel Go's session authentication.

Users sign in and out with **Iranian national ID and password**. Public registration is disabled: the initial superadmin is created by a seeder, and signed-in superadmins can create regular accounts at `/admin/users`. User-management authorization is enforced on the server, and accounts created in the panel are not superadmins. The initial password and passwords for accounts created in the panel must be at least 12 characters. Passwords are bcrypt-hashed, and Persian and Arabic-Indic digits in national IDs are normalized to Latin digits.

Before seeding, set `SUPERADMIN_NAME`, `SUPERADMIN_NATIONAL_ID`, and `SUPERADMIN_PASSWORD` in `.env` or the deployment environment. The initial password must be at least 12 characters. Then run:

```sh
laravel migrate --seed
```

The seeder uses national ID as its unique key and does not overwrite an existing account or password on reruns. If the configured national ID already belongs to a regular user, seeding fails rather than silently promoting that account. Never commit real national IDs or passwords.

The checksum verifies only the code's format, not the person's real-world identity. No official registry or national-ID/mobile match service is connected. Existing database users will have a null `national_id` after the migration and cannot use this login flow until a separately verified account-linking process exists; old users are never linked automatically.

## Requirements and quick start

Install Go 1.27+, Node.js `22.18+`, `24.11+`, or `26+`, Git, PostgreSQL, and the [official Laravel CLI](https://laravel.com/go/docs/installation). On macOS/Linux, install the CLI with `curl -fsSL https://laravel.com/install.sh | sh`, then open a new terminal.

```sh
git clone https://github.com/nazanin-atom/health-go.git
cd health-go
cp .env.example .env
laravel key:generate
npm ci
# Set SUPERADMIN_NAME, SUPERADMIN_NATIONAL_ID, and SUPERADMIN_PASSWORD in .env.
laravel migrate --seed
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

## Next: identity verification and legacy account linking

Before production use, connect an identity-verification method (for example, an official service that verifies the national-ID/mobile-number match) and define a safe linking flow for legacy accounts. No additional provider or secret is needed to run this phase beyond the initial superadmin values described above.

The repository's original Apache-2.0 `LICENSE` is unchanged; `LICENSE.md` retains the MIT notice from the upstream Laravel scaffold.
