import { get, id, post, query, request } from '../api.js';
import { session } from '../session.js';
import { confirmDialog, el, formatDate, formDialog, listView, toast } from '../ui.js';

const state = { offset: 0, filters: { q: '', status: '' } };
let container;

const statusOptions = [
  { value: '', label: 'All' },
  { value: 'active', label: 'active' },
  { value: 'revoked', label: 'revoked' },
];

const short = (value) => (value ? `${value.slice(0, 8)}…` : '');

export function render(target) {
  container = target;
  return listView(container, {
    state,
    filters: [
      { name: 'q', label: 'User', placeholder: 'username hoặc user id' },
      { name: 'status', label: 'Status', type: 'select', options: statusOptions },
    ],
    load: (p) => get(`/tokens${query(p)}`),
    onRowClick: openDetail,
    empty: 'Không có token nào',
    columns: [
      { label: 'Created At', class: 'nowrap', render: (t) => formatDate(t.created_at) },
      { label: 'User', render: (t) => [t.username || t.user_id, t.user_id === session.user?.id ? el('span', { class: 'muted' }, ' (bạn)') : null] },
      { label: 'Client', render: (t) => t.client_id },
      { label: 'Status', class: 'nowrap', render: (t) => (t.status === 'active' ? el('strong', {}, t.status) : t.status) },
      { label: 'Access Expires', class: 'nowrap', render: (t) => formatDate(t.access_token_expires_at) },
      { label: 'Refresh Expires', class: 'nowrap', render: (t) => formatDate(t.refresh_token_expires_at) },
      { label: 'Refresh Used', class: 'nowrap', render: (t) => formatDate(t.refresh_token_used_at) },
      { label: 'Family', class: 'nowrap', render: (t) => el('span', { title: t.family_id }, short(t.family_id)) },
    ],
  });
}

const reload = () => render(container);

function openDetail(token) {
  const isSelf = token.user_id === session.user?.id;
  const active = token.status === 'active';
  const who = token.username || token.user_id;

  const action = (label, title, message, call) => ({
    label,
    onClick: () => confirmDialog({
      title,
      message: isSelf ? `${message} Đây là token của chính bạn: bạn có thể bị đăng xuất.` : message,
      confirmLabel: label,
      onConfirm: async () => {
        await call();
        toast(`${label}: done`);
        reload();
      },
    }),
  });

  formDialog({
    title: `Token of ${who}`,
    submitLabel: null,
    cancelLabel: 'Close',
    fields: [
      { name: 'id', label: 'Token ID', type: 'readonly', value: token.id },
      { name: 'family', label: 'Family ID', type: 'readonly', value: token.family_id },
      { name: 'user', label: 'User', type: 'readonly', value: `${who} (${token.user_id})` },
      { name: 'client', label: 'Client', type: 'readonly', value: token.client_id },
      { name: 'scopes', label: 'Scopes', type: 'readonly', value: token.scopes?.length ? token.scopes.join(', ') : '—' },
      { name: 'status', label: 'Status', type: 'readonly', value: token.status },
      { name: 'created', label: 'Created At', type: 'readonly', value: formatDate(token.created_at) },
      { name: 'access', label: 'Access Expires', type: 'readonly', value: formatDate(token.access_token_expires_at) },
      { name: 'refresh', label: 'Refresh Expires', type: 'readonly', value: formatDate(token.refresh_token_expires_at) },
      { name: 'used', label: 'Refresh Used', type: 'readonly', value: formatDate(token.refresh_token_used_at) },
    ],
    extraActions: [
      ...(active ? [
        // Rotate reuses the public refresh flow with this record's refresh token; the new pair is discarded,
        // so the session holder is signed out. auth:false keeps the admin's own session untouched.
        action('Rotate', 'Rotate token?', 'Token hiện tại bị thu hồi và thay bằng cặp mới cùng family; không ai nhận token mới nên phiên này sẽ phải đăng nhập lại.',
          () => request('POST', '/auth/refresh', { refresh_token: token.refresh_token_id }, { auth: false })),
        action('Revoke', 'Revoke token?', 'Thu hồi token này.', () => post(`/tokens/${id(token.id)}/revoke`)),
      ] : []),
      // Store.Revoke matches family_id too, so revoking by family id revokes the whole family.
      action('Revoke family', 'Revoke family?', 'Thu hồi mọi token trong cùng family (cả chuỗi refresh của phiên đăng nhập này).',
        () => post(`/tokens/${id(token.family_id)}/revoke`)),
    ],
  });
}
