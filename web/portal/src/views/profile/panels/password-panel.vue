<script setup lang="ts">
/**
 * 个人中心-修改密码：旧密 + 新密 + 确认，提交前经公钥 SM2 加密。
 * 策略提示取自 /config/public；改密成功后回登录页。
 */
import { message } from 'antdv-next'
import { computed, onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import { changePassword, fetchPublicKey } from '@/api/auth'
import { fetchPublicConfig } from '@/api/config'
import {
  DEFAULT_AUTH_PUBLIC_POLICY,
  formatPasswordPolicyHint,
  parseAuthPublicPolicy,
  validateNewPassword,
} from '@/lib/auth/policy'
import { encryptPassword } from '@/lib/auth/sm2'
import { useUserStore } from '@/stores/user'

const vueRouter = useRouter()
const userStore = useUserStore()

const submitting = ref(false)
const formRef = ref()

const formState = reactive({
  old_password: '',
  new_password: '',
  confirm_password: '',
})

const policy = reactive({ ...DEFAULT_AUTH_PUBLIC_POLICY })

const policyHint = computed(() => formatPasswordPolicyHint(policy))

async function loadPolicy() {
  try {
    const data = await fetchPublicConfig()
    const items = data?.items ?? data?.Items ?? []
    Object.assign(policy, parseAuthPublicPolicy(items))
  } catch {
    // 策略拉取失败不阻断改密
  }
}

async function onSubmit() {
  await formRef.value?.validate()
  submitting.value = true
  try {
    const { public_key } = await fetchPublicKey()
    await changePassword({
      old_password: encryptPassword(formState.old_password, public_key),
      new_password: encryptPassword(formState.new_password, public_key),
    })
    message.success('密码已修改，请重新登录')
    await userStore.logout(false)
    await vueRouter.replace('/login')
  } finally {
    submitting.value = false
  }
}

const rules = computed(() => ({
  old_password: [{ required: true, message: '请输入原密码' }],
  new_password: [
    {
      validator: (_rule: unknown, value: string) => {
        if (!value) return Promise.reject('请输入新密码')
        const err = validateNewPassword(value, policy)
        if (err) return Promise.reject(err)
        if (value === formState.old_password) {
          return Promise.reject('新密码不能与原密码相同')
        }
        return Promise.resolve()
      },
    },
  ],
  confirm_password: [
    { required: true, message: '请确认新密码' },
    {
      validator: (_rule: unknown, value: string) => {
        if (value !== formState.new_password) {
          return Promise.reject('两次输入的密码不一致')
        }
        return Promise.resolve()
      },
    },
  ],
}))

onMounted(loadPolicy)
</script>

<template>
  <ACard size="small" :bordered="false" class="panel-card" title="修改密码">
    <div class="panel-scroll">
      <AForm
        ref="formRef"
        :model="formState"
        :rules="rules"
        :label-col="{ style: { width: '90px' } }"
        class="password-form"
        @finish="onSubmit"
      >
        <AFormItem label="原密码" name="old_password">
          <AInputPassword v-model:value="formState.old_password" autocomplete="current-password" />
        </AFormItem>
        <AFormItem label="新密码" name="new_password">
          <AInputPassword v-model:value="formState.new_password" autocomplete="new-password" />
          <div class="hint">{{ policyHint }}</div>
        </AFormItem>
        <AFormItem label="确认新密码" name="confirm_password">
          <AInputPassword v-model:value="formState.confirm_password" autocomplete="new-password" />
        </AFormItem>
        <AButton type="primary" html-type="submit" block :loading="submitting"> 保存 </AButton>
      </AForm>
    </div>
  </ACard>
</template>

<style scoped lang="less">
.panel-card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;

  :deep(.ant-card-body) {
    display: flex;
    flex: 1;
    flex-direction: column;
    min-height: 0;
    padding: 12px;
  }
}

/* 内容超出时仅本区域滚动，侧边栏保持不动 */
.panel-scroll {
  flex: 1;
  min-height: 0;
  overflow-x: hidden;
  overflow-y: auto;
}

.password-form {
  width: 100%;
  max-width: 420px;
}

.hint {
  margin-top: 4px;
  font-size: 12px;
  line-height: 1.5;
  color: #999;
}

@media (max-width: 640px) {
  .password-form {
    max-width: none;
  }
}
</style>
