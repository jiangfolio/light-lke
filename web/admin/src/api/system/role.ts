import { http } from '@/lib/http'
import { ensureReauthTicket, reauthHeaders } from '@/lib/reauth'

export function createRole(data: any) {
  return http.post('/api/v1/role/create', data) as Promise<any>
}

export function updateRole(data: any) {
  return http.post('/api/v1/role/update', data) as Promise<any>
}

export function deleteRole(ids: any) {
  return http.post('/api/v1/role/delete', { ids }) as Promise<any>
}

export function getRoleDetail(id: any) {
  return http.get('/api/v1/role/detail', { params: { id } }) as Promise<any>
}

export function pageRole(params: any) {
  return http.get('/api/v1/role/page', { params }) as Promise<any>
}

export async function bindRoleResources(roleId: any, resourceIds: any) {
  const ticket = await ensureReauthTicket()
  return http.post(
    '/api/v1/role/resource/bind',
    {
      role_id: roleId,
      resource_ids: resourceIds,
    },
    { headers: reauthHeaders(ticket) },
  ) as Promise<any>
}

export function unbindRoleResources(roleId: any, resourceIds: any) {
  return http.post('/api/v1/role/resource/unbind', {
    role_id: roleId,
    resource_ids: resourceIds,
  }) as Promise<any>
}
