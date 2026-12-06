<script setup lang="ts">
/**
 * 忘记密码：无 token 时申请重置链接；带 token 时设置新密码并强退后跳转登录。
 */
import { message } from 'antdv-next'
import { computed, onMounted, onUnmounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import { fetchCaptcha, fetchPublicKey, forgotReset, forgotSendCode } from '@/api/system/auth'
import { fetchPublicConfig } from '@/api/system/config'
import { encryptPassword } from '@/lib/auth/sm2'
import {
  DEFAULT_AUTH_PUBLIC_POLICY,
  formatPasswordPolicyHint,
  parseAuthPublicPolicy,
  validateCaptchaCode,
  validateEmail,
  validateNewPassword,
} from '@/lib/auth/policy'

const router = useRouter()
const route = useRoute()
const formRef = ref()
const loading = ref(false)
const sending = ref(false)
const captchaId = ref('')
const captchaImage = ref('')
const cooldown = ref(0)
const redirectSec = ref(0)
const done = ref(false)
const policy = reactive({ ...DEFAULT_AUTH_PUBLIC_POLICY })
const form = reactive({
  email: '',
  captcha_code: '',
  new_password: '',
  confirm_password: '',
})

let cooldownTimer: number | undefined
let redirectTimer: number | undefined

const token = computed(() => String(route.query.token || '').trim())
const isResetStep = computed(() => !!token.value)
const pwdHint = computed(() => formatPasswordPolicyHint(policy))

const requestRules = computed(() => ({
  email: [
    {
      validator: (_: unknown, value: string) => {
        const err = validateEmail(String(value || ''))
        return err ? Promise.reject(err) : Promise.resolve()
      },
    },
  ],
  captcha_code: [
    {
      validator: (_: unknown, value: string) => {
        const err = validateCaptchaCode(String(value || ''), policy.captchaLength)
        return err ? Promise.reject(err) : Promise.resolve()
      },
    },
  ],
}))

const resetRules = computed(() => ({
  new_password: [
    {
      validator: (_: unknown, value: string) => {
        const err = validateNewPassword(String(value || ''), policy)
        return err ? Promise.reject(err) : Promise.resolve()
      },
    },
  ],
  confirm_password: [
    {
      validator: (_: unknown, value: string) => {
        if (!value) return Promise.reject('请再次输入新密码')
        if (value !== form.new_password) return Promise.reject('两次输入的密码不一致')
        return Promise.resolve()
      },
    },
  ],
}))

async function loadPolicy() {
  try {
    const data = await fetchPublicConfig()
    Object.assign(policy, parseAuthPublicPolicy(data?.items ?? data?.Items ?? []))
  } catch {
    // ignore
  }
}

async function loadCaptcha() {
  try {
    const data = await fetchCaptcha()
    captchaId.value = data.captcha_id
    const img = data.captcha_image || ''
    captchaImage.value = img.startsWith('data:') ? img : `data:image/png;base64,${img}`
  } catch (e: any) {
    message.error(e?.message || '验证码加载失败')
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

function startRedirect(sec = 3) {
  redirectSec.value = sec
  window.clearInterval(redirectTimer)
  redirectTimer = window.setInterval(() => {
    redirectSec.value -= 1
    if (redirectSec.value <= 0) {
      window.clearInterval(redirectTimer)
      router.replace('/login')
    }
  }, 1000)
}

async function onSendLink() {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  if (sending.value || cooldown.value > 0) return
  sending.value = true
  try {
    await forgotSendCode({
      email: form.email.trim(),
      captcha_id: captchaId.value,
      captcha_code: form.captcha_code,
      channel: 'email',
    })
    message.success('若邮箱已绑定账号，重置链接已发送，请查收邮件')
    startCooldown()
    form.captcha_code = ''
    await loadCaptcha()
  } catch (e: any) {
    message.error(e?.message || '发送失败')
    form.captcha_code = ''
    await loadCaptcha()
  } finally {
    sending.value = false
  }
}

async function onReset() {
  if (loading.value || done.value) return
  if (!token.value) {
    message.error('重置链接无效')
    return
  }
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  loading.value = true
  try {
    const { public_key } = await fetchPublicKey()
    const cipher = encryptPassword(form.new_password, public_key)
    await forgotReset({
      token: token.value,
      new_password: cipher,
    })
    done.value = true
    message.success('密码已重置，所有登录会话已退出')
    startRedirect(3)
  } catch (e: any) {
    message.error(e?.message || '重置失败')
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  loadPolicy()
  if (!isResetStep.value) {
    loadCaptcha()
  }
})

onUnmounted(() => {
  window.clearInterval(cooldownTimer)
  window.clearInterval(redirectTimer)
})
</script>

<template>
  <div class="forgot-bg">
    <div class="card">
      <h2>忘记密码</h2>
      <p v-if="!isResetStep" class="hint">
        输入绑定邮箱与图形验证码，系统将发送一次性重置链接（不含邮箱地址）。
      </p>
      <p v-else class="hint">请设置新密码。{{ pwdHint }}</p>

      <AForm
        v-if="!isResetStep"
        ref="formRef"
        layout="vertical"
        :model="form"
        :rules="requestRules"
        @finish="onSendLink"
      >
        <AFormItem label="邮箱" name="email">
          <AInput v-model:value="form.email" size="large" placeholder="请输入绑定邮箱" />
        </AFormItem>
        <AFormItem label="图形验证码" name="captcha_code">
          <div class="row">
            <AInput
              v-model:value="form.captcha_code"
              size="large"
              :maxlength="policy.captchaLength"
              placeholder="发信前校验"
            />
            <img class="captcha" :src="captchaImage" alt="验证码" @click="loadCaptcha" />
          </div>
        </AFormItem>
        <AButton
          type="primary"
          size="large"
          block
          :loading="sending"
          :disabled="cooldown > 0"
          @click="onSendLink"
        >
          {{ cooldown > 0 ? `${cooldown}s 后可重发` : '发送重置链接' }}
        </AButton>
        <div class="back">
          <RouterLink to="/login">返回登录</RouterLink>
        </div>
      </AForm>

      <AForm
        v-else
        ref="formRef"
        layout="vertical"
        :model="form"
        :rules="resetRules"
        @finish="onReset"
      >
        <AFormItem label="新密码" name="new_password">
          <AInputPassword v-model:value="form.new_password" size="large" :disabled="done" />
        </AFormItem>
        <AFormItem label="确认新密码" name="confirm_password">
          <AInputPassword v-model:value="form.confirm_password" size="large" :disabled="done" />
        </AFormItem>
        <AButton
          type="primary"
          size="large"
          block
          :loading="loading"
          :disabled="done"
          @click="onReset"
        >
          重置密码
        </AButton>
        <p v-if="done" class="done">密码已重置，{{ redirectSec }} 秒后跳转登录…</p>
        <div class="back">
          <RouterLink to="/login">返回登录</RouterLink>
        </div>
      </AForm>
    </div>
  </div>
</template>

<style scoped lang="less">
.forgot-bg {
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
.card {
  width: 100%;
  max-width: 440px;
  padding: 32px;
  background: #fff;
  border-radius: var(--app-border-radius, 0);
  box-shadow:
    0 4px 16px rgba(47, 84, 150, 0.08),
    0 18px 48px rgba(36, 72, 140, 0.16);
}
h2 {
  margin: 0 0 8px;
  text-align: center;
}
.hint {
  margin: 0 0 20px;
  color: #64748b;
  font-size: 13px;
}
.row {
  display: flex;
  gap: 12px;
  align-items: center;
}
.captcha {
  width: 120px;
  height: 40px;
  cursor: pointer;
  border: 1px solid #e5e7eb;
  object-fit: contain;
}
.done {
  margin: 12px 0 0;
  color: #16a34a;
  text-align: center;
  font-size: 13px;
}
.back {
  margin-top: 16px;
  text-align: center;
}
</style>
