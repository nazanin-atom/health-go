import { router } from '@inertiajs/react';
import { useEffect, useState } from 'react';
import type { FormEvent } from 'react';
import { api, revokePanelToken } from '../api';

interface Props {
    name: string;
    canManageUsers: boolean;
    isSuperAdmin: boolean;
    section: string;
}

type RecordRow = Record<string, unknown>;
type Envelope = { data?: unknown; meta?: Record<string, unknown> };
type CalendarUser = { id: number; name: string; is_super_admin: boolean };
type CalendarPermission = {
    user_id: number;
    can_access_calendar: boolean;
    effective_calendar_access: boolean;
};
type ZabbixPermission = {
    user_id: number;
    can_access_zabbix: boolean;
    effective_zabbix_access: boolean;
};
type PanelSection =
    | 'overview'
    | 'users'
    | 'units'
    | 'hardware'
    | 'tickets'
    | 'todos'
    | 'hr'
    | 'reports'
    | 'calendar-access'
    | 'zabbix-access';

const labels: Record<PanelSection, string> = {
    overview: 'نمای کلی',
    users: 'کاربران',
    units: 'واحدها',
    hardware: 'سخت‌افزار',
    tickets: 'تیکت‌ها',
    todos: 'کارها',
    hr: 'منابع انسانی',
    reports: 'گزارش‌ها',
    'calendar-access': 'دسترسی تقویم',
    'zabbix-access': 'دسترسی Zabbix',
};

function rowsFrom(value: unknown): RecordRow[] {
    if (Array.isArray(value)) return value as RecordRow[];
    if (value && typeof value === 'object' && Array.isArray((value as Envelope).data)) {
        return (value as { data: RecordRow[] }).data;
    }
    return [];
}

function scalar(value: unknown): string {
    if (value === null || value === undefined || value === '') return '—';
    if (typeof value === 'boolean') return value ? 'بله' : 'خیر';
    if (typeof value === 'string' || typeof value === 'number') return String(value);
    return '—';
}

function nested(row: RecordRow, key: string): string {
    const value = row[key];
    if (typeof value === 'object') return '—';
    return scalar(value);
}

const columns: Partial<Record<PanelSection, { key: string; label: string }[]>> = {
    users: [
        { key: 'id', label: 'شناسه' },
        { key: 'name', label: 'نام' },
        { key: 'is_super_admin', label: 'دسترسی' },
    ],
    units: [
        { key: 'id', label: 'شناسه' },
        { key: 'name', label: 'نام واحد' },
        { key: 'parent_id', label: 'واحد والد' },
        { key: 'is_active', label: 'فعال' },
    ],
    hardware: [
        { key: 'id', label: 'شناسه' },
        { key: 'pc_name', label: 'نام رایانه' },
        { key: 'type', label: 'نوع' },
        { key: 'os', label: 'سیستم‌عامل' },
        { key: 'shutdown', label: 'خاموش' },
    ],
    tickets: [
        { key: 'ticket_code', label: 'کد' },
        { key: 'subject', label: 'موضوع' },
        { key: 'status_name', label: 'وضعیت' },
        { key: 'priority', label: 'اولویت' },
        { key: 'unit_id', label: 'واحد' },
    ],
    todos: [
        { key: 'id', label: 'شناسه' },
        { key: 'title', label: 'عنوان' },
        { key: 'start_at', label: 'زمان' },
        { key: 'is_completed', label: 'انجام شد' },
    ],
};

