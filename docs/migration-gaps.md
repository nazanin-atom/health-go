# شکاف‌های مهاجرت backend/API

این یادداشت وضعیت پایلوت را پس از افزودن CRUD نوشتنی واحدها، `GET /api/units/{unit}`، برش نوشتن Todo از طریق `POST /api/todos`، API مدیریت مجوز تقویم و پنج route اشخاص ثبت می‌کند. ماتریس کامل قرارداد و مجوزها در [`api-authorization-contract-matrix.md`](api-authorization-contract-matrix.md) و قرارداد API تقویم در [`calendar-permission-api.md`](calendar-permission-api.md) آمده است. مخزن `h-dashboard` فقط خوانده شده و تغییر نکرده است.

## تفاوت‌های مهم با legacy

- **CRUD واحدها:** `POST /api/units`، `PUT /api/units/{unit}` و `DELETE /api/units/{unit}` در target اکنون route و feature test دارند، اما پوشش جزئی است. نوشتن‌ها فقط به superadmin فعلی محدودند؛ ability و scopeهای legacy (`units:write`/`organization`) منتقل نشده و ability توکن جدیدی جعل نشده است. فقط `name` و `parent_id` در body استفاده می‌شوند؛ `description`، `region`، `unit_type` و مختصات/geometry در schema target وجود ندارند و ذخیره یا برگردانده نمی‌شوند. PUT به‌صورت partial عمل می‌کند، چرخهٔ parent را رد می‌کند، و ویرایش parent/حذف را با transaction و row lock محافظت می‌کند. حذف فرزند، انتساب `user_units` و Todo را با 422 مسدود می‌کند؛ این guardها از cascade شدن انتساب یا NULL شدن unit_id در Todo جلوگیری می‌کنند. هشت blocker عملیاتی legacy و side effectهای hierarchy/GIS در target schema/service موجود نیستند و parity کامل محسوب نمی‌شوند.
- **API اشخاص:** پنج route `GET/POST /api/persons` و `GET/PUT/DELETE /api/persons/{person}` با `n_code` به‌عنوان route key اضافه شده‌اند. مدل و جدول target فقط `n_code` یکتا با طول 10، نام‌ها، `u_id` با FK محافظت‌شده به units و phone nullable تا 20 کاراکتر دارند. برای حفاظت از PII تمام این endpointها فقط به superadmin اجازه می‌دهند؛ این محدودتر اما متفاوت از role/ability و scope واحد legacy است. فیلتر `semat_id` به‌علت نبود lookupهای HR با 422 رد می‌شود؛ جست‌وجو folded نیست و پاسخ show/list فقط فیلدهای مدل پایه را دارد، بدون relationهای legacy. `n_code` فقط از نظر طول اعتبارسنجی می‌شود (بدون الزام رقم/checksum)، مطابق قاعدهٔ legacy. حذف در صورت وجود هر حسابی با همان `users.national_id` مسدود است؛ guard سخت‌افزار legacy هنوز قابل اجرا نیست چون جدول hardware در target وجود ندارد.
- **سطح دسترسی حساب و توکن:** مجوز مؤثر `calendar` با فیلد `users.can_access_calendar` و مقدار پیش‌فرض `false` مدل شده است؛ در این پایلوت `is_super_admin` معادل نقش legacy `admin` با همهٔ مجوزها در نظر گرفته می‌شود. صدور هر دو ability توکن و هر درخواست `POST /api/todos` این مجوز حساب را بررسی می‌کنند؛ توکن به‌تنهایی مجوز حساب ایجاد نمی‌کند و لغو مجوز، توکن‌های قبلی را هم بی‌اثر می‌کند. endpointهای `GET/PUT /api/admin/users/{user}/calendar-permission` به سوپرادمین امکان مشاهده و تنظیم صریح همین فیلد را می‌دهند. انتقال خودکار grantهای مستقیم/نقشی legacy انجام نشده است.
- **واحد پیش‌فرض:** legacy در نبود `unit_id` از `primaryUnit()` و سپس `person.u_id` استفاده می‌کند. مدل Go فعلی این زنجیره را ندارد؛ این endpoint `unit_id` را اجباری می‌کند.
- **زمان و منطقهٔ زمانی:** legacy زمان‌های بدون offset و ستون‌های wall-clock را می‌پذیرد؛ پایلوت RFC3339 دارای offset می‌خواهد و لحظه را به‌صورت UTC `Timestamp` ذخیره می‌کند. پیش از انتقال داده‌های موجود باید قاعدهٔ timezone آن داده‌ها مشخص شود.
- **پنهان‌سازی واحد:** legacy برای واحد غیرمجاز `403` می‌دهد؛ پایلوت برای واحد خارج از دسترس و واحد ناموجود هر دو `404` می‌دهد تا وجود واحد افشا نشود.
- **حذف رابطه‌ها:** storage پایلوت nullability تاریخی `unit_id` و `user_id` و رفتار `ON DELETE SET NULL` را حفظ می‌کند؛ بااین‌حال ایجاد API همیشه واحد صریح و نویسندهٔ احرازشده دارد.

## کارهای باقی‌مانده

- بررسی grantهای قدیمی به‌ازای هر حساب و اعمال mapping صریح با API سوپرادمین؛ این endpoint به دیتابیس legacy متصل نمی‌شود و grantها را خودکار وارد نمی‌کند.
- تصمیم‌گیری دربارهٔ مدل واحد اصلی/واحد شخص و اینکه آیا fallbackهای legacy باید در مهاجرت بعدی بازگردند.
- تعیین راهبرد timezone و تبدیل برای داده‌های legacy پیش از هر import یا backfill.
- تکمیل مدل اشخاص با lookupهای HR و relations یا تثبیت قرارداد پاسخ حداقلی؛ افزودن scope/permissionهای پرسنلی و guard وابستگی سخت‌افزار پیش از گسترش دسترسی یا پیاده‌سازی حذف کامل.
- انتقال و تطبیق داده‌های Todo موجود و بررسی هر فیلد یا رابطهٔ legacy که خارج از این برش کوچک است.
- پیاده‌سازی و آزمون عملیات دیگر Todo، مانند فهرست، نمایش تکی، ویرایش، حذف و تغییر وضعیت؛ این پایلوت فقط ساخت یک Todo را پوشش می‌دهد.
- اتصال frontend جداگانه انجام می‌شود و در دامنهٔ این پایلوت backend/API نیست.

`POST /api/todos` یک درج واحد انجام می‌دهد؛ بنابراین rollback چندمرحله‌ای موضوع این برش نیست. اکنون `go test ./...` و `go vet ./...` موفق‌اند؛ همهٔ migrationها، از جمله جدول اشخاص، و سیدر سوپرادمین نیز روی یک دیتابیس PostgreSQL تازه با موفقیت اجرا و بررسی شدند.
