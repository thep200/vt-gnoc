import { session } from './session.js';

const BASE = '/api/v1';

export class ApiError extends Error {
  constructor(status, message) {
    super(message);
    this.status = status;
  }
}

let refreshing = null;

// refresh rotates the token pair once; concurrent 401s share the same in-flight call.
function refresh() {
  if (!refreshing) {
    refreshing = (async () => {
      const refreshToken = session.refreshToken();
      if (!refreshToken) return false;
      try {
        const grant = await request('POST', '/auth/refresh', { refresh_token: refreshToken }, { auth: false });
        session.setGrant(grant);
        return true;
      } catch {
        return false;
      }
    })().finally(() => {
      refreshing = null;
    });
  }
  return refreshing;
}

export async function request(method, path, body, { auth = true, retry = true } = {}) {
  const headers = { Accept: 'application/json' };
  if (body !== undefined) headers['Content-Type'] = 'application/json';
  if (auth) {
    const token = session.accessToken();
    if (token) headers.Authorization = `Bearer ${token}`;
  }

  let res;
  try {
    res = await fetch(BASE + path, {
      method,
      headers,
      body: body === undefined ? undefined : JSON.stringify(body),
      credentials: 'omit',
      cache: 'no-store',
    });
  } catch {
    throw new ApiError(0, 'Không kết nối được tới server');
  }

  let payload = null;
  try {
    payload = await res.json();
  } catch {
    payload = null;
  }

  if (auth && res.status === 401) {
    if (retry && (await refresh())) {
      return request(method, path, body, { auth, retry: false });
    }
    session.expire('Phiên đăng nhập đã hết hạn, vui lòng đăng nhập lại.');
    throw new ApiError(401, 'Phiên đăng nhập đã hết hạn');
  }
  if (auth && res.status === 403) {
    session.expire('Tài khoản không có quyền super_admin.');
    throw new ApiError(403, 'Không có quyền super_admin');
  }
  if (!res.ok || !payload || payload.status === false) {
    throw new ApiError(res.status, payload?.msg || `Lỗi HTTP ${res.status}`);
  }
  return payload.data;
}

export const get = (path) => request('GET', path);
export const post = (path, body) => request('POST', path, body ?? {});
export const put = (path, body) => request('PUT', path, body ?? {});
export const patch = (path, body) => request('PATCH', path, body ?? {});
export const del = (path, body) => request('DELETE', path, body);

export function query(params) {
  const q = new URLSearchParams();
  for (const [k, v] of Object.entries(params)) {
    if (v !== undefined && v !== null && v !== '') q.set(k, String(v));
  }
  const s = q.toString();
  return s ? `?${s}` : '';
}

export const id = (value) => encodeURIComponent(value);

// listAll walks every page of a list endpoint (max page size is 100 server-side).
export async function listAll(path) {
  const items = [];
  const limit = 100;
  for (let offset = 0; ; offset += limit) {
    const page = await get(path + query({ limit, offset }));
    items.push(...(page.items ?? []));
    if (items.length >= page.total || (page.items ?? []).length === 0) break;
  }
  return items;
}

// ---------- auth flow ----------

export async function login(username, password) {
  session.clear();
  const grant = await request('POST', '/auth/login', { username, password }, { auth: false });
  session.setGrant(grant);

  try {
    const claims = await request('GET', '/auth/me', undefined, { auth: true, retry: false });
    // The guard on /users only lets super_admin through; a 403 here ends the session.
    const user = await request('GET', `/users/${id(claims.user_id)}`, undefined, { retry: false });
    session.setUser({ id: user.id, username: user.username, full_name: user.full_name });
    return user;
  } catch (err) {
    // A 403/401 above may already have cleared the session; revoke the issued token explicitly.
    await logout(grant.access_token);
    if (err instanceof ApiError && err.status === 403) {
      throw new ApiError(403, 'Tài khoản không có quyền super_admin.');
    }
    throw err;
  }
}

export async function logout(token = session.accessToken()) {
  session.clear();
  if (!token) return;
  try {
    await fetch(`${BASE}/auth/logout`, {
      method: 'POST',
      headers: { Accept: 'application/json', Authorization: `Bearer ${token}` },
      credentials: 'omit',
      cache: 'no-store',
    });
  } catch {
    // Best effort: the local session is already gone.
  }
}