export default function Panel({ name, canManageUsers, isSuperAdmin, section: initialSection }: Props) {
    const [section, setSection] = useState<PanelSection>(
        (initialSection as PanelSection) in labels ? (initialSection as PanelSection) : 'overview',
    );
    const [records, setRecords] = useState<RecordRow[]>([]);
    const [summary, setSummary] = useState<{ label: string; value: string }[]>([]);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [notice, setNotice] = useState('');
    const [submitting, setSubmitting] = useState(false);
    const [calendarUsers, setCalendarUsers] = useState<CalendarUser[]>([]);
    const [selectedCalendarUserId, setSelectedCalendarUserId] = useState<number | null>(null);
    const [calendarPermission, setCalendarPermission] = useState<CalendarPermission | null>(null);
    const [zabbixUsers, setZabbixUsers] = useState<CalendarUser[]>([]);
    const [selectedZabbixUserId, setSelectedZabbixUserId] = useState<number | null>(null);
    const [zabbixPermission, setZabbixPermission] = useState<ZabbixPermission | null>(null);
    const [userForm, setUserForm] = useState({
        name: '',
        national_id: '',
        mobile: '',
        password: '',
        password_confirmation: '',
    });
    const [unitName, setUnitName] = useState('');
    const [editingUnitId, setEditingUnitId] = useState<string | null>(null);
    const [editingUnitName, setEditingUnitName] = useState('');

    async function load(nextSection = section) {
        setLoading(true);
        setError('');
        setNotice('');
        try {
            if (nextSection === 'overview') {
                if (isSuperAdmin) {
                    const [units, hardware, tickets, todos] = await Promise.all([
                        api<Envelope>('/units'),
                        api<Envelope>('/hardware/stats'),
                        api<Envelope>('/tickets'),
                        api<Envelope>('/todos'),
                    ]);
                    const hardwareStats = (hardware.data ?? {}) as RecordRow;
                    const ticketRows = rowsFrom(tickets);
                    setSummary([
                        { label: 'واحدها', value: String(rowsFrom(units).length) },
                        { label: 'دارایی‌های سخت‌افزاری', value: scalar(hardwareStats.total) },
                        { label: 'تیکت‌های صفحهٔ جاری', value: String(ticketRows.length) },
                        { label: 'کارهای صفحهٔ جاری', value: String(rowsFrom(todos).length) },
                    ]);
                } else {
                    const [me, unread] = await Promise.all([
                        api<Envelope>('/me'),
                        api<Envelope>('/notifications/unread-count'),
                    ]);
                    const profile = (me.data ?? {}) as RecordRow;
                    const count = (unread.data ?? {}) as RecordRow;
                    setSummary([
                        { label: 'کاربر واردشده', value: scalar(profile.name ?? name) },
                        { label: 'اعلان‌های خوانده‌نشده', value: scalar(count.count) },
                    ]);
                }
                setRecords([]);
            } else if (nextSection === 'users') {
                setRecords(rowsFrom(await api<Envelope>('/admin/users')));
            } else if (nextSection === 'calendar-access') {
                const users = rowsFrom(await api<Envelope>('/admin/users')) as CalendarUser[];
                setCalendarUsers(users);
                const selectedUserId = users.some((user) => user.id === selectedCalendarUserId)
                    ? selectedCalendarUserId
                    : (users[0]?.id ?? null);
                setSelectedCalendarUserId(selectedUserId);
                if (selectedUserId === null) {
                    setCalendarPermission(null);
                } else {
                    const result = await api<{ data: CalendarPermission }>(
                        `/admin/users/${selectedUserId}/calendar-permission`,
                    );
                    setCalendarPermission(result.data);
                }
                setRecords([]);
            } else if (nextSection === 'zabbix-access') {
                const users = rowsFrom(await api<Envelope>('/admin/users')) as CalendarUser[];
                setZabbixUsers(users);
                const selectedUserId = users.some((user) => user.id === selectedZabbixUserId)
                    ? selectedZabbixUserId
                    : (users[0]?.id ?? null);
                setSelectedZabbixUserId(selectedUserId);
                if (selectedUserId === null) {
                    setZabbixPermission(null);
                } else {
                    const result = await api<{ data: ZabbixPermission }>(
                        `/admin/users/${selectedUserId}/zabbix-permission`,
                    );
                    setZabbixPermission(result.data);
                }
                setRecords([]);
            } else if (nextSection === 'units') {
                setRecords(rowsFrom(await api<Envelope>('/units')));
            } else if (nextSection === 'hardware') {
                setRecords(rowsFrom(await api<Envelope>('/hardware?per_page=10')));
            } else if (nextSection === 'tickets') {
                setRecords(rowsFrom(await api<Envelope>('/tickets')));
            } else if (nextSection === 'todos') {
                setRecords(rowsFrom(await api<Envelope>('/todos')));
            } else if (nextSection === 'hr') {
                const result = await api<Envelope>('/hr/stats');
                const stats = (result.data ?? {}) as RecordRow;
                setSummary(
                    Object.entries(stats)
                        .filter(([key]) => key !== 'meta')
                        .map(([key, value]) => ({
                            label: key,
                            value: typeof value === 'object' && value !== null ? JSON.stringify(value) : scalar(value),
                        })),
                );
                setRecords([]);
            } else {
                const [todoReport, ticketReport] = await Promise.all([
                    api<Envelope>('/reports/todos'),
                    api<Envelope>('/reports/tickets'),
                ]);
                setSummary([
                    { label: 'گزارش کارها', value: JSON.stringify(todoReport.data ?? todoReport) },
                    { label: 'گزارش تیکت‌ها', value: JSON.stringify(ticketReport.data ?? ticketReport) },
                ]);
                setRecords([]);
            }
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'دریافت اطلاعات از API ناموفق بود.');
            setRecords([]);
            setSummary([]);
        } finally {
            setLoading(false);
        }
    }

    useEffect(() => {
        void load(section);
    }, [section]);

    async function createUser(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSubmitting(true);
        setError('');
        setNotice('');
        try {
            await api('/admin/users', { method: 'POST', body: { ...userForm, mobile: userForm.mobile || null } });
            setUserForm({ name: '', national_id: '', mobile: '', password: '', password_confirmation: '' });
            setNotice('حساب کاربری از طریق API ساخته شد.');
            await load('users');
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'ساخت حساب ناموفق بود.');
        } finally {
            setSubmitting(false);
        }
    }

    async function createUnit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault();
        setSubmitting(true);
        setError('');
        setNotice('');
        try {
            await api('/units', { method: 'POST', body: { name: unitName } });
            setUnitName('');
            setNotice('واحد از طریق API ساخته شد.');
            await load('units');
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'ساخت واحد ناموفق بود.');
        } finally {
            setSubmitting(false);
        }
    }

    async function renameUnit(unitId: string) {
        setSubmitting(true);
        setError('');
        setNotice('');
        try {
            await api(`/units/${encodeURIComponent(unitId)}`, {
                method: 'PUT',
                body: { name: editingUnitName },
            });
            setEditingUnitId(null);
            setEditingUnitName('');
            await load('units');
            setNotice('نام واحد از طریق API به‌روزرسانی شد.');
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'تغییر نام واحد ناموفق بود.');
        } finally {
            setSubmitting(false);
        }
    }

    async function toggleTodo(id: string | number) {
        try {
            await api(`/todos/${String(id)}/toggle-complete`, { method: 'POST', body: {} });
            await load('todos');
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'به‌روزرسانی کار ناموفق بود.');
        }
    }

    async function selectCalendarUser(userId: number) {
        setSelectedCalendarUserId(userId);
        setCalendarPermission(null);
        setLoading(true);
        setError('');
        setNotice('');
        try {
            const result = await api<{ data: CalendarPermission }>(`/admin/users/${userId}/calendar-permission`);
            setCalendarPermission(result.data);
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'دریافت مجوز تقویم ناموفق بود.');
        } finally {
            setLoading(false);
        }
    }

    async function updateCalendarPermission(canAccessCalendar: boolean) {
        if (selectedCalendarUserId === null) return;
        setSubmitting(true);
        setError('');
        setNotice('');
        try {
            await api(`/admin/users/${selectedCalendarUserId}/calendar-permission`, {
                method: 'PUT',
                body: { can_access_calendar: canAccessCalendar },
            });
            await load('calendar-access');
            setNotice(canAccessCalendar ? 'دسترسی تقویم از API اعطا شد.' : 'دسترسی تقویم از API لغو شد.');
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'به‌روزرسانی مجوز تقویم ناموفق بود.');
        } finally {
            setSubmitting(false);
        }
    }

    async function selectZabbixUser(userId: number) {
        setSelectedZabbixUserId(userId);
        setZabbixPermission(null);
        setLoading(true);
        setError('');
        setNotice('');
        try {
            const result = await api<{ data: ZabbixPermission }>(`/admin/users/${userId}/zabbix-permission`);
            setZabbixPermission(result.data);
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'دریافت مجوز Zabbix ناموفق بود.');
        } finally {
            setLoading(false);
        }
    }

    async function updateZabbixPermission(canAccessZabbix: boolean) {
        if (selectedZabbixUserId === null) return;
        setSubmitting(true);
        setError('');
        setNotice('');
        try {
            await api(`/admin/users/${selectedZabbixUserId}/zabbix-permission`, {
                method: 'PUT',
                body: { can_access_zabbix: canAccessZabbix },
            });
            await load('zabbix-access');
            setNotice(canAccessZabbix ? 'دسترسی Zabbix از API اعطا شد.' : 'دسترسی Zabbix از API لغو شد.');
        } catch (cause) {
            setError(cause instanceof Error ? cause.message : 'به‌روزرسانی مجوز Zabbix ناموفق بود.');
        } finally {
            setSubmitting(false);
        }
    }

    async function logout() {
        setSubmitting(true);
        try {
            await revokePanelToken();
        } catch {
            /* End the web session even if the API is unavailable. */
        }
        router.post('/logout');
    }

    const menu = (Object.keys(labels) as PanelSection[]).filter((item) => isSuperAdmin || item === 'overview');
    const sectionColumns = columns[section] ?? [];

    return (
        <main dir="rtl" className="min-h-screen bg-slate-100 text-slate-900">
            <div className="mx-auto max-w-7xl px-4 py-6 sm:px-6 lg:px-8">
                <header className="flex flex-wrap items-center justify-between gap-4 rounded-2xl bg-white p-5 shadow-sm">
                    <div>
                        <p className="text-sm font-semibold text-teal-700">سلامت | پنل مدیریت</p>
                        <h1 className="mt-1 text-2xl font-bold">سلام، {name}</h1>
                        <p className="mt-1 text-sm text-slate-500">
                            داده‌ها و عملیات این پنل از API احرازشده دریافت می‌شوند.
                        </p>
                    </div>
                    <div className="flex items-center gap-3">
                        <span className="rounded-full bg-teal-50 px-3 py-1 text-xs font-semibold text-teal-800">
                            Bearer API
                        </span>
                        <button
                            onClick={() => void logout()}
                            disabled={submitting}
                            className="rounded-lg border border-slate-300 px-4 py-2 text-sm font-semibold hover:bg-slate-50 disabled:opacity-60"
                        >
                            خروج
                        </button>
                    </div>
                </header>

                <div className="mt-5 grid gap-5 lg:grid-cols-[220px_1fr]">
                    <nav
                        aria-label="بخش‌های پنل"
                        className="flex gap-2 overflow-x-auto rounded-2xl bg-white p-3 shadow-sm lg:flex-col lg:overflow-visible"
                    >
                        {menu.map((item) => (
                            <button
                                key={item}
                                onClick={() => setSection(item)}
                                aria-current={section === item ? 'page' : undefined}
                                className={`shrink-0 rounded-xl px-4 py-3 text-right text-sm font-semibold ${section === item ? 'bg-teal-700 text-white' : 'text-slate-700 hover:bg-slate-100'}`}
                            >
                                {labels[item]}
                            </button>
                        ))}
                    </nav>

                    <section className="min-h-[28rem] rounded-2xl bg-white p-5 shadow-sm sm:p-7">
                        <div className="flex flex-wrap items-center justify-between gap-3">
                            <div>
                                <h2 className="text-xl font-bold">{labels[section]}</h2>
                                <p className="mt-1 text-sm text-slate-500">
                                    {loading ? 'در حال دریافت داده از API…' : 'آخرین دادهٔ دریافتی از API'}
                                </p>
                            </div>
                            <button
                                onClick={() => void load()}
                                disabled={loading}
                                className="rounded-lg border border-slate-300 px-4 py-2 text-sm font-semibold hover:bg-slate-50 disabled:opacity-60"
                            >
                                بازخوانی
                            </button>
                        </div>

                        {error && (
                            <div
                                role="alert"
                                className="mt-5 rounded-xl border border-red-200 bg-red-50 p-4 text-sm text-red-800"
                            >
                                {error}
                            </div>
                        )}
                        {notice && (
                            <div
                                role="status"
                                className="mt-5 rounded-xl border border-emerald-200 bg-emerald-50 p-4 text-sm text-emerald-800"
                            >
                                {notice}
                            </div>
                        )}

                        {section === 'users' && canManageUsers && (
                            <form
                                onSubmit={createUser}
                                className="mt-6 grid gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4 sm:grid-cols-2"
                            >
                                <h3 className="font-bold sm:col-span-2">ساخت حساب عادی</h3>
                                <input
                                    aria-label="نام"
                                    placeholder="نام"
                                    required
                                    value={userForm.name}
                                    onChange={(event) => setUserForm({ ...userForm, name: event.target.value })}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2"
                                />
                                <input
                                    aria-label="کد ملی"
                                    placeholder="کد ملی"
                                    inputMode="numeric"
                                    required
                                    value={userForm.national_id}
                                    onChange={(event) => setUserForm({ ...userForm, national_id: event.target.value })}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2"
                                />
                                <input
                                    aria-label="موبایل اختیاری"
                                    placeholder="موبایل (اختیاری)"
                                    value={userForm.mobile}
                                    onChange={(event) => setUserForm({ ...userForm, mobile: event.target.value })}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2"
                                />
                                <input
                                    aria-label="گذرواژه"
                                    placeholder="گذرواژه؛ حداقل ۱۲ نویسه"
                                    type="password"
                                    required
                                    value={userForm.password}
                                    onChange={(event) => setUserForm({ ...userForm, password: event.target.value })}
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2"
                                />
                                <input
                                    aria-label="تکرار گذرواژه"
                                    placeholder="تکرار گذرواژه"
                                    type="password"
                                    required
                                    value={userForm.password_confirmation}
                                    onChange={(event) =>
                                        setUserForm({ ...userForm, password_confirmation: event.target.value })
                                    }
                                    className="rounded-lg border border-slate-300 bg-white px-3 py-2"
                                />
                                <button
                                    disabled={submitting}
                                    className="rounded-lg bg-teal-700 px-4 py-2 font-semibold text-white disabled:opacity-60"
                                >
                                    {submitting ? 'در حال ثبت…' : 'ساخت حساب از طریق API'}
                                </button>
                            </form>
                        )}

                        {section === 'units' && isSuperAdmin && (
                            <form
                                onSubmit={createUnit}
                                className="mt-6 flex flex-wrap gap-3 rounded-xl border border-slate-200 bg-slate-50 p-4"
                            >
                                <label htmlFor="unit-name" className="sr-only">
                                    نام واحد
                                </label>
                                <input
                                    id="unit-name"
                                    required
                                    value={unitName}
                                    onChange={(event) => setUnitName(event.target.value)}
                                    placeholder="نام واحد جدید"
                                    className="min-w-56 flex-1 rounded-lg border border-slate-300 bg-white px-3 py-2"
                                />
                                <button
                                    disabled={submitting}
                                    className="rounded-lg bg-teal-700 px-4 py-2 font-semibold text-white disabled:opacity-60"
                                >
                                    افزودن واحد با API
                                </button>
                            </form>
                        )}

                        {section === 'calendar-access' && isSuperAdmin && (
                            <div className="mt-6 space-y-5 rounded-xl border border-slate-200 bg-slate-50 p-4">
                                <div className="grid gap-2 sm:max-w-xl">
                                    <label htmlFor="calendar-user" className="font-semibold">
                                        انتخاب کاربر
                                    </label>
                                    <select
                                        id="calendar-user"
                                        value={selectedCalendarUserId ?? ''}
                                        disabled={loading || calendarUsers.length === 0}
                                        onChange={(event) => {
                                            const userId = Number(event.target.value);
                                            if (Number.isSafeInteger(userId) && userId > 0) {
                                                void selectCalendarUser(userId);
                                            }
                                        }}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 disabled:opacity-60"
                                    >
                                        {calendarUsers.map((user) => (
                                            <option key={user.id} value={user.id}>
                                                {user.name}
                                                {user.is_super_admin ? ' (سوپرادمین)' : ''}
                                            </option>
                                        ))}
                                    </select>
                                </div>

                                {calendarPermission ? (
                                    <>
                                        <div className="grid gap-3 sm:grid-cols-2">
                                            <article className="rounded-lg border border-slate-200 bg-white p-4">
                                                <p className="text-sm text-slate-500">مجوز صریح حساب</p>
                                                <p className="mt-2 font-bold">
                                                    {calendarPermission.can_access_calendar ? 'فعال' : 'غیرفعال'}
                                                </p>
                                            </article>
                                            <article className="rounded-lg border border-slate-200 bg-white p-4">
                                                <p className="text-sm text-slate-500">دسترسی مؤثر</p>
                                                <p className="mt-2 font-bold">
                                                    {calendarPermission.effective_calendar_access ? 'فعال' : 'غیرفعال'}
                                                </p>
                                            </article>
                                        </div>
                                        <p className="text-sm text-slate-600">
                                            دسترسی مؤثر سوپرادمین همیشه فعال است؛ این کنترل فقط مجوز صریح حساب را تغییر
                                            می‌دهد.
                                        </p>
                                        <div className="flex flex-wrap gap-3">
                                            <button
                                                type="button"
                                                onClick={() => void updateCalendarPermission(true)}
                                                disabled={
                                                    submitting || loading || calendarPermission.can_access_calendar
                                                }
                                                className="rounded-lg bg-teal-700 px-4 py-2 font-semibold text-white disabled:opacity-60"
                                            >
                                                اعطای دسترسی
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => void updateCalendarPermission(false)}
                                                disabled={
                                                    submitting || loading || !calendarPermission.can_access_calendar
                                                }
                                                className="rounded-lg border border-slate-300 bg-white px-4 py-2 font-semibold hover:bg-slate-100 disabled:opacity-60"
                                            >
                                                لغو مجوز صریح
                                            </button>
                                        </div>
                                    </>
                                ) : (
                                    <p className="text-sm text-slate-600">
                                        {loading
                                            ? 'در حال دریافت وضعیت مجوز از API…'
                                            : calendarUsers.length === 0
                                              ? 'کاربری برای مدیریت وجود ندارد.'
                                              : 'کاربری را برای مشاهدهٔ مجوز انتخاب کنید.'}
                                    </p>
                                )}
                            </div>
                        )}

                        {section === 'zabbix-access' && isSuperAdmin && (
                            <div className="mt-6 space-y-5 rounded-xl border border-slate-200 bg-slate-50 p-4">
                                <div className="grid gap-2 sm:max-w-xl">
                                    <label htmlFor="zabbix-user" className="font-semibold">
                                        انتخاب کاربر
                                    </label>
                                    <select
                                        id="zabbix-user"
                                        value={selectedZabbixUserId ?? ''}
                                        disabled={loading || submitting || zabbixUsers.length === 0}
                                        onChange={(event) => {
                                            const userId = Number(event.target.value);
                                            if (Number.isSafeInteger(userId) && userId > 0) {
                                                void selectZabbixUser(userId);
                                            }
                                        }}
                                        className="rounded-lg border border-slate-300 bg-white px-3 py-2 disabled:opacity-60"
                                    >
                                        {zabbixUsers.map((user) => (
                                            <option key={user.id} value={user.id}>
                                                {user.name}
                                                {user.is_super_admin ? ' (سوپرادمین)' : ''}
                                            </option>
                                        ))}
                                    </select>
                                </div>

                                {zabbixPermission ? (
                                    <>
                                        <div className="grid gap-3 sm:grid-cols-2">
                                            <article className="rounded-lg border border-slate-200 bg-white p-4">
                                                <p className="text-sm text-slate-500">مجوز صریح حساب</p>
                                                <p className="mt-2 font-bold">
                                                    {zabbixPermission.can_access_zabbix ? 'فعال' : 'غیرفعال'}
                                                </p>
                                            </article>
                                            <article className="rounded-lg border border-slate-200 bg-white p-4">
                                                <p className="text-sm text-slate-500">دسترسی مؤثر Zabbix</p>
                                                <p className="mt-2 font-bold">
                                                    {zabbixPermission.effective_zabbix_access ? 'فعال' : 'غیرفعال'}
                                                </p>
                                            </article>
                                        </div>
                                        <p className="text-sm text-slate-600">
                                            برای همهٔ حساب‌ها، حتی سوپرادمین، grant صریح لازم است. دسترسی APIهای Zabbix
                                            علاوه بر آن به ability توکن traffic:read نیز نیاز دارد.
                                        </p>
                                        <div className="flex flex-wrap gap-3">
                                            <button
                                                type="button"
                                                onClick={() => void updateZabbixPermission(true)}
                                                disabled={submitting || loading || zabbixPermission.can_access_zabbix}
                                                className="rounded-lg bg-teal-700 px-4 py-2 font-semibold text-white disabled:opacity-60"
                                            >
                                                اعطای دسترسی
                                            </button>
                                            <button
                                                type="button"
                                                onClick={() => void updateZabbixPermission(false)}
                                                disabled={submitting || loading || !zabbixPermission.can_access_zabbix}
                                                className="rounded-lg border border-slate-300 bg-white px-4 py-2 font-semibold hover:bg-slate-100 disabled:opacity-60"
                                            >
                                                لغو مجوز صریح
                                            </button>
                                        </div>
                                    </>
                                ) : (
                                    <p className="text-sm text-slate-600">
                                        {loading
                                            ? 'در حال دریافت وضعیت مجوز از API…'
                                            : zabbixUsers.length === 0
                                              ? 'کاربری برای مدیریت وجود ندارد.'
                                              : 'کاربری را برای مشاهدهٔ مجوز انتخاب کنید.'}
                                    </p>
                                )}
                            </div>
                        )}

                        {section === 'overview' && summary.length > 0 && (
                            <div className="mt-6 grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
                                {summary.map((item) => (
                                    <article
                                        key={item.label}
                                        className="rounded-xl border border-slate-200 bg-slate-50 p-4"
                                    >
                                        <p className="text-sm text-slate-500">{item.label}</p>
                                        <p className="mt-2 break-words text-xl font-bold">{item.value}</p>
                                    </article>
                                ))}
                            </div>
                        )}

                        {section === 'hr' && summary.length > 0 && (
                            <div className="mt-6 grid gap-3 sm:grid-cols-2">
                                {summary.map((item) => (
                                    <article key={item.label} className="rounded-xl border border-slate-200 p-4">
                                        <p className="text-sm text-slate-500">{item.label}</p>
                                        <p className="mt-2 break-words font-semibold">{item.value}</p>
                                    </article>
                                ))}
                            </div>
                        )}
                        {section === 'reports' && summary.length > 0 && (
                            <div className="mt-6 grid gap-3">
                                {summary.map((item) => (
                                    <article key={item.label} className="rounded-xl border border-slate-200 p-4">
                                        <h3 className="font-bold">{item.label}</h3>
                                        <pre
                                            dir="ltr"
                                            className="mt-2 overflow-auto whitespace-pre-wrap text-xs text-slate-600"
                                        >
                                            {item.value}
                                        </pre>
                                    </article>
                                ))}
                            </div>
                        )}

                        {sectionColumns.length > 0 && (
                            <div className="mt-6 overflow-x-auto rounded-xl border border-slate-200">
                                <table className="w-full min-w-[38rem] text-right text-sm">
                                    <thead className="bg-slate-50">
                                        <tr>
                                            {sectionColumns.map((column) => (
                                                <th
                                                    key={column.key}
                                                    className="border-b border-slate-200 px-4 py-3 font-semibold"
                                                >
                                                    {column.label}
                                                </th>
                                            ))}
                                            {section === 'todos' && (
                                                <th className="border-b border-slate-200 px-4 py-3">عملیات</th>
                                            )}
                                            {section === 'units' && isSuperAdmin && (
                                                <th className="border-b border-slate-200 px-4 py-3">عملیات</th>
                                            )}
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {records.map((row, index) => (
                                            <tr
                                                key={
                                                    typeof row.id === 'string' || typeof row.id === 'number'
                                                        ? row.id
                                                        : index
                                                }
                                                className="border-b border-slate-100 last:border-0"
                                            >
                                                {sectionColumns.map((column) => (
                                                    <td key={column.key} className="px-4 py-3">
                                                        {section === 'units' &&
                                                        column.key === 'name' &&
                                                        editingUnitId === String(row.id) ? (
                                                            <input
                                                                aria-label={`نام واحد ${String(row.id)}`}
                                                                required
                                                                value={editingUnitName}
                                                                disabled={submitting}
                                                                onChange={(event) =>
                                                                    setEditingUnitName(event.target.value)
                                                                }
                                                                className="w-full min-w-40 rounded-lg border border-slate-300 bg-white px-3 py-2"
                                                            />
                                                        ) : section === 'users' && column.key === 'is_super_admin' ? (
                                                            row.is_super_admin ? (
                                                                'سوپرادمین'
                                                            ) : (
                                                                'کاربر'
                                                            )
                                                        ) : (
                                                            nested(row, column.key)
                                                        )}
                                                    </td>
                                                ))}
                                                {section === 'todos' && (
                                                    <td className="px-4 py-3">
                                                        <button
                                                            onClick={() => {
                                                                if (
                                                                    typeof row.id === 'string' ||
                                                                    typeof row.id === 'number'
                                                                ) {
                                                                    void toggleTodo(row.id);
                                                                }
                                                            }}
                                                            className="rounded-md border border-teal-700 px-3 py-1 text-teal-800 hover:bg-teal-50"
                                                        >
                                                            {row.is_completed ? 'بازکردن' : 'انجام شد'}
                                                        </button>
                                                    </td>
                                                )}
                                                {section === 'units' && isSuperAdmin && (
                                                    <td className="px-4 py-3">
                                                        {typeof row.id === 'string' || typeof row.id === 'number' ? (
                                                            editingUnitId === String(row.id) ? (
                                                                <div className="flex gap-2">
                                                                    <button
                                                                        type="button"
                                                                        onClick={() => void renameUnit(String(row.id))}
                                                                        disabled={submitting || loading}
                                                                        className="rounded-md bg-teal-700 px-3 py-1 font-semibold text-white disabled:opacity-60"
                                                                    >
                                                                        ذخیره
                                                                    </button>
                                                                    <button
                                                                        type="button"
                                                                        onClick={() => {
                                                                            setEditingUnitId(null);
                                                                            setEditingUnitName('');
                                                                        }}
                                                                        disabled={submitting}
                                                                        className="rounded-md border border-slate-300 px-3 py-1 disabled:opacity-60"
                                                                    >
                                                                        انصراف
                                                                    </button>
                                                                </div>
                                                            ) : typeof row.name === 'string' ? (
                                                                <button
                                                                    type="button"
                                                                    onClick={() => {
                                                                        setEditingUnitId(String(row.id));
                                                                        setEditingUnitName(row.name as string);
                                                                        setError('');
                                                                        setNotice('');
                                                                    }}
                                                                    disabled={submitting || loading}
                                                                    aria-label={`ویرایش نام واحد ${row.name}`}
                                                                    className="rounded-md border border-teal-700 px-3 py-1 text-teal-800 hover:bg-teal-50 disabled:opacity-60"
                                                                >
                                                                    ویرایش نام
                                                                </button>
                                                            ) : null
                                                        ) : null}
                                                    </td>
                                                )}
                                            </tr>
                                        ))}
                                        {records.length === 0 && (
                                            <tr>
                                                <td
                                                    colSpan={
                                                        sectionColumns.length +
                                                        (section === 'todos' || (section === 'units' && isSuperAdmin)
                                                            ? 1
                                                            : 0)
                                                    }
                                                    className="px-4 py-10 text-center text-slate-500"
                                                >
                                                    {loading ? 'در حال دریافت…' : 'موردی برای نمایش نیست.'}
                                                </td>
                                            </tr>
                                        )}
                                    </tbody>
                                </table>
                            </div>
                        )}
                        {section === 'overview' && !isSuperAdmin && (
                            <p className="mt-6 text-sm text-slate-600">
                                بخش‌های مدیریتی فقط برای حساب‌های دارای مجوز نمایش داده می‌شوند.
                            </p>
                        )}
                    </section>
                </div>
            </div>
        </main>
    );
}
