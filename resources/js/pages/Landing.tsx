import { Link } from '@inertiajs/react';

export default function Landing() {
    return (
        <main dir="rtl" className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12 text-slate-900">
            <section className="w-full max-w-3xl rounded-2xl border border-slate-200 bg-white p-8 shadow-sm sm:p-12">
                <p className="text-sm font-semibold text-teal-700">پایلوت سلامت</p>
                <h1 className="mt-4 text-3xl font-bold sm:text-4xl">نسخهٔ آزمایشی سامانهٔ سلامت</h1>
                <p className="mt-5 max-w-2xl leading-7 text-slate-600">
                    حساب‌های کاربری را مدیر سامانه می‌سازد. برای ورود به حساب خود، از کد ملی و گذرواژه استفاده کنید.
                    ثبت کد ملی به‌تنهایی هویت واقعی فرد را تأیید نمی‌کند.
                </p>
                <div className="mt-8 flex flex-wrap gap-3">
                    <Link
                        href="/login"
                        className="rounded-lg bg-teal-700 px-5 py-3 font-semibold text-white transition hover:bg-teal-800"
                    >
                        ورود
                    </Link>
                </div>
            </section>
        </main>
    );
}
