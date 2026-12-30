import { login, logout } from './api.js';
import { session } from './session.js';
import * as departments from './views/departments.js';
import * as permissions from './views/permissions.js';
import * as roles from './views/roles.js';
import * as tokens from './views/tokens.js';
import * as users from './views/users.js';

const routes = { users, roles, permissions, departments, tokens };
const DEFAULT_ROUTE = 'users';

const $ = (id) => document.getElementById(id);

function showLogin(message) {
  $('app-screen').hidden = true;
  $('login-screen').hidden = false;
  const error = $('login-error');
  error.textContent = message ?? '';
  error.hidden = !message;
  $('login-password').value = '';
  $('login-username').focus();
}

function showApp() {
  const user = session.user;
  $('current-user').textContent = user ? (user.full_name ? `${user.full_name} (${user.username})` : user.username) : '';
  $('login-screen').hidden = true;
  $('app-screen').hidden = false;
  route();
}

function currentRoute() {
  const name = location.hash.replace(/^#/, '');
  return Object.hasOwn(routes, name) ? name : DEFAULT_ROUTE;
}

function route() {
  if (!session.user) return;
  const name = currentRoute();
  for (const tab of document.querySelectorAll('.tabs a')) {
    if (tab.dataset.route === name) tab.setAttribute('aria-current', 'page');
    else tab.removeAttribute('aria-current');
  }
  const view = $('view');
  routes[name].render(view);
  view.focus({ preventScroll: true });
}

function bind() {
  $('login-form').addEventListener('submit', async (e) => {
    e.preventDefault();
    const submit = $('login-submit');
    const username = $('login-username').value.trim();
    const password = $('login-password').value;
    if (!username || !password) {
      showLogin('Nhập username và mật khẩu.');
      return;
    }
    submit.disabled = true;
    try {
      await login(username, password);
      showApp();
    } catch (err) {
      showLogin(err?.message || 'Đăng nhập thất bại');
    } finally {
      submit.disabled = false;
    }
  });

  $('logout-button').addEventListener('click', async () => {
    await logout();
    showLogin();
  });

  window.addEventListener('hashchange', route);
  session.onExpire((reason) => {
    const dialog = $('dialog');
    if (dialog.open) dialog.close();
    showLogin(reason);
  });
}

bind();
if (session.user && session.accessToken()) {
  showApp();
} else {
  showLogin();
}
