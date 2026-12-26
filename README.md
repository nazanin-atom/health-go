# health-go

پایلوت مستقل Go برای مهاجرت تدریجی از `h-dashboard`. مخزن `h-dashboard` دست‌نخورده می‌ماند و فعلاً منبع اصلی سامانه است.

## وضعیت فعلی

این پروژه با اسکفولد پیش‌فرض **Laravel Go رسمی** و Laravel CLI ساخته شده است؛ Laravel Go در حال حاضر بتاست و ممکن است در نسخه‌های ۰.x تغییرات ناسازگار داشته باشد. اسکفولد شامل Inertia، React، TypeScript، Tailwind، Vite Plus، مدل و مهاجرت اولیهٔ کاربر، PostgreSQL و تست‌های نمونه است.

ورود و خروج فقط با **کد ملی و گذرواژه** انجام می‌شود. ثبت‌نام عمومی غیرفعال است: سوپرادمین اولیه از سیدر ساخته می‌شود و سوپرادمین‌های واردشده می‌توانند از مسیر `/admin/users` حساب‌های عادی بسازند. داشبورد و `/admin/users` از یک پنل وب فارسی استفاده می‌کنند؛ پنل داده‌ها را با Bearer token سی‌روزهٔ مبتنی بر نشست کاربر از API احرازشده می‌خواند و ساخت حساب، ساخت واحد و تغییر وضعیت Todo را نیز از API انجام می‌دهد. مجوز مدیریت کاربران در سمت سرور کنترل می‌شود و API فهرست/ساخت حساب فقط شناسه، نام و وضعیت سوپرادمین را برمی‌گرداند؛ حساب‌های ساخته‌شده از پنل سوپرادمین نیستند. گذرواژهٔ اولیه و گذرواژهٔ حساب‌هایی که از پنل ساخته می‌شوند باید دست‌کم ۱۲ نویسه داشته باشند. رمزها با bcrypt هش می‌شوند و رقم‌های فارسی و عربیِ کد ملی به رقم لاتین تبدیل می‌شوند. شمارهٔ موبایل اختیاری است؛ اگر وارد شود فقط قالب شمارهٔ ایران بررسی و به رقم لاتین و قالب محلی تبدیل می‌شود. هیچ کد پیامکی، تأیید مالکیت موبایل یا تطبیق کد ملی و موبایل انجام نمی‌شود.

برای ساخت سوپرادمین اولیه، پیش از اجرای seed این متغیرها را در `.env` یا محیط استقرار تنظیم کنید: `SUPERADMIN_NAME`، `SUPERADMIN_NATIONAL_ID` و `SUPERADMIN_PASSWORD`. گذرواژهٔ اولیه باید دست‌کم ۱۲ نویسه داشته باشد. سپس اجرا کنید:

```sh
laravel migrate --seed
```

سیدر با کد ملی به‌عنوان کلید یکتا عمل می‌کند و اجرای مجددش حساب یا رمز موجود را بازنویسی نمی‌کند. اگر کد ملی تنظیم‌شده از قبل متعلق به کاربر عادی باشد، سیدر خطا می‌دهد و آن حساب را خودکار ارتقا نمی‌دهد. مقادیر واقعیِ کد ملی و گذرواژه را در مخزن قرار ندهید.

اعتبارسنجی رقم کنترل فقط ساختار کد ملی را بررسی می‌کند و هویت واقعی شخص را ثابت نمی‌کند. اعتبارسنجی موبایل هم فقط قالب شماره را می‌سنجد و برای ورود لازم نیست. کاربران موجود در دیتابیس پیش از مهاجرت کد ملی، مقدار `national_id` خالی خواهند داشت و تا وقتی جریان جداگانهٔ پیوند حساب تعریف نشود، با این روش وارد نمی‌شوند؛ هیچ حسابی خودکار به کد ملی نسبت داده نمی‌شود.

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

## حساب‌های قدیمی

این جریان ورود به تأیید موبایل یا تطبیق رسمی کد ملی و موبایل وابسته نیست. حساب‌های قدیمی به‌طور خودکار به کد ملی وصل نمی‌شوند؛ اگر حفظ آن‌ها لازم است، باید فرایند جداگانهٔ پیوند یا انتقال حساب تعریف شود. مهاجرت جدید با `laravel migrate` اجرا می‌شود.

## مجوزها

فایل `LICENSE` موجود مخزن (Apache-2.0) بدون تغییر حفظ شده است؛ فایل `LICENSE.md` نیز اعلان MIT اسکفولد بالادستی Laravel را نگه می‌دارد.

---

# English

An isolated Go pilot for a gradual migration from `h-dashboard`. That repository remains untouched and continues to be the source of truth for now.

## Current milestone

This project was generated from the official **Laravel Go** default scaffold with Laravel CLI. Laravel Go is currently in beta, and 0.x releases may include breaking changes. The project uses Inertia, React, TypeScript, Tailwind, Vite Plus, PostgreSQL, and Laravel Go's session authentication.

Users sign in and out **only with Iranian national ID and password**. Public registration is disabled: the initial superadmin is created by a seeder, and signed-in superadmins can create regular accounts at `/admin/users`. The dashboard and `/admin/users` share a Persian web panel; it reads data through authenticated APIs using a 30-day session-derived Bearer token, and account creation, unit creation, and Todo completion changes also go through the API. Server-side authorization protects user management, and its list/create API returns only ID, name, and superadmin status. Accounts created in the panel are not superadmins. The initial password and passwords for accounts created in the panel must be at least 12 characters. Passwords are bcrypt-hashed, and Persian and Arabic-Indic digits in national IDs are normalized to Latin digits. A mobile number is optional; if supplied, only its Iranian format is checked and it is stored in normalized local form. No SMS code, mobile-ownership check, or national-ID/mobile matching is performed.

Before seeding, set `SUPERADMIN_NAME`, `SUPERADMIN_NATIONAL_ID`, and `SUPERADMIN_PASSWORD` in `.env` or the deployment environment. The initial password must be at least 12 characters. Then run:

```sh
laravel migrate --seed
```

The seeder uses national ID as its unique key and does not overwrite an existing account or password on reruns. If the configured national ID already belongs to a regular user, seeding fails rather than silently promoting that account. Never commit real national IDs or passwords.

The checksum verifies only the national ID's format, not the person's real-world identity. Mobile validation checks only the number's format and is not needed for login. Existing database users will have a null `national_id` after the migration and cannot use this login flow until a separate account-linking process is defined; old users are never linked automatically.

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

## Legacy account linking

This sign-in flow does not depend on mobile verification or an official national-ID/mobile match. Existing accounts are not assigned national IDs automatically; if they need to be preserved, define a separate account-linking or migration process.

The repository's original Apache-2.0 `LICENSE` is unchanged; `LICENSE.md` retains the MIT notice from the upstream Laravel scaffold.
