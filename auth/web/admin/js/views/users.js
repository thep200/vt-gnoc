import { del, get, id, listAll, patch, post, put, query } from '../api.js';
import { session } from '../session.js';
import { button, confirmDialog, el, formatDate, formDialog, listView, run, toast } from '../ui.js';

const SUPER_ADMIN = 'super_admin';
const state = { offset: 0, filters: { q: '' } };
let container;

const statusOptions = [
  { value: 'active', label: 'active' },
  { value: 'inactive', label: 'inactive' },
];

const departmentOptions = (departments) => [
  { value: '', label: '— Không thuộc phòng ban —' },
  ...departments.map((d) => ({ value: d.id, label: d.name })),
];

const roleOptions = (roles) => roles.map((r) => ({ value: r.id, label: r.name, hint: r.description }));

const sameSet = (a, b) => a.length === b.length && a.every((v) => b.includes(v));

export function render(target) {
  container = target;
  return listView(container, {
    state,
    filters: [{ name: 'q', label: 'Tìm theo tên', placeholder: 'username, họ tên, email' }],
    actions: [button('+ New user', openCreate)],
    load: (p) => get(`/users${query(p)}`),
    onRowClick: openEdit,
    empty: 'Không có user nào',
    columns: [
      {
        label: 'Username',
        render: (u) => [u.username, u.is_super_admin ? el('strong', {}, ' (super admin)') : null, u.id === session.user?.id ? el('span', { class: 'muted' }, ' (bạn)') : null],
      },
      { label: 'Họ tên', render: (u) => u.full_name || '' },
      { label: 'Email', render: (u) => u.email || '' },
      { label: 'Trạng thái', class: 'nowrap', render: (u) => (u.status === 'active' ? u.status : el('strong', {}, u.status)) },
      { label: 'Đổi mật khẩu', class: 'nowrap', render: (u) => (u.must_change_pass ? 'yes' : '') },
      { label: 'Created At', class: 'nowrap', render: (u) => formatDate(u.created_at) },
    ],
  });
}

const reload = () => render(container);

async function lookups() {
  const [departments, roles] = await Promise.all([listAll('/departments'), listAll('/roles')]);
  return { departments, roles };
}

async function openCreate() {
  const data = await run(lookups);
  if (!data) return;
  formDialog({
    title: 'New user',
    submitLabel: 'Create',
    fields: [
      { name: 'username', label: 'Username', required: true, maxlength: 100 },
      { name: 'full_name', label: 'Họ tên', maxlength: 255 },
      { name: 'email', label: 'Email', type: 'email', maxlength: 255 },
      { name: 'password', label: 'Mật khẩu', type: 'password', required: true, minlength: 8, autocomplete: 'new-password', hint: 'Tối thiểu 8 ký tự' },
      { name: 'status', label: 'Trạng thái', type: 'select', options: statusOptions, value: 'active' },
      { name: 'department_id', label: 'Phòng ban', type: 'select', options: departmentOptions(data.departments) },
      { name: 'role_ids', label: 'Roles', type: 'multiselect', options: roleOptions(data.roles) },
      { name: 'must_change_pass', label: 'Bắt đổi mật khẩu khi đăng nhập lần đầu', type: 'checkbox', value: true },
    ],
    onSubmit: async (v) => {
      await post('/users', {
        username: v.username.trim(),
        full_name: v.full_name.trim(),
        email: v.email.trim(),
        password: v.password,
        status: v.status,
        department_id: v.department_id,
        role_ids: v.role_ids,
        must_change_pass: v.must_change_pass,
      });
      toast(`Đã tạo user ${v.username.trim()}`);
      reload();
    },
  });
}

async function openEdit(row) {
  const data = await run(async () => {
    const [user, lookup, permissions] = await Promise.all([
      get(`/users/${id(row.id)}`),
      lookups(),
      get(`/users/${id(row.id)}/permissions`),
    ]);
    return { user, permissions, ...lookup };
  });
  if (!data) return;

  const { user } = data;
  const isSelf = user.id === session.user?.id;
  const currentRoles = (user.roles ?? []).map((r) => r.id);
  const currentDept = user.department?.id ?? '';

  formDialog({
    title: `Edit user ${user.username}`,
    description: isSelf ? 'Đây là tài khoản của bạn: không thể xoá, vô hiệu hoá hay bỏ role super_admin.' : undefined,
    fields: [
      { name: 'username', label: 'Username', type: 'readonly', value: user.username },
      { name: 'full_name', label: 'Họ tên', value: user.full_name, maxlength: 255 },
      { name: 'email', label: 'Email', type: 'email', value: user.email, maxlength: 255, hint: 'Để trống để giữ nguyên' },
      { name: 'status', label: 'Trạng thái', type: 'select', options: statusOptions, value: user.status, disabled: isSelf },
      { name: 'department_id', label: 'Phòng ban', type: 'select', options: departmentOptions(data.departments), value: currentDept },
      {
        name: 'role_ids',
        label: 'Roles',
        type: 'multiselect',
        options: roleOptions(data.roles),
        value: currentRoles,
        locked: isSelf ? [SUPER_ADMIN] : [],
      },
      {
        name: 'new_password',
        label: 'Mật khẩu mới',
        type: 'password',
        minlength: 8,
        autocomplete: 'new-password',
        hint: 'Để trống nếu không đổi. Đặt lại sẽ bắt user đổi mật khẩu ở lần đăng nhập sau.',
      },
      {
        name: 'permissions',
        label: 'Quyền hiệu lực',
        type: 'readonly',
        value: data.permissions.length ? data.permissions.join(', ') : '—',
        hint: 'Tổng hợp từ các roles đang lưu. super_admin luôn có mọi quyền.',
      },
      { name: 'created_at', label: 'Created At', type: 'readonly', value: formatDate(user.created_at) },
    ],
    extraActions: isSelf ? [] : [{ label: 'Delete', onClick: () => openDelete(user) }],
    onSubmit: async (v) => {
      const body = {};
      if (v.full_name.trim() !== (user.full_name ?? '')) body.full_name = v.full_name.trim();
      // Empty email would hit the unique index as ''; only send a real change.
      if (v.email.trim() && v.email.trim() !== (user.email ?? '')) body.email = v.email.trim();
      if (!isSelf && v.status !== user.status) body.status = v.status;

      if (Object.keys(body).length) await patch(`/users/${id(user.id)}`, body);
      if (v.department_id !== currentDept) await put(`/users/${id(user.id)}/department`, { department_id: v.department_id });
      if (!sameSet(v.role_ids, currentRoles)) await put(`/users/${id(user.id)}/roles`, { role_ids: v.role_ids });
      if (v.new_password) await put(`/users/${id(user.id)}/password`, { new_password: v.new_password });

      toast(`Đã lưu user ${user.username}`);
      reload();
    },
  });
}

function openDelete(user) {
  confirmDialog({
    title: `Delete user ${user.username}?`,
    message: 'User, roles và phòng ban gán cho user sẽ bị xoá. Không thể hoàn tác.',
    onConfirm: async () => {
      await del(`/users/${id(user.id)}`);
      toast(`Đã xoá user ${user.username}`);
      reload();
    },
  });
}
