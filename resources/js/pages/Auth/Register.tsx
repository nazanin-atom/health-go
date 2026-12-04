import { Form, Link } from '@inertiajs/react';

export default function Register() {
    return (
        <main dir="rtl" className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12 text-slate-900">
            <section className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <Link href="/" className="text-sm font-semibold text-teal-700 hover:text-teal-800">
                    سلامت
                </Link>
                <h1 className="mt-6 text-2xl font-bold">ساخت حساب</h1>
                <p className="mt-2 text-sm leading-6 text-slate-600">برای این مرحله کد ملی و گذرواژه کافی است.</p>

                <Form action="/register" method="post" className="mt-8 space-y-5">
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
                                    autoFocus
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
                                className="w-full rounded-lg bg-teal-700 px-4 py-3 font-semibold text-white transition hover:bg-teal-800 disabled:cursor-not-allowed disabled:opacity-60"
                            >
                                {processing ? 'در حال ساخت حساب…' : 'ثبت‌نام'}
                            </button>
                        </>
                    )}
                </Form>

                <p className="mt-6 text-center text-sm text-slate-600">
                    قبلاً ثبت‌نام کرده‌اید؟{' '}
                    <Link href="/login" className="font-semibold text-teal-700 hover:text-teal-800">
                        وارد شوید
                    </Link>
                </p>
            </section>
        </main>
    );
}
