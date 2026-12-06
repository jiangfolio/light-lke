<script setup lang="ts">
/**
 * 个人中心-绑定邮箱：发码确认后换绑，供邮箱验证码登录与找回密码使用。
 */
import { message } from 'antdv-next'
import { reactive, ref } from 'vue'

import { bindEmailConfirm, bindEmailSend, fetchCaptcha } from '@/api/system/auth'
import { validateCaptchaCode, validateEmail, validateOtpCode } from '@/lib/auth/policy'

const submitting = ref(false)
const sending = ref(false)
const captchaId = ref('')
const captchaImage = ref('')
const cooldown = ref(0)
const form = reactive({
  email: '',
  captcha_code: '',
  otp_code: '',
})

let timer: number | undefined

async function loadCaptcha() {
  const data = await fetchCaptcha()
  captchaId.value = data.captcha_id
  const img = data.captcha_image || ''
  captchaImage.value = img.startsWith('data:') ? img : `data:image/png;base64,${img}`
}

function startCooldown(sec = 60) {
  cooldown.value = sec
  window.clearInterval(timer)
  timer = window.setInterval(() => {
    cooldown.value -= 1
    if (cooldown.value <= 0) window.clearInterval(timer)
  }, 1000)
}

async function onSend() {
  const e1 = validateEmail(form.email)
  if (e1) return message.error(e1)
  const e2 = validateCaptchaCode(form.captcha_code, 4)
  if (e2) return message.error(e2)
  if (sending.value || cooldown.value > 0) return
  sending.value = true
  try {
    if (!captchaId.value) await loadCaptcha()
    await bindEmailSend({
      email: form.email.trim(),
      captcha_id: captchaId.value,
      captcha_code: form.captcha_code,
      channel: 'email',
    })
    message.success('验证码已发送')
    startCooldown()
    form.captcha_code = ''
    await loadCaptcha()
  } catch (e: any) {
    message.error(e?.message || '发送失败')
    await loadCaptcha()
  } finally {
    sending.value = false
  }
}

async function onSubmit() {
  const e1 = validateEmail(form.email)
  if (e1) return message.error(e1)
  const e2 = validateOtpCode(form.otp_code, 6)
  if (e2) return message.error(e2)
  submitting.value = true
  try {
    await bindEmailConfirm({
      email: form.email.trim(),
      otp_code: form.otp_code,
      channel: 'email',
    })
    message.success('邮箱绑定成功')
    form.otp_code = ''
  } catch (e: any) {
    message.error(e?.message || '绑定失败')
  } finally {
    submitting.value = false
  }
}

loadCaptcha()
</script>

<template>
  <ACard size="small" :bordered="false" class="panel-card" title="绑定邮箱">
    <p class="tip">绑定后可用邮箱验证码登录，并支持通过邮件链接找回密码。</p>
    <AForm layout="vertical" :model="form" class="form">
      <AFormItem label="邮箱">
        <AInput v-model:value="form.email" placeholder="name@example.com" />
      </AFormItem>
      <AFormItem label="图形验证码">
        <div class="row">
          <AInput v-model:value="form.captcha_code" placeholder="发码前校验" />
          <img class="captcha" :src="captchaImage" alt="验证码" @click="loadCaptcha" />
        </div>
      </AFormItem>
      <AFormItem label="邮箱验证码">
        <div class="row">
          <AInput v-model:value="form.otp_code" placeholder="邮箱验证码" />
          <AButton :loading="sending" :disabled="cooldown > 0" @click="onSend">
            {{ cooldown > 0 ? `${cooldown}s` : '发送验证码' }}
          </AButton>
        </div>
      </AFormItem>
      <AButton type="primary" :loading="submitting" @click="onSubmit">确认绑定</AButton>
    </AForm>
  </ACard>
</template>

<style scoped lang="less">
.tip {
  margin: 0 0 16px;
  color: #64748b;
}
.form {
  max-width: 420px;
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
</style>
