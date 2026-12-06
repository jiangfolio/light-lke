import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import * as authApi from '@/api/system/auth'
import { clearToken, getToken, getUserInfo, setToken, setUserInfo } from '@/lib/auth/token'
import { encryptPassword } from '@/lib/auth/sm2'

import { usePermissionStore } from './permission'
import { useTabsStore } from './tabs'

type LoginUser = {
  id: string
  username: string
  nickname: string
  avatar?: string
  org_id: string
}

/**
 * 登录态：token、用户信息、登录/退出流程。
 */
export const useUserStore = defineStore('user', () => {
  const token = ref(getToken())
  const userInfo = ref<LoginUser | null>(getUserInfo<LoginUser>())

  const isLogin = computed(() => Boolean(token.value))

  /** 账密登录：拉取公钥后 SM2 加密密码。 */
  async function login(payload: {
    username: string
    password: string
    captcha_id: string
    captcha_code: string
  }) {
    const { public_key } = await authApi.fetchPublicKey()
    const cipher = encryptPassword(payload.password, public_key)
    const data = await authApi.login({
      login_type: 'password',
      username: payload.username,
      password: cipher,
      captcha_id: payload.captcha_id,
      captcha_code: payload.captcha_code,
    })
    setToken(data.token)
    setUserInfo(data.user)
    token.value = data.token
    userInfo.value = data.user
    return data
  }

  /** 邮箱验证码登录。 */
  async function loginByEmail(payload: { email: string; otp_code: string }) {
    const data = await authApi.login({
      login_type: 'email_otp',
      email: payload.email,
      otp_code: payload.otp_code,
      channel: 'email',
    })
    setToken(data.token)
    setUserInfo(data.user)
    token.value = data.token
    userInfo.value = data.user
    return data
  }

  /** 退出：尽量调后端注销，并清空本地路由/权限/页签。 */
  async function logout(callApi = true) {
    // 1. 有 token 时尝试通知后端（失败忽略）
    if (callApi && token.value) {
      try {
        await authApi.logout()
      } catch {
        // 忽略网络失败，本地仍要清会话
      }
    }
    // 2. 清本地会话与权限缓存
    clearToken()
    token.value = ''
    userInfo.value = null
    usePermissionStore().reset()
    useTabsStore().resetAll()
  }

  function hydrateFromStorage() {
    token.value = getToken()
    userInfo.value = getUserInfo<LoginUser>()
  }

  return { token, userInfo, isLogin, login, loginByEmail, logout, hydrateFromStorage }
})
