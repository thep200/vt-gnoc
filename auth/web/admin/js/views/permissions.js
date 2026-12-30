import { del, get, id, patch, post, query } from '../api.js';
import { button, confirmDialog, formatDate, formDialog, listView, toast } from '../ui.js';

const state = { offset: 0, filters: { q: '' } };
let container;

export function render(target) {
  container = target;
  return listView(container, {
    state,
    filters: [{ name: 'q', label: 'Tìm theo tên', placeholder: 'code hoặc tên' }],
    actions: [button('+ New permission', () => openForm())],
    load: (p) => get(`/permissions${query(p)}`),
    onRowClick: openForm,
    empty: 'Không có permission nào',
    columns: [
      { label: 'Code', class: 'nowrap', render: (p) => p.code },
      { label: 'Tên', render: (p) => p.name },
      { label: 'Mô tả', render: (p) => p.description || '' },
      { label: 'Created At', class: 'nowrap', render: (p) => formatDate(p.created_at) },
    ],
  });
}

const reload = () => render(container);

function openForm(permission) {
  const editing = !!permission;
  formDialog({
    title: editing ? `Edit permission ${permission.code}` : 'New permission',
    submitLabel: editing ? 'Save' : 'Create',
    fields: [
      {
        name: 'code', label: 'Code', required: true, maxlength: 100, value: permission?.code, placeholder: 'vd. job.create',
        hint: editing ? 'Đổi code sẽ làm các service đang kiểm tra code cũ bị từ chối' : undefined,
      },
      { name: 'name', label: 'Tên hiển thị', required: true, maxlength: 100, value: permission?.name },
      { name: 'description', label: 'Mô tả', type: 'textarea', value: permission?.description },
    ],
    extraActions: editing ? [{ label: 'Delete', onClick: () => openDelete(permission) }] : [],
    onSubmit: async (v) => {
      const body = { code: v.code.trim(), name: v.name.trim(), description: v.description.trim() };
      if (editing) await patch(`/permissions/${id(permission.id)}`, body);
      else await post('/permissions', body);
      toast(`Đã lưu permission ${body.code}`);
      reload();
    },
  });
}

function openDelete(permission) {
  confirmDialog({
    title: `Delete permission ${permission.code}?`,
    message: 'Permission sẽ bị gỡ khỏi mọi role. Không thể hoàn tác.',
    onConfirm: async () => {
      await del(`/permissions/${id(permission.id)}`);
      toast(`Đã xoá permission ${permission.code}`);
      reload();
    },
  });
}
