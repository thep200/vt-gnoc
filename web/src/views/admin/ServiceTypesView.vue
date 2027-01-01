<script setup lang="ts">
import { reactive, ref } from 'vue'
import { sr } from '../../api/sr'
import type { AdminServiceType, Ref } from '../../api/types'
import { isAdmin } from '../../auth/me'
import ActionDialog from '../../components/ActionDialog.vue'
import LoadState from '../../components/LoadState.vue'
import PageHead from '../../components/PageHead.vue'
import SearchPicker from '../../components/SearchPicker.vue'
import { useLoad } from '../../components/useLoad'
import { useSubmit } from '../../components/useSubmit'
import { unitSearch } from '../../lib/units'

const { data, error, loading, reload } = useLoad(sr.adminServiceTypes)
const { busy, error: saveError, submit } = useSubmit()

const categories = ref<Ref[]>([])
/** null: closed; an empty id: a new service type. */
const editing = ref<string | null>(null)
const form = reactive({ code: '', name: '', description: '', category_id: '', owner_unit_id: '', owner_unit_name: '', new_code: '', new_name: '' })
const NEW_CATEGORY = 'new'

function open(type?: AdminServiceType) {
  Object.assign(form, {
    code: type?.code ?? '',
    name: type?.name ?? '',
    description: type?.description ?? '',
    category_id: type?.category.id ?? '',
    owner_unit_id: type?.owner_unit.id ?? '',
    owner_unit_name: type?.owner_unit.name ?? '',
    new_code: '',
    new_name: '',
  })
  // Kept in the list so that the current category shows even if the list fails to load.
  categories.value = type ? [type.category] : []
  editing.value = type?.id ?? ''
  submit(async () => {
    categories.value = await sr.categories()
  })
}

function problem(): string {
  if (!form.name.trim()) return 'Cần nhập tên.'
  if (!editing.value && !form.code.trim()) return 'Cần nhập mã.'
  if (!form.category_id) return 'Cần chọn nhóm.'
  if (form.category_id === NEW_CATEGORY && !(form.new_code.trim() && form.new_name.trim())) return 'Cần nhập mã và tên nhóm mới.'
  if (!form.owner_unit_id) return 'Cần chọn đơn vị cung cấp.'
  return ''
}

async function save() {
  saveError.value = problem()
  if (saveError.value) return
  const ok = await submit(async () => {
    if (form.category_id === NEW_CATEGORY) {
      const created = await sr.createCategory(form.new_code.trim(), form.new_name.trim())
      categories.value = [...categories.value, created]
      form.category_id = created.id
    }
    const input = {
      name: form.name.trim(),
      description: form.description.trim(),
      category_id: form.category_id,
      owner_unit_id: form.owner_unit_id,
    }
    if (editing.value) await sr.updateServiceType(editing.value, input)
    else await sr.createServiceType({ code: form.code.trim(), ...input })
  })
  if (!ok) return
  editing.value = null
  reload()
}

const toggling = useSubmit()
async function toggle(type: AdminServiceType) {
  if (await toggling.submit(() => sr.updateServiceType(type.id, { is_active: !type.is_active }))) reload()
}
</script>

<template>
  <PageHead title="Loại dịch vụ" sub="Mỗi loại có đơn vị cung cấp, form và luồng duyệt riêng">
    <button class="btn p" type="button" @click="open()">+ Thêm loại</button>
  </PageHead>
  <p v-if="toggling.error.value" class="alert bad" role="alert">{{ toggling.error.value }}</p>
  <div class="card">
    <LoadState :loading="loading" :error="error" :ready="!!data" :empty="!data?.length && 'Chưa có loại dịch vụ nào.'" @retry="reload">
      <div class="scroll">
        <table>
          <thead>
            <tr><th>Tên</th><th>Nhóm</th><th>Đơn vị cung cấp</th><th>Form</th><th>Luồng</th><th>Trạng thái</th><th><span class="sr-only">Thao tác</span></th></tr>
          </thead>
          <tbody>
            <tr v-for="type in data" :key="type.id">
              <td>{{ type.name }}<div class="small muted">{{ type.code }}</div></td>
              <td>{{ type.category.name }}</td>
              <td>{{ type.owner_unit.name }}</td>
              <td><RouterLink :to="`/admin/services/${type.id}/form`" :aria-label="`Form của ${type.name}`"><u>{{ type.form_version ? `v${type.form_version}` : 'Chưa có' }}</u></RouterLink></td>
              <td><RouterLink :to="`/admin/services/${type.id}/workflow`" :aria-label="`Luồng của ${type.name}`"><u>{{ type.step_count }} bước</u></RouterLink></td>
              <td><span class="tag" :class="{ ok: type.is_active }">{{ type.is_active ? 'Đang mở' : 'Đang đóng' }}</span></td>
              <td>
                <div class="row nowrap">
                  <button class="btn sm" type="button" :aria-label="`Sửa ${type.name}`" @click="open(type)">Sửa</button>
                  <button class="btn sm" type="button" :disabled="toggling.busy.value" :aria-label="`${type.is_active ? 'Đóng' : 'Mở'} ${type.name}`" @click="toggle(type)">
                    {{ type.is_active ? 'Đóng' : 'Mở' }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </LoadState>
  </div>

  <ActionDialog
    v-if="editing !== null"
    :title="editing ? 'Sửa loại dịch vụ' : 'Thêm loại dịch vụ'"
    action="Lưu"
    :busy="busy"
    :error="saveError"
    @confirm="save"
    @close="editing = null"
  >
    <div v-if="!editing" class="f">
      <label for="st-code">Mã <em>*</em></label>
      <input id="st-code" v-model="form.code" placeholder="vd: vm" />
    </div>
    <div class="f">
      <label for="st-name">Tên <em>*</em></label>
      <input id="st-name" v-model="form.name" />
    </div>
    <div class="f">
      <label for="st-desc">Mô tả</label>
      <textarea id="st-desc" v-model="form.description" />
    </div>
    <div class="f">
      <label for="st-cat">Nhóm <em>*</em></label>
      <select id="st-cat" v-model="form.category_id">
        <option value="">Chọn…</option>
        <option v-for="category in categories" :key="category.id" :value="category.id">{{ category.name }}</option>
        <option v-if="isAdmin" :value="NEW_CATEGORY">+ Nhóm mới</option>
      </select>
    </div>
    <div v-if="form.category_id === NEW_CATEGORY" class="cols">
      <div class="f"><label for="cat-code">Mã nhóm <em>*</em></label><input id="cat-code" v-model="form.new_code" /></div>
      <div class="f"><label for="cat-name">Tên nhóm <em>*</em></label><input id="cat-name" v-model="form.new_name" /></div>
    </div>
    <div class="f">
      <label for="st-unit">Đơn vị cung cấp <em>*</em></label>
      <SearchPicker
        id="st-unit"
        label="Đơn vị cung cấp"
        placeholder="Tìm đơn vị"
        :selected="form.owner_unit_name"
        :search="unitSearch"
        @pick="Object.assign(form, { owner_unit_id: $event?.id ?? '', owner_unit_name: $event?.label ?? '' })"
      />
    </div>
  </ActionDialog>
</template>
