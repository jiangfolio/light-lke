import { defineStore } from 'pinia'
import { computed, ref } from 'vue'

import * as authApi from '@/api/auth'
import { fetchMe } from '@/api/profile'
import { clearToken, getToken, getUserInfo, setToken, setUserInfo } from '@/lib/auth-token'
import { encryptPassword } from '@/lib/crypto/sm2'

type LoginUser = {
  id: string
  username: string
  nickname: string
  avatar?: string
}

const MUST_CHANGE_KEY = 'must_change_password'

/**
 * 登录态：token、用户信息、登录/退出流程（对齐 admin user store，无 RBAC）。
 */
export const useUserStore = defineStore('user', () => {
  const token = ref(getToken())
  const userInfo = ref<LoginUser | null>(getUserInfo<LoginUser>())
  const mustChangePassword = ref(localStorage.getItem(MUST_CHANGE_KEY) === '1')

  const isLogin = computed(() => Boolean(token.value))

  function applyLoginData(data: any) {
    setToken(data.token)
    setUserInfo(data.user)
    token.value = data.token
    userInfo.value = data.user
    const must = data.must_change_password === '1' || data.must_change_password === 1
    mustChangePassword.value = must
    localStorage.setItem(MUST_CHANGE_KEY, must ? '1' : '0')
    return data
  }

  /** 账密登录。 */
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
    return applyLoginData(data)
  }

  /** 邮箱验证码登录。 */
  async function loginByEmail(payload: { email: string; otp_code: string }) {
    const data = await authApi.login({
      login_type: 'email_otp',
      email: payload.email,
      otp_code: payload.otp_code,
      channel: 'email',
    })
    return applyLoginData(data)
  }

  /** 自助注册：加密密码后提交，成功不写 token。 */
  async function register(payload: {
    username: string
    password: string
    captcha_id: string
    captcha_code: string
  }) {
    // 1. 取公钥并加密密码
    const { public_key } = await authApi.fetchPublicKey()
    const cipher = encryptPassword(payload.password, public_key)
    // 2. 提交注册（昵称由后端随机生成）
    await authApi.register({
      username: payload.username,
      password: cipher,
      captcha_id: payload.captcha_id,
      captcha_code: payload.captcha_code,
    })
  }

  /** 退出：尽量调后端注销，并清空本地会话。 */
  async function logout(callApi = true) {
    if (callApi && token.value) {
      try {
        await authApi.logout()
      } catch {
        // 忽略网络失败，本地仍要清会话
      }
    }
    clearToken()
    localStorage.removeItem(MUST_CHANGE_KEY)
    token.value = ''
    userInfo.value = null
    mustChangePassword.value = false
  }

  function hydrateFromStorage() {
    token.value = getToken()
    userInfo.value = getUserInfo<LoginUser>()
    mustChangePassword.value = localStorage.getItem(MUST_CHANGE_KEY) === '1'
  }

  /** 从 profile/me 刷新昵称与头像，供顶栏/对话侧栏用户区展示。 */
  async function refreshProfile() {
    if (!token.value) return null
    const detail = await fetchMe()
    const next: LoginUser = {
      id: String(detail?.id || userInfo.value?.id || ''),
      username: String(detail?.username || userInfo.value?.username || ''),
      nickname: String(detail?.nickname || userInfo.value?.nickname || ''),
      avatar: detail?.avatar || userInfo.value?.avatar || '',
    }
    userInfo.value = next
    setUserInfo(next)
    return next
  }

  function clearMustChange() {
    mustChangePassword.value = false
    localStorage.setItem(MUST_CHANGE_KEY, '0')
  }

  return {
    token,
    userInfo,
    mustChangePassword,
    isLogin,
    login,
    loginByEmail,
    register,
    logout,
    hydrateFromStorage,
    refreshProfile,
    clearMustChange,
  }
})
