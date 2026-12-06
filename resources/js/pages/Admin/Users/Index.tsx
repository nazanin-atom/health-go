import { Form, Link, usePage } from '@inertiajs/react';

interface User {
    id: number;
    name: string;
    is_super_admin: boolean;
}

interface Props {
    users: User[];
}

export default function Index({ users }: Props) {
    const { toast } = usePage().flash;

    return (
        <main dir="rtl" className="min-h-screen bg-slate-50 px-4 py-10 text-slate-900">
            <div className="mx-auto max-w-5xl space-y-6">
                <header className="flex flex-wrap items-center justify-between gap-4 rounded-2xl border border-slate-200 bg-white p-6 shadow-sm">
                    <div>
                        <Link href="/dashboard" className="text-sm font-semibold text-teal-700 hover:text-teal-800">
                            بازگشت به داشبورد
                        </Link>
                        <h1 className="mt-3 text-2xl font-bold">مدیریت کاربران</h1>
                        <p className="mt-2 text-sm text-slate-600">ساخت حساب‌های کاربری عادی برای ورود به سامانه</p>
                    </div>
                    <Form action="/logout" method="post">
                        {({ processing }) => (
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-lg border border-slate-300 px-4 py-2 text-sm font-semibold hover:bg-slate-50 disabled:opacity-60"
                            >
                                خروج
                            </button>
                        )}
                    </Form>
                </header>

                {typeof toast === 'string' && (
                    <p role="status" className="rounded-xl border border-emerald-200 bg-emerald-50 px-4 py-3 text-emerald-900">
                        {toast}
                    </p>
                )}

                <section className="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:p-8">
                    <h2 className="text-xl font-bold">ساخت حساب جدید</h2>
                    <p className="mt-2 text-sm leading-6 text-slate-600">
                        این فرم فقط حساب کاربر عادی می‌سازد؛ دسترسی سوپرادمین از این پنل قابل اعطا نیست.
                    </p>

                    <Form action="/admin/users" method="post" className="mt-6 grid gap-5 sm:grid-cols-2">
                        {({ errors, processing }) => (
                            <>
                                <div>
                                    <label htmlFor="name" className="mb-2 block text-sm font-medium">
                                        نام
                                    </label>
                                    <input
                                        id="name"
                                        name="name"
                                        type="text"
                                        autoComplete="name"
                                        required
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2.5 outline-none focus:border-teal-600 focus:ring-2 focus:ring-teal-100"
                                    />
                                    {errors.name && <p className="mt-2 text-sm text-red-700">{errors.name}</p>}
                                </div>
                                <div>
                                    <label htmlFor="national_id" className="mb-2 block text-sm font-medium">
                                        کد ملی
                                    </label>
                                    <input
                                        id="national_id"
                                        name="national_id"
                                        type="text"
                                        inputMode="numeric"
                                        autoComplete="username"
                                        dir="ltr"
                                        required
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-left outline-none focus:border-teal-600 focus:ring-2 focus:ring-teal-100"
                                    />
                                    {errors.national_id && (
                                        <p className="mt-2 text-sm text-red-700">{errors.national_id}</p>
                                    )}
                                </div>
                                <div>
                                    <label htmlFor="mobile" className="mb-2 block text-sm font-medium">
                                        شماره موبایل (اختیاری)
                                    </label>
                                    <input
                                        id="mobile"
                                        name="mobile"
                                        type="tel"
                                        inputMode="tel"
                                        autoComplete="tel"
                                        placeholder="09xxxxxxxxx یا ‎+989xxxxxxxxx"
                                        dir="ltr"
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2.5 text-left outline-none focus:border-teal-600 focus:ring-2 focus:ring-teal-100"
                                    />
                                    <p className="mt-2 text-xs text-slate-500">
                                        فقط ساختار شماره بررسی می‌شود؛ تأیید پیامکی لازم نیست.
                                    </p>
                                    {errors.mobile && <p className="mt-2 text-sm text-red-700">{errors.mobile}</p>}
                                </div>
                                <div>
                                    <label htmlFor="password" className="mb-2 block text-sm font-medium">
                                        گذرواژه
                                    </label>
                                    <input
                                        id="password"
                                        name="password"
                                        type="password"
                                        autoComplete="new-password"
                                        required
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2.5 outline-none focus:border-teal-600 focus:ring-2 focus:ring-teal-100"
                                    />
                                    <p className="mt-2 text-xs text-slate-500">حداقل ۱۲ نویسه</p>
                                    {errors.password && <p className="mt-2 text-sm text-red-700">{errors.password}</p>}
                                </div>
                                <div>
                                    <label htmlFor="password_confirmation" className="mb-2 block text-sm font-medium">
                                        تکرار گذرواژه
                                    </label>
                                    <input
                                        id="password_confirmation"
                                        name="password_confirmation"
                                        type="password"
                                        autoComplete="new-password"
                                        required
                                        className="w-full rounded-lg border border-slate-300 px-3 py-2.5 outline-none focus:border-teal-600 focus:ring-2 focus:ring-teal-100"
                                    />
                                    {errors.password_confirmation && (
                                        <p className="mt-2 text-sm text-red-700">{errors.password_confirmation}</p>
                                    )}
                                </div>
                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="rounded-lg bg-teal-700 px-5 py-3 font-semibold text-white transition hover:bg-teal-800 disabled:cursor-not-allowed disabled:opacity-60 sm:col-span-2"
                                >
                                    {processing ? 'در حال ساخت حساب…' : 'ساخت حساب'}
                                </button>
                            </>
                        )}
                    </Form>
                </section>

                <section className="rounded-2xl border border-slate-200 bg-white p-6 shadow-sm sm:p-8">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <h2 className="text-xl font-bold">حساب‌ها</h2>
                        <span className="text-sm text-slate-500">نمایش حداکثر ۱۰۰ حساب آخر</span>
                    </div>
                    <div className="mt-5 overflow-x-auto">
                        <table className="w-full min-w-[32rem] border-collapse text-right text-sm">
                            <thead>
                                <tr className="border-b border-slate-200 text-slate-600">
                                    <th className="px-3 py-3 font-semibold">نام</th>
                                    <th className="px-3 py-3 font-semibold">شناسهٔ حساب</th>
                                    <th className="px-3 py-3 font-semibold">دسترسی</th>
                                </tr>
                            </thead>
                            <tbody>
                                {users.map((user) => (
                                    <tr key={user.id} className="border-b border-slate-100 last:border-0">
                                        <td className="px-3 py-3">{user.name}</td>
                                        <td className="px-3 py-3" dir="ltr">{user.id}</td>
                                        <td className="px-3 py-3">
                                            {user.is_super_admin ? 'سوپرادمین' : 'کاربر'}
                                        </td>
                                    </tr>
                                ))}
                                {users.length === 0 && (
                                    <tr>
                                        <td colSpan={3} className="px-3 py-8 text-center text-slate-500">
                                            هنوز حسابی ساخته نشده است.
                                        </td>
                                    </tr>
                                )}
                            </tbody>
                        </table>
                    </div>
                </section>
            </div>
        </main>
    );
}
