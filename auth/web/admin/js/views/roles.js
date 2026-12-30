import { del, get, id, listAll, patch, post, put, query } from '../api.js';
import { button, confirmDialog, el, formatDate, formDialog, listView, run, toast } from '../ui.js';

const SUPER_ADMIN = 'super_admin';
const state = { offset: 0, filters: { q: '' } };
let container;

const permissionOptions = (permissions) => permissions.map((p) => ({ value: p.id, label: p.code, hint: p.name }));
const sameSet = (a, b) => a.length === b.length && a.every((v) => b.includes(v));

export function render(target) {
  container = target;
  return listView(container, {
    state,
    filters: [{ name: 'q', label: 'Tìm theo tên', placeholder: 'tên hoặc id' }],
    actions: [button('+ New role', openCreate)],
    load: (p) => get(`/roles${query(p)}`),
    onRowClick: openEdit,
    empty: 'Không có role nào',
    columns: [
      { label: 'Tên', render: (r) => [r.name, r.id === SUPER_ADMIN ? el('strong', {}, ' (system)') : null] },
      { label: 'ID', render: (r) => r.id },
      { label: 'Mô tả', render: (r) => r.description || '' },
      { label: 'Created At', class: 'nowrap', render: (r) => formatDate(r.created_at) },
    ],
  });
}

const reload = () => render(container);

async function openCreate() {
  const permissions = await run(() => listAll('/permissions'));
  if (!permissions) return;
  formDialog({
    title: 'New role',
    submitLabel: 'Create',
    fields: [
      { name: 'name', label: 'Tên', required: true, maxlength: 100 },
      { name: 'description', label: 'Mô tả', type: 'textarea' },
      { name: 'permission_ids', label: 'Permissions', type: 'multiselect', options: permissionOptions(permissions) },
    ],
    onSubmit: async (v) => {
      await post('/roles', { name: v.name.trim(), description: v.description.trim(), permission_ids: v.permission_ids });
      toast(`Đã tạo role ${v.name.trim()}`);
      reload();
    },
  });
}

async function openEdit(row) {
  const isSystem = row.id === SUPER_ADMIN;
  const data = await run(async () => {
    if (isSystem) return { all: [], current: [] };
    const [all, current] = await Promise.all([listAll('/permissions'), get(`/roles/${id(row.id)}/permissions`)]);
    return { all, current };
  });
  if (!data) return;
  const currentIDs = data.current.map((p) => p.id);

  formDialog({
    title: `Edit role ${row.name}`,
    description: isSystem ? 'Role hệ thống: luôn có mọi quyền, không gán permission và không xoá được.' : undefined,
    fields: [
      { name: 'id', label: 'ID', type: 'readonly', value: row.id },
      { name: 'name', label: 'Tên', required: true, maxlength: 100, value: row.name },
      { name: 'description', label: 'Mô tả', type: 'textarea', value: row.description },
      ...(isSystem ? [] : [{
        name: 'permission_ids',
        label: 'Permissions',
        type: 'multiselect',
        options: permissionOptions(data.all),
        value: currentIDs,
        hint: 'Áp dụng ngay cho mọi user có role này.',
      }]),
    ],
    extraActions: isSystem ? [] : [{ label: 'Delete', onClick: () => openDelete(row) }],
    onSubmit: async (v) => {
      if (v.name.trim() !== row.name || v.description.trim() !== (row.description ?? '')) {
        await patch(`/roles/${id(row.id)}`, { name: v.name.trim(), description: v.description.trim() });
      }
      if (!isSystem && !sameSet(v.permission_ids, currentIDs)) {
        await put(`/roles/${id(row.id)}/permissions`, { permission_ids: v.permission_ids });
      }
      toast(`Đã lưu role ${v.name.trim()}`);
      reload();
    },
  });
}

function openDelete(role) {
  confirmDialog({
    title: `Delete role ${role.name}?`,
    message: 'Role sẽ bị gỡ khỏi mọi user đang giữ nó. Không thể hoàn tác.',
    onConfirm: async () => {
      await del(`/roles/${id(role.id)}`);
      toast(`Đã xoá role ${role.name}`);
      reload();
    },
  });
}
