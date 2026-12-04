import { Form, Link } from '@inertiajs/react';

export default function Login() {
    return (
        <main dir="rtl" className="flex min-h-screen items-center justify-center bg-slate-50 px-4 py-12 text-slate-900">
            <section className="w-full max-w-md rounded-2xl border border-slate-200 bg-white p-8 shadow-sm">
                <Link href="/" className="text-sm font-semibold text-teal-700 hover:text-teal-800">
                    سلامت
                </Link>
                <h1 className="mt-6 text-2xl font-bold">ورود</h1>
                <p className="mt-2 text-sm leading-6 text-slate-600">با کد ملی و گذرواژه وارد حساب خود شوید.</p>

                <Form action="/login" method="post" className="mt-8 space-y-5">
                    {({ errors, processing }) => (
                        <>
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
                                    autoFocus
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
                                    autoComplete="current-password"
                                    required
                                    className="w-full rounded-lg border border-slate-300 px-3 py-2.5 outline-none focus:border-teal-600 focus:ring-2 focus:ring-teal-100"
                                />
                                {errors.password && <p className="mt-2 text-sm text-red-700">{errors.password}</p>}
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="w-full rounded-lg bg-teal-700 px-4 py-3 font-semibold text-white transition hover:bg-teal-800 disabled:cursor-not-allowed disabled:opacity-60"
                            >
                                {processing ? 'در حال ورود…' : 'ورود'}
                            </button>
                        </>
                    )}
                </Form>

                <p className="mt-6 text-center text-sm text-slate-600">
                    حساب ندارید؟{' '}
                    <Link href="/register" className="font-semibold text-teal-700 hover:text-teal-800">
                        ثبت‌نام کنید
                    </Link>
                </p>
            </section>
        </main>
    );
}
