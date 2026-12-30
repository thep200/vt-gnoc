// Session state for the admin UI. Kept in sessionStorage so it dies with the tab;
// every access is wrapped because storage may be blocked (private mode, policy).
const KEY = 'autoaction.admin.session';

function load() {
  try {
    const raw = sessionStorage.getItem(KEY);
    return raw ? JSON.parse(raw) : null;
  } catch {
    return null;
  }
}

function persist(value) {
  try {
    if (value) {
      sessionStorage.setItem(KEY, JSON.stringify(value));
    } else {
      sessionStorage.removeItem(KEY);
    }
  } catch {
    // Storage unavailable: the session still lives in memory for this page load.
  }
}

let state = load();
const expiredListeners = new Set();

export const session = {
  get user() {
    return state?.user ?? null;
  },

  accessToken() {
    return state?.grant?.access_token ?? '';
  },

  refreshToken() {
    return state?.grant?.refresh_token ?? '';
  },

  setGrant(grant) {
    state = { ...(state ?? {}), grant };
    persist(state);
  },

  setUser(user) {
    state = { ...(state ?? {}), user };
    persist(state);
  },

  clear() {
    state = null;
    persist(null);
  },

  // expire clears the session and tells the app to show the login screen with a reason.
  expire(reason) {
    this.clear();
    for (const fn of expiredListeners) fn(reason);
  },

  onExpire(fn) {
    expiredListeners.add(fn);
  },
};
