<script setup lang="ts">
import { message } from 'antdv-next'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { fetchCaptcha, sendEmailLoginCode } from '@/api/auth'
import { fetchPublicConfig } from '@/api/config'
import {
  DEFAULT_AUTH_PUBLIC_POLICY,
  parseAuthPublicPolicy,
  validateCaptchaCode,
  validateEmail,
  validateLoginPassword,
  validateOtpCode,
  validateUsername,
} from '@/lib/auth/policy'
import { getRememberUsername, setRememberUsername } from '@/lib/auth/token'
import { useUserStore } from '@/stores/user'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()

const formRef = ref()
const loading = ref(false)
const sending = ref(false)
const remember = ref(Boolean(getRememberUsername()))
const captchaId = ref('')
const captchaImage = ref('')
const loginMode = ref<'password' | 'email'>('password')
const cooldown = ref(0)
const policy = reactive({ ...DEFAULT_AUTH_PUBLIC_POLICY })

const form = reactive({
  username: getRememberUsername() || '',
  password: '',
  captcha_code: '',
  email: '',
  otp_code: '',
})

let cooldownTimer: number | undefined

const rules = computed(() => {
  // 分支字段集合不同，断言为 Rules 映射避免联合类型带 optional undefined
  if (loginMode.value === 'email') {
    return {
      email: [
        {
          validator: (_rule: unknown, value: string) => {
            const err = validateEmail(String(value || ''))
            return err ? Promise.reject(err) : Promise.resolve()
          },
        },
      ],
      otp_code: [
        {
          validator: (_rule: unknown, value: string) => {
            const err = validateOtpCode(String(value || ''), policy.otpLength)
            return err ? Promise.reject(err) : Promise.resolve()
          },
        },
      ],
    } as any
  }
  return {
    username: [
      {
        validator: (_rule: unknown, value: string) => {
          const err = validateUsername(String(value || ''))
          return err ? Promise.reject(err) : Promise.resolve()
        },
      },
    ],
    password: [
      {
        validator: (_rule: unknown, value: string) => {
          const err = validateLoginPassword(String(value || ''))
          return err ? Promise.reject(err) : Promise.resolve()
        },
      },
    ],
    captcha_code: [
      {
        validator: (_rule: unknown, value: string) => {
          const err = validateCaptchaCode(String(value || ''), policy.captchaLength)
          return err ? Promise.reject(err) : Promise.resolve()
        },
      },
    ],
  } as any
})

async function loadPolicy() {
  try {
    const data = await fetchPublicConfig()
    const items = data?.items ?? data?.Items ?? []
    Object.assign(policy, parseAuthPublicPolicy(items))
  } catch {
    // 策略失败沿用默认
  }
}

async function loadCaptcha() {
  try {
    const data = await fetchCaptcha()
    captchaId.value = data.captcha_id
    const img = data.captcha_image || ''
    captchaImage.value = img.startsWith('data:') ? img : `data:image/png;base64,${img}`
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '验证码加载失败')
  }
}

function startCooldown(sec = 60) {
  cooldown.value = sec
  window.clearInterval(cooldownTimer)
  cooldownTimer = window.setInterval(() => {
    cooldown.value -= 1
    if (cooldown.value <= 0) {
      window.clearInterval(cooldownTimer)
      cooldown.value = 0
    }
  }, 1000)
}

async function onSendCode() {
  const err = validateEmail(form.email)
  if (err) {
    message.error(err)
    return
  }
  const captchaErr = validateCaptchaCode(form.captcha_code, policy.captchaLength)
  if (captchaErr) {
    message.error(captchaErr)
    return
  }
  if (sending.value || cooldown.value > 0) return
  sending.value = true
  try {
    await sendEmailLoginCode({
      email: form.email.trim(),
      captcha_id: captchaId.value,
      captcha_code: form.captcha_code,
      channel: 'email',
    })
    message.success('若邮箱已绑定账号，验证码已发送')
    startCooldown()
    form.captcha_code = ''
    await loadCaptcha()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '发送失败')
    form.captcha_code = ''
    await loadCaptcha()
  } finally {
    sending.value = false
  }
}

async function onSubmit() {
  if (loading.value) return
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  loading.value = true
  try {
    if (loginMode.value === 'email') {
      await userStore.loginByEmail({
        email: form.email.trim(),
        otp_code: form.otp_code,
      })
    } else {
      await userStore.login({
        username: form.username.trim(),
        password: form.password,
        captcha_id: captchaId.value,
        captcha_code: form.captcha_code,
      })
      setRememberUsername(remember.value ? form.username.trim() : '')
    }
    message.success('登录成功')
    if (userStore.mustChangePassword) {
      await router.replace({ path: '/profile', query: { tab: 'password' } })
      return
    }
    const redirect = (route.query.redirect as string) || '/'
    await router.replace(redirect)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '登录失败')
    form.captcha_code = ''
    form.otp_code = ''
    await loadCaptcha()
  } finally {
    loading.value = false
  }
}

function onModeChange(mode: string | number) {
  loginMode.value = mode === 'email' ? 'email' : 'password'
  form.captcha_code = ''
  form.otp_code = ''
  loadCaptcha()
}

onMounted(() => {
  loadPolicy()
  loadCaptcha()
})
</script>

