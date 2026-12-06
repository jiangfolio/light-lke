/** 通用启用/禁用状态（用户、门户用户等），前端硬编码，不走字典。 */
export const STATUS_ENABLED = '1'
export const STATUS_DISABLED = '0'

export const statusOptions = [
  { label: '启用', value: STATUS_ENABLED },
  { label: '禁用', value: STATUS_DISABLED },
] as const

export function statusLabel(status: string | number | undefined | null) {
  return String(status) === STATUS_ENABLED ? '启用' : '禁用'
}

export function statusTagColor(status: string | number | undefined | null) {
  return String(status) === STATUS_ENABLED ? 'green' : 'red'
}
