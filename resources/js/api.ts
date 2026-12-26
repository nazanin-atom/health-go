type TokenResponse = {
    access_token: string;
    expires_at: string;
    abilities: string[];
};

type StoredToken = {
    accessToken: string;
    expiresAt: number;
    abilities: string[];
};

type RequestOptions = {
    method?: string;
    body?: unknown;
};

const storageKey = 'health-go-panel-api-token';
const refreshWindow = 60 * 60 * 1000;
let tokenFlight: Promise<StoredToken> | null = null;

export class APIError extends Error {
    constructor(
        message: string,
        readonly status: number,
    ) {
        super(message);
        this.name = 'APIError';
    }
}

function storedToken(): StoredToken | null {
    try {
        const raw = window.sessionStorage.getItem(storageKey);
        if (!raw) return null;
        const token = JSON.parse(raw) as StoredToken;
        return token.accessToken && Number.isFinite(token.expiresAt) ? token : null;
    } catch {
        return null;
    }
}

function saveToken(response: TokenResponse): StoredToken {
    const token = {
        accessToken: response.access_token,
        expiresAt: new Date(response.expires_at).getTime(),
        abilities: response.abilities ?? [],
    };
    window.sessionStorage.setItem(storageKey, JSON.stringify(token));
    return token;
}

function csrfToken(): string | undefined {
    const cookie = document.cookie.split('; ').find((part) => part.startsWith('XSRF-TOKEN='));
    if (!cookie) return undefined;
    return decodeURIComponent(cookie.slice('XSRF-TOKEN='.length));
}

async function tokenRequest(path: string, current?: StoredToken): Promise<Response> {
    const headers = new Headers({ Accept: 'application/json' });
    const csrf = csrfToken();
    if (csrf) headers.set('X-XSRF-TOKEN', csrf);
    if (current) headers.set('Authorization', `Bearer ${current.accessToken}`);
    return fetch(path, {
        method: 'POST',
        credentials: 'same-origin',
        headers,
        body: '{}',
    });
}

async function responseError(response: Response): Promise<APIError> {
    let message = `درخواست ناموفق بود (${response.status}).`;
    try {
        const body = (await response.json()) as { message?: string; errors?: Record<string, string[]> };
        if (body.message) message = body.message;
        else if (body.errors) message = Object.values(body.errors).flat().join(' ');
    } catch {
        // Keep the status-based message when the server response isn't JSON.
    }
    return new APIError(message, response.status);
}

async function acquireToken(force = false): Promise<StoredToken> {
    if (tokenFlight) return tokenFlight;
    const current = force ? null : storedToken();
    if (current && current.expiresAt > Date.now() + refreshWindow) return current;

    tokenFlight = (async () => {
        if (current && current.expiresAt > Date.now()) {
            const refreshed = await tokenRequest('/api/token/refresh', current);
            if (refreshed.ok) return saveToken((await refreshed.json()) as TokenResponse);
        }
        const bootstrapped = await tokenRequest('/session/api-token');
        if (!bootstrapped.ok) throw await responseError(bootstrapped);
        return saveToken((await bootstrapped.json()) as TokenResponse);
    })();

    try {
        return await tokenFlight;
    } finally {
        tokenFlight = null;
    }
}

export async function api<T>(path: string, options: RequestOptions = {}): Promise<T> {
    const send = async (token: StoredToken) => {
        const headers = new Headers({ Accept: 'application/json', Authorization: `Bearer ${token.accessToken}` });
        if (options.body !== undefined) headers.set('Content-Type', 'application/json');
        return fetch(`/api${path}`, {
            method: options.method ?? 'GET',
            credentials: 'same-origin',
            headers,
            body: options.body === undefined ? undefined : JSON.stringify(options.body),
        });
    };

    let token = await acquireToken();
    let response = await send(token);
    if (response.status === 401) {
        window.sessionStorage.removeItem(storageKey);
        token = await acquireToken(true);
        response = await send(token);
    }
    if (!response.ok) throw await responseError(response);
    if (response.status === 204) return undefined as T;
    return (await response.json()) as T;
}

export async function revokePanelToken(): Promise<void> {
    const token = storedToken();
    window.sessionStorage.removeItem(storageKey);
    if (!token) return;
    const response = await fetch('/api/tokens/current', {
        method: 'DELETE',
        credentials: 'same-origin',
        headers: { Accept: 'application/json', Authorization: `Bearer ${token.accessToken}` },
    });
    if (!response.ok && response.status !== 401) throw await responseError(response);
}
