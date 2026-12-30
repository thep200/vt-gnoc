import { del, get, id, patch, post, query } from '../api.js';
import { button, confirmDialog, formatDate, formDialog, listView, toast } from '../ui.js';

const state = { offset: 0, filters: { q: '' } };
let container;

export function render(target) {
  container = target;
  return listView(container, {
    state,
    filters: [{ name: 'q', label: 'Tìm theo tên', placeholder: 'tên phòng ban' }],
    actions: [button('+ New department', () => openForm())],
    load: (p) => get(`/departments${query(p)}`),
    onRowClick: openForm,
    empty: 'Không có phòng ban nào',
    columns: [
      { label: 'Tên', render: (d) => d.name },
      { label: 'ID', render: (d) => d.id },
      { label: 'Mô tả', render: (d) => d.description || '' },
      { label: 'Created At', class: 'nowrap', render: (d) => formatDate(d.created_at) },
    ],
  });
}

const reload = () => render(container);

function openForm(department) {
  const editing = !!department;
  formDialog({
    title: editing ? `Edit department ${department.name}` : 'New department',
    submitLabel: editing ? 'Save' : 'Create',
    fields: [
      { name: 'name', label: 'Tên', required: true, maxlength: 100, value: department?.name },
      { name: 'description', label: 'Mô tả', type: 'textarea', value: department?.description },
    ],
    extraActions: editing ? [{ label: 'Delete', onClick: () => openDelete(department) }] : [],
    onSubmit: async (v) => {
      const body = { name: v.name.trim(), description: v.description.trim() };
      if (editing) await patch(`/departments/${id(department.id)}`, body);
      else await post('/departments', body);
      toast(`Đã lưu phòng ban ${body.name}`);
      reload();
    },
  });
}

function openDelete(department) {
  confirmDialog({
    title: `Delete department ${department.name}?`,
    message: 'User thuộc phòng ban này sẽ không còn phòng ban. Không thể hoàn tác.',
    onConfirm: async () => {
      await del(`/departments/${id(department.id)}`);
      toast(`Đã xoá phòng ban ${department.name}`);
      reload();
    },
  });
}
