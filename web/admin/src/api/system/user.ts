import { http } from '@/lib/http'
import { ensureReauthTicket, reauthHeaders } from '@/lib/reauth'

export function getUserResources() {
  return http.get('/api/v1/user/resources') as Promise<any>
}

export function createUser(data: any) {
  return http.post('/api/v1/user/create', data) as Promise<any>
}

export function updateUser(data: any) {
  return http.post('/api/v1/user/update', data) as Promise<any>
}

export function unlockUser(id: any) {
  return http.post('/api/v1/user/unlock', { id }) as Promise<any>
}

export async function deleteUser(ids: any) {
  const ticket = await ensureReauthTicket()
  return http.post(
    '/api/v1/user/delete',
    { ids },
    {
      headers: reauthHeaders(ticket),
    },
  ) as Promise<any>
}

export function getUserDetail(id: any) {
  return http.get('/api/v1/user/detail', { params: { id } }) as Promise<any>
}

export function pageUser(params: any) {
  return http.get('/api/v1/user/page', { params }) as Promise<any>
}

export function bindUserRoles(userId: any, roleIds: any) {
  return http.post('/api/v1/user/role/bind', {
    user_id: userId,
    role_ids: roleIds,
  }) as Promise<any>
}

export function unbindUserRoles(userId: any, roleIds: any) {
  return http.post('/api/v1/user/role/unbind', {
    user_id: userId,
    role_ids: roleIds,
  }) as Promise<any>
}

/** 更新当前登录用户头像 object_key（独立接口）。 */
export function updateUserAvatar(avatar: string) {
  return http.post('/api/v1/user/avatar/update', { avatar }) as Promise<any>
}

/** 公开头像读图 URL（可加 v 做缓存穿透）。 */
export function userAvatarUrl(userId: string, version?: string) {
  const q = new URLSearchParams({ id: userId })
  if (version) q.set('v', version)
  return `/api/v1/user/avatar?${q.toString()}`
}