<template>
  <div class="login-bg">
    <div class="login-card">
      <div class="login-welcome">
        <div class="welcome-copy">
          <p class="welcome-title">欢迎登录 LIGHT</p>
          <p class="welcome-sub">轻量 · 简洁 · 安全的业务门户</p>
        </div>
      </div>
      <div class="login-form-pane">
        <h2 class="login-form-title">账号登录</h2>
        <ASegmented
          :value="loginMode"
          block
          :options="[
            { label: '账号密码', value: 'password' },
            { label: '邮箱验证码', value: 'email' },
          ]"
          class="mode-switch"
          @change="onModeChange"
        />
        <AForm
          ref="formRef"
          layout="vertical"
          :model="form"
          :rules="rules"
          @finish="onSubmit"
          @submit.prevent="onSubmit"
        >
          <template v-if="loginMode === 'password'">
            <AFormItem label="用户名" name="username">
              <AInput
                v-model:value="form.username"
                size="large"
                placeholder="字母、数字、下划线"
                allow-clear
                autocomplete="username"
                :maxlength="32"
              />
            </AFormItem>
            <AFormItem label="密码" name="password">
              <AInputPassword
                v-model:value="form.password"
                size="large"
                placeholder="请输入密码"
                autocomplete="current-password"
              />
            </AFormItem>
            <AFormItem label="验证码" name="captcha_code">
              <div class="captcha-row">
                <AInput
                  v-model:value="form.captcha_code"
                  size="large"
                  placeholder="请输入验证码"
                  :maxlength="policy.captchaLength"
                  @press-enter="onSubmit"
                />
                <img
                  class="captcha-img"
                  :src="captchaImage"
                  alt="验证码"
                  title="点击刷新"
                  @click="loadCaptcha"
                />
              </div>
            </AFormItem>
            <div class="extra-row">
              <ACheckbox v-model:checked="remember">记住用户名</ACheckbox>
              <RouterLink class="link" to="/forgot-password">忘记密码</RouterLink>
            </div>
          </template>
          <template v-else>
            <AFormItem label="邮箱" name="email">
              <AInput
                v-model:value="form.email"
                size="large"
                placeholder="请输入绑定邮箱"
                allow-clear
                autocomplete="email"
              />
            </AFormItem>
            <AFormItem label="图形验证码" name="captcha_code">
              <div class="captcha-row">
                <AInput
                  v-model:value="form.captcha_code"
                  size="large"
                  placeholder="发码前校验"
                  :maxlength="policy.captchaLength"
                />
                <img
                  class="captcha-img"
                  :src="captchaImage"
                  alt="验证码"
                  title="点击刷新"
                  @click="loadCaptcha"
                />
              </div>
            </AFormItem>
            <AFormItem label="邮箱验证码" name="otp_code">
              <div class="captcha-row">
                <AInput
                  v-model:value="form.otp_code"
                  size="large"
                  placeholder="请输入邮箱验证码"
                  :maxlength="policy.otpLength"
                  @press-enter="onSubmit"
                />
                <AButton
                  size="large"
                  :loading="sending"
                  :disabled="cooldown > 0"
                  @click="onSendCode"
                >
                  {{ cooldown > 0 ? `${cooldown}s` : '发送验证码' }}
                </AButton>
              </div>
            </AFormItem>
          </template>
          <AButton
            type="primary"
            html-type="button"
            size="large"
            block
            :loading="loading"
            @click="onSubmit"
          >
            登录
          </AButton>
          <div class="auth-switch">
            没有账号？
            <RouterLink to="/register">去注册</RouterLink>
          </div>
        </AForm>
      </div>
    </div>
  </div>
</template>

<style scoped lang="less">
.login-bg {
  box-sizing: border-box;
  display: flex;
  min-height: 100vh;
  min-height: 100dvh;
  align-items: center;
  justify-content: center;
  padding: 24px;
  background-image: url('@/assets/images/login/login-bg.png');
  background-size: cover;
  background-position: center;
}

.login-card {
  display: flex;
  width: 100%;
  max-width: 888px;
  min-height: 600px;
  overflow: hidden;
  background: #fff;
  box-shadow:
    0 4px 16px rgba(47, 84, 150, 0.08),
    0 18px 48px rgba(36, 72, 140, 0.16);

  @media (max-width: 860px) {
    min-height: 0;
    flex-direction: column;
  }
}

.login-welcome {
  position: relative;
  width: 444px;
  flex-shrink: 0;
  background-image: url('@/assets/images/login/left-bg1.png');
  background-size: cover;
  background-position: center;

  @media (max-width: 860px) {
    display: none;
  }
}

.welcome-copy {
  position: absolute;
  top: 82px;
  right: 28px;
  left: 28px;
  text-align: center;
}

.welcome-title {
  margin: 0;
  font-size: 22px;
  font-weight: 600;
  line-height: 30px;
  letter-spacing: 0.4px;
  color: #1e293b;
}

.welcome-sub {
  margin: 8px 0 0;
  font-size: 14px;
  font-weight: 400;
  line-height: 22px;
  letter-spacing: 0.6px;
  color: #64748b;
}

.login-form-pane {
  display: flex;
  width: 444px;
  flex-direction: column;
  justify-content: center;
  padding: 34px 42px;

  @media (max-width: 860px) {
    width: 100%;
  }
}

.login-form-title {
  margin-bottom: 16px;
  font-size: 20px;
  font-weight: 600;
  color: #1e1e1e;
  text-align: center;
}

.mode-switch {
  margin-bottom: 20px;
}

.captcha-row {
  display: flex;
  width: 100%;
  align-items: center;
  gap: 12px;
}

.captcha-img {
  width: 120px;
  height: 40px;
  flex-shrink: 0;
  cursor: pointer;
  border: 1px solid #e5e7eb;
  object-fit: contain;
  background: #f8fafc;
}

.extra-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.link {
  color: #1677ff;
  text-decoration: none;
}

.auth-switch {
  margin-top: 16px;
  text-align: center;
  font-size: 14px;
  color: rgba(0, 0, 0, 0.55);

  a {
    color: #1677ff;
  }
}
</style>
