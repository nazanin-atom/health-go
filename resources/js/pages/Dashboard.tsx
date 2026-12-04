import { Form, Link } from '@inertiajs/react';

interface Props {
    name: string;
    canManageUsers: boolean;
}

export default function Dashboard({ name, canManageUsers }: Props) {
    return (
        <main dir="rtl" className="min-h-screen bg-slate-50 px-4 py-12 text-slate-900">
            <section className="mx-auto max-w-3xl rounded-2xl border border-slate-200 bg-white p-8 shadow-sm sm:p-10">
                <div className="flex flex-wrap items-center justify-between gap-4">
                    <Link href="/" className="text-sm font-semibold text-teal-700 hover:text-teal-800">
                        سلامت
                    </Link>
                    <div className="flex items-center gap-3">
                        {canManageUsers && (
                            <Link
                                href="/admin/users"
                                className="rounded-lg border border-teal-700 px-4 py-2 text-sm font-semibold text-teal-800 hover:bg-teal-50"
                            >
                                مدیریت کاربران
                            </Link>
                        )}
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
                    </div>
                </div>
                <h1 className="mt-10 text-3xl font-bold">سلام، {name}</h1>
                <p className="mt-4 max-w-2xl leading-7 text-slate-600">
                    ورود با کد ملی و گذرواژه فعال است. این محیط آزمایشی است و ثبت کد ملی به‌تنهایی هویت واقعی فرد را
                    تأیید نمی‌کند.
                </p>
            </section>
        </main>
    );
}
