// DOM helpers. Data from the API is only ever inserted as text nodes, never as HTML.

export function el(tag, attrs = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(attrs ?? {})) {
    if (value === undefined || value === null || value === false) continue;
    if (key === 'class') node.className = value;
    else if (key === 'text') node.textContent = value;
    else if (key === 'dataset') Object.assign(node.dataset, value);
    else if (key.startsWith('on') && typeof value === 'function') node.addEventListener(key.slice(2), value);
    else if (value === true) node.setAttribute(key, '');
    else node.setAttribute(key, String(value));
  }
  append(node, children);
  return node;
}

function append(node, children) {
  for (const child of children.flat()) {
    if (child === undefined || child === null || child === false) continue;
    node.append(child instanceof Node ? child : document.createTextNode(String(child)));
  }
}

export function clear(node) {
  node.replaceChildren();
  return node;
}

export function button(label, onclick) {
  return el('button', { type: 'button', onclick }, label);
}

const pad = (n) => String(n).padStart(2, '0');

// formatDate renders local time as YYYY-MM-DD HH:mm:ss; zero times show as a dash.
export function formatDate(value) {
  if (!value || value.startsWith('0001-')) return '—';
  const d = new Date(value);
  if (Number.isNaN(d.getTime())) return '—';
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`;
}

// ---------- toast ----------

export function toast(message, kind = 'success') {
  const host = document.getElementById('toasts');
  const node = el('div', { role: kind === 'error' ? 'alert' : 'status' }, kind === 'error' ? el('strong', {}, 'Error: ') : null, message);
  host.append(node);
  setTimeout(() => node.remove(), kind === 'error' ? 6000 : 3000);
}

// ---------- filter bar, table, pager ----------

// filterBar renders inline "Label: [input]" pairs, a Search button and a right-aligned slot (actions + pager).
export function filterBar({ fields, values = {}, onSearch, actions = [], pager: pagerNode }) {
  const inputs = fields.map((f) => {
    let input;
    if (f.type === 'select') {
      input = el('select', { name: f.name },
        f.options.map((o) => el('option', { value: o.value, selected: o.value === (values[f.name] ?? '') }, o.label)));
    } else {
      input = el('input', { name: f.name, type: 'search', placeholder: f.placeholder, autocomplete: 'off' });
      input.value = values[f.name] ?? '';
    }
    return [f.name, input, el('label', {}, `${f.label}:`, input)];
  });

  const form = el('form', {
    class: 'filters',
    role: 'search',
    onsubmit: (e) => {
      e.preventDefault();
      onSearch(Object.fromEntries(inputs.map(([name, input]) => [name, input.value.trim()])));
    },
  },
  inputs.map(([, , label]) => label),
  el('button', { type: 'submit' }, 'Search'),
  el('span', { class: 'spacer' }),
  actions.length ? el('span', { class: 'group' }, actions) : null,
  pagerNode);
  return form;
}

export function pager({ total, limit, offset, onChange }) {
  const pages = Math.max(1, Math.ceil(total / limit));
  const page = Math.floor(offset / limit) + 1;
  const prev = button('Prev', () => onChange(Math.max(0, offset - limit)));
  const next = button('Next', () => onChange(offset + limit));
  prev.disabled = offset === 0;
  next.disabled = offset + limit >= total;
  return el('span', { class: 'group' },
    prev,
    el('span', { class: 'page-box', title: `${total} records` }, `Page ${page} / ${pages}`),
    next);
}

export function table({ columns, rows, onRowClick, empty = 'Không có dữ liệu' }) {
  if (!rows.length) return el('div', { class: 'empty' }, empty);
  const head = el('tr', {}, columns.map((c) => el('th', { scope: 'col' }, c.label)));
  const body = rows.map((row) => {
    const tr = el('tr', {}, columns.map((c) => el('td', { class: c.class }, c.render(row))));
    if (onRowClick) {
      tr.className = 'clickable';
      tr.tabIndex = 0;
      tr.title = 'Click to edit';
      tr.addEventListener('click', () => onRowClick(row));
      tr.addEventListener('keydown', (e) => {
        if (e.key === 'Enter') onRowClick(row);
      });
    }
    return tr;
  });
  return el('div', { class: 'table-wrap' }, el('table', {}, el('thead', {}, head), el('tbody', {}, body)));
}

// ---------- searchable multi-select ----------

function multiSelect(def) {
  const locked = new Set(def.locked ?? []);
  const selected = new Set([...(def.value ?? []), ...locked]);
  const byValue = new Map(def.options.map((o) => [o.value, o]));

  const trigger = el('button', { type: 'button', class: 'ms-trigger', 'aria-expanded': 'false' });
  const search = el('input', { type: 'search', placeholder: 'Search…', 'aria-label': `Search ${def.label}` });
  const counter = el('span', { class: 'muted' });
  const rows = def.options.map((o) => {
    const input = el('input', { type: 'checkbox', value: o.value, checked: selected.has(o.value), disabled: locked.has(o.value) });
    input.addEventListener('change', () => {
      if (input.checked) selected.add(o.value);
      else selected.delete(o.value);
      refresh();
    });
    const row = el('label', {}, input, el('span', {}, o.label, o.hint ? el('span', { class: 'muted' }, ` — ${o.hint}`) : null));
    row.dataset.search = `${o.label} ${o.hint ?? ''}`.toLowerCase();
    return { o, input, row };
  });
  const list = el('div', { class: 'ms-list' }, rows.length ? rows.map((r) => r.row) : el('span', { class: 'muted' }, 'Chưa có mục nào'));
  const clearBtn = button('Clear', () => {
    for (const r of rows) {
      if (locked.has(r.o.value)) continue;
      r.input.checked = false;
      selected.delete(r.o.value);
    }
    refresh();
  });
  const done = button('Done', () => toggle(false));
  const panel = el('div', { class: 'ms-panel', hidden: true }, search, list, el('div', { class: 'ms-tools' }, counter, el('span', { class: 'group' }, clearBtn, ' ', done)));

  function refresh() {
    const labels = [...selected].map((v) => byValue.get(v)?.label ?? v);
    const shown = labels.slice(0, 4).join(', ');
    trigger.textContent = labels.length === 0
      ? '— None selected —'
      : `${labels.length} selected: ${shown}${labels.length > 4 ? ` +${labels.length - 4} more` : ''}`;
    counter.textContent = `${labels.length} / ${rows.length} selected`;
  }

  function toggle(open) {
    panel.hidden = !open;
    trigger.setAttribute('aria-expanded', String(open));
    if (open) search.focus();
  }

  search.addEventListener('input', () => {
    const q = search.value.trim().toLowerCase();
    for (const r of rows) r.row.hidden = q !== '' && !r.row.dataset.search.includes(q);
  });
  // Enter in the search box must not submit the dialog form.
  search.addEventListener('keydown', (e) => {
    if (e.key === 'Enter') e.preventDefault();
    if (e.key === 'Escape') {
      e.preventDefault();
      toggle(false);
      trigger.focus();
    }
  });
  trigger.addEventListener('click', () => toggle(panel.hidden));
  refresh();

  return {
    node: el('div', { class: 'field' }, el('span', {}, def.label), trigger, panel, def.hint ? el('span', { class: 'hint' }, def.hint) : null),
    read: () => [...selected],
  };
}

// ---------- dialogs ----------

function dialogNode() {
  return document.getElementById('dialog');
}

function field(def) {
  const id = `f-${def.name}`;
  const hint = def.hint ? el('span', { class: 'hint' }, def.hint) : null;

  if (def.type === 'multiselect') return multiSelect(def);

  if (def.type === 'readonly') {
    return {
      node: el('div', { class: 'field' }, el('span', {}, def.label), el('div', { class: 'readonly' }, def.value ?? '—'), hint),
      read: () => undefined,
    };
  }

  if (def.type === 'checkbox') {
    const input = el('input', { id, name: def.name, type: 'checkbox', checked: !!def.value });
    return { node: el('label', { class: 'check' }, input, def.label), read: () => input.checked };
  }

  let input;
  if (def.type === 'select') {
    input = el('select', { id, name: def.name, required: def.required, disabled: def.disabled },
      def.options.map((o) => el('option', { value: o.value, selected: o.value === (def.value ?? '') }, o.label)));
  } else if (def.type === 'textarea') {
    input = el('textarea', { id, name: def.name, required: def.required, maxlength: def.maxlength });
    input.value = def.value ?? '';
  } else {
    input = el('input', {
      id, name: def.name, type: def.type ?? 'text', required: def.required, minlength: def.minlength,
      maxlength: def.maxlength, autocomplete: def.autocomplete ?? 'off', placeholder: def.placeholder,
    });
    input.value = def.value ?? '';
  }
  return {
    node: el('label', { class: 'field', for: id }, el('span', {}, def.label), input, hint),
    read: () => input.value,
  };
}

// formDialog renders fields in the shared <dialog>. onSubmit errors stay inside the dialog.
// extraActions render on the left of the footer (e.g. Delete); pass submitLabel: null for a read-only dialog.
export function formDialog({ title, description, fields = [], submitLabel = 'Save', cancelLabel = 'Cancel', extraActions = [], onSubmit }) {
  const dialog = dialogNode();
  const controls = fields.map((f) => [f.name, field(f)]);
  const error = el('p', { class: 'form-error', role: 'alert', hidden: true });
  const submit = submitLabel ? el('button', { type: 'submit' }, submitLabel) : null;
  const cancel = button(cancelLabel, () => dialog.close('cancel'));

  const showError = (err) => {
    error.replaceChildren(el('strong', {}, 'Error: '), err?.message || 'Có lỗi xảy ra');
    error.hidden = false;
  };

  const extras = extraActions.map((a) => button(a.label, async () => {
    error.hidden = true;
    try {
      await a.onClick();
    } catch (err) {
      showError(err);
    }
  }));

  const form = el('form', {
    method: 'dialog',
    novalidate: true,
    onsubmit: async (e) => {
      e.preventDefault();
      if (!submit) return;
      if (!form.checkValidity()) {
        form.reportValidity();
        return;
      }
      const values = Object.fromEntries(controls.map(([name, c]) => [name, c.read()]));
      error.hidden = true;
      submit.disabled = true;
      try {
        await onSubmit(values);
        dialog.close('ok');
      } catch (err) {
        showError(err);
      } finally {
        submit.disabled = false;
      }
    },
  },
  el('div', { class: 'dialog-head' }, el('h2', {}, title), description ? el('p', { class: 'muted' }, description) : null),
  el('div', { class: 'dialog-body' }, error, controls.map(([, c]) => c.node)),
  el('div', { class: 'dialog-foot' }, extras, el('span', { class: 'spacer' }), cancel, submit));

  clear(dialog).append(form);
  dialog.showModal();
  form.querySelector('.dialog-body input:not([type="checkbox"]):not([type="search"]), .dialog-body select, .dialog-body textarea')?.focus();
}

export function confirmDialog({ title, message, confirmLabel = 'Delete', onConfirm }) {
  formDialog({ title, description: message, submitLabel: confirmLabel, onSubmit: onConfirm });
}

// run wraps an async action with an error toast; returns undefined on failure.
export async function run(action, successMessage) {
  try {
    const result = await action();
    if (successMessage) toast(successMessage);
    return result;
  } catch (err) {
    if (err?.status !== 401 && err?.status !== 403) toast(err?.message || 'Có lỗi xảy ra', 'error');
    return undefined;
  }
}

// listView wires a filter bar + table + pager with state kept by the caller across tab switches.
export async function listView(container, { state, pageSize = 20, filters, actions = [], load, columns, onRowClick, empty }) {
  const rerender = () => listView(container, { state, pageSize, filters, actions, load, columns, onRowClick, empty });
  const body = el('div', {}, el('div', { class: 'empty' }, 'Đang tải…'));
  const bar = el('div');
  clear(container).append(bar, body);

  const page = await run(() => load({ ...state.filters, limit: pageSize, offset: state.offset }));
  const total = page?.total ?? 0;
  if (page && page.items.length === 0 && state.offset > 0) {
    state.offset = Math.max(0, state.offset - pageSize);
    return rerender();
  }

  bar.replaceWith(filterBar({
    fields: filters,
    values: state.filters,
    actions,
    onSearch: (values) => {
      state.filters = values;
      state.offset = 0;
      rerender();
    },
    pager: pager({
      total,
      limit: pageSize,
      offset: state.offset,
      onChange: (next) => {
        state.offset = next;
        rerender();
      },
    }),
  }));
  if (!page) {
    clear(body).append(el('div', { class: 'empty' }, 'Không tải được dữ liệu'));
    return;
  }
  clear(body).append(table({ columns, rows: page.items, onRowClick, empty }));
}
