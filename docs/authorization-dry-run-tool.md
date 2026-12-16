# ابزار مقایسهٔ dry-run مجوزها

این ابزار فقط دو فایل JSON را می‌خواند و گزارش JSON را روی stdout می‌نویسد. اتصال شبکه، دیتابیس، Laravel bootstrap، تغییر schema، grant یا حساب، و مسیر apply ندارد. اجرای نمونه و آزمون‌ها فقط از fixtureهای مصنوعی استفاده می‌کنند.

## اجرا

از ریشهٔ `health-go`:

```sh
go run ./cmd/authz-dry-run --dry-run \
  --legacy internal/authzdryrun/testdata/legacy.json \
  --target internal/authzdryrun/testdata/target.json
```

`--dry-run` اجباری است و فرمان هیچ حالت اعمالی ندارد. گزارش شامل شناسهٔ ترتیبی opaque، وضعیت تطبیق و فعال‌بودن دو طرف، نتیجهٔ token ability، grant حساب، scope واحد، اختلاف عملیات و reason codeهاست. National ID، secret توکن، نام، ایمیل و دادهٔ HR/PII در گزارش چاپ نمی‌شوند.

## قالب snapshot

هر دو فایل `schema_version: 1` دارند و ساختار مشابهی دارند:

- `accounts[].national_id`: تنها کلید تطبیق. نرمال‌سازی NFKC، رقم‌های فارسی/عربی به ASCII، حذف فاصله، نقطه و خط تیره؛ سپس قالب ۱۰ رقم و check digit پروژه بررسی می‌شود. تطبیق فقط وقتی پذیرفته است که پس از نرمال‌سازی در هر دو منبع دقیقاً یک حساب باشد. duplicate، missing، inactive و شناسهٔ نامعتبر بازبینی می‌شوند.
- `permissions` و `permissions_complete`: برای legacy، فهرست permissionهای واقعی و مؤثر در تصمیم API است؛ نبود permission تنها وقتی deny محسوب می‌شود که inventory کامل باشد. `legacy_roles` صرفاً اطلاعاتی است و در محاسبه استفاده نمی‌شود. عنوان `admin` یا هر role دیگری به permission یا superadmin تبدیل نمی‌شود.
- `tokens` و `token_inventory_complete`: ability واقعی هر token، بدون secret. `scenario_id` فقط برچسب opaque و مصنوعی برای جفت‌کردن سناریوی همان token در دو snapshot است؛ مقدار secret توکن را وارد نکنید. اگر inventory ناقص باشد، برچسب تکراری باشد یا مجموعهٔ سناریوها match نشود، token-level نامعلوم و نتیجه نیازمند بازبینی است.
- `grants`: grantهای صریح حساب در target با مقدار `granted`, `denied` یا `unknown`. کلید حذف‌شده نیز unknown است، نه deny یا allow. role، permission نامشابه یا superadmin flag جای grant صریح را نمی‌گیرد.
- `units`, `unit_inventory_complete`, `direct_unit_ids` و `unit_memberships_complete`: `id` فقط در همان snapshot ارجاع داده می‌شود؛ `scope_key` باید برای همان واحد در هر دو snapshot یکسان و یکتا باشد. scope مؤثر شامل عضویت مستقیم و descendantهای فعال است. درخت یا membership ناقص/مبهم بازبینی می‌شود؛ عضویت مستقیم خالی و کامل یعنی scope خالی و نبود دسترسی واحدمحور.
- `is_active`: اگر مقدار معلوم نباشد یا هر حساب غیرفعال باشد، نتیجهٔ آن حساب بازبینی می‌شود. گزارش برای هر طرف `legacy_active_status` و `target_active_status` می‌دهد؛ مقادیر شامل `active`, `inactive`, `unknown`, `mixed` و `missing` است.

برای gateهای legacy، comparator از نام permissionهای واقعی استفاده می‌کند و token abilities را جداگانه از inventory token می‌خواند. این با کد فعلی مرجع هم‌راستاست: [`User::getApiTokenAbilities`](../../h-dashboard/app/Models/User.php) می‌سازد `gis:read` و `traffic:read` را برای دارندهٔ `map` یا `bw`; [`routes/api.php`](../../h-dashboard/routes/api.php) همچنان permission گروهی GIS/Zabbix را جداگانه می‌بندد و hardware/ticket gateهای مستقل دارد. HR PII نیز طبق [`HrStatsController::personColumns`](../../h-dashboard/app/Http/Controllers/Api/HrStatsController.php) به `kargozini` یا `manage_personnel` واقعی نیاز دارد؛ `view_hr_dashboard` به‌تنهایی فقط gate داشبورد است. این ابزار role assignment را برای ساختن این permissionها حدس نمی‌زند.

## Fixture نمونه

دو ورودی مصنوعی کامل در [`legacy.json`](../internal/authzdryrun/testdata/legacy.json) و [`target.json`](../internal/authzdryrun/testdata/target.json) هستند. اجرای دستور بالا تطبیق ملیت شناسهٔ فارسی‌نویسی‌شده با رکورد ASCII را نشان می‌دهد؛ تفاوت عضویت واحد، بسته‌شدن دسترسی GIS ticket/HR PII/Zabbix، و یک حساب legacy بدون همتای target را گزارش می‌کند.

نام عملیات مقایسه‌شده در این نسخه: `gis.units.read`, `gis.stats.read`, `gis.clusters.read`, `gis.diseases.read`, `gis.disease_stats.read`, `gis.disease_map.read`, `gis.hardware.read`, `gis.tickets.read`, `hr.dashboard.read`, `hr.pii.read` و `zabbix.traffic.read`. این فهرست مقایسه است، نه ادعای پیاده‌سازی route یا policy جدید در health-go.
