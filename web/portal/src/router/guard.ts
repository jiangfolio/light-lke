import type { Router } from 'vue-router'

import { getToken } from '@/lib/auth/token'
import { useUserStore } from '@/stores/user'

/**
 * 全局路由守卫：鉴权（无 RBAC 动态路由）。
 * 公开页（登录/注册/首页/404）无 token 可访问；个人中心需登录。
 */
export function setupRouterGuard(router: Router) {
  router.beforeEach(async (to) => {
    const token = getToken()
    const isPublic = Boolean(to.meta.public)

    // 1. 登录/注册页：已登录则进首页，未登录放行
    if (to.path === '/login' || to.path === '/register') {
      return token ? { path: '/' } : true
    }

    // 2. 无 token：公开页放行，否则跳登录并带回跳地址
    if (!token) {
      return isPublic ? true : { path: '/login', query: { redirect: to.fullPath } }
    }

    // 3. 有 token：hydrate 本地用户信息后放行；强制改密仅允许 profile
    useUserStore().hydrateFromStorage()
    if (useUserStore().mustChangePassword && to.path !== '/profile') {
      return { path: '/profile', query: { tab: 'password' } }
    }
    return true
  })
}
