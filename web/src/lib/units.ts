import { sr } from '../api/sr'
import type { PickerOption } from '../components/SearchPicker.vue'
import { UNIT_TYPES } from './workflow'

/** The endpoint returns every unit, so the search runs here. */
export async function unitSearch(q: string): Promise<PickerOption[]> {
  const units = await sr.orgUnits()
  const names = new Map(units.map((unit) => [unit.id, unit.name]))
  const words = q.toLocaleLowerCase('vi')
  return units
    .filter((unit) => unit.name.toLocaleLowerCase('vi').includes(words))
    .slice(0, 20)
    .map((unit) => ({
      id: unit.id,
      label: unit.name,
      sub: [UNIT_TYPES[unit.unit_type], unit.parent_id && names.get(unit.parent_id)].filter(Boolean).join(' · '),
    }))
}
