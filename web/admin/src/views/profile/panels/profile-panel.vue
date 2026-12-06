<script setup lang="ts">
/**
 * 个人中心-基本资料：昵称走自助 profile；头像走独立 avatar/update。
 */
import { uploadMultipartFile } from '@/lib/file/upload'
import { message } from 'antdv-next'
import { computed, nextTick, onMounted, reactive, ref } from 'vue'

import { fetchProfileMe, updateProfile } from '@/api/system/profile'
import { updateUserAvatar, userAvatarUrl } from '@/api/system/user'
import AvatarCropper from '@/components/avatar-cropper/index.vue'
import { http } from '@/lib/http'
import { setUserInfo } from '@/lib/auth/token'
import { useUserStore } from '@/stores/user'

const userStore = useUserStore()

const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const cropOpen = ref(false)
const formRef = ref()
const avatarKey = ref('')

const formState = reactive({
  username: '',
  nickname: '',
  orgName: '',
  status: '',
  createdAt: '',
  updatedAt: '',
})

const avatarText = computed(() => (formState.nickname || formState.username || '用').slice(0, 1))
const avatarSrc = computed(() => {
  const uid = userStore.userInfo?.id
  if (!uid || !avatarKey.value) return ''
  return userAvatarUrl(uid, avatarKey.value)
})

async function loadData() {
  if (!userStore.userInfo?.id) return
  loading.value = true
  try {
    // 自助 /profile/me：不依赖用户管理 / org 树权限
    const detail = await fetchProfileMe()
    formState.username = detail?.username || ''
    formState.nickname = detail?.nickname || ''
    formState.status = detail?.status || ''
    formState.createdAt = detail?.created_at || ''
    formState.updatedAt = detail?.updated_at || ''
    formState.orgName = detail?.org_name || '-'
    avatarKey.value = detail?.avatar || userStore.userInfo?.avatar || ''
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载个人信息失败')
  } finally {
    loading.value = false
  }
}

async function onSave() {
  if (!userStore.userInfo?.id) return
  await formRef.value?.validate()
  saving.value = true
  try {
    const nickname = formState.nickname.trim()
    await updateProfile({ nickname })
    if (userStore.userInfo) {
      userStore.userInfo.nickname = nickname
      setUserInfo(userStore.userInfo)
    }
    message.success('已保存')
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    saving.value = false
  }
}

/**
 * 裁剪确认后：分片上传 → 独立头像更新 API → 刷新本地展示。
 */
async function onCropConfirm(blob: Blob) {
  const uid = userStore.userInfo?.id
  if (!uid) return
  uploading.value = true
  try {
    // 1. 上传到 sys_file，biz_type=avatar
    const done = await uploadMultipartFile({
      http,
      apiBase: '/api/v1',
      file: blob,
      originalName: 'avatar.jpg',
      contentType: 'image/jpeg',
      bizType: 'avatar',
      bizId: uid,
    })
    // 2. 独立接口落库 object_key
    await updateUserAvatar(done.object_key)
    avatarKey.value = done.object_key
    if (userStore.userInfo) {
      userStore.userInfo.avatar = done.object_key
      setUserInfo(userStore.userInfo)
    }
    // 等裁剪弹窗销毁后再 toast，避免被遮罩盖住像「静默成功」
    await nextTick()
    message.success('头像已更新')
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '头像上传失败')
  } finally {
    uploading.value = false
  }
}

onMounted(loadData)
</script>

<template>
  <ACard size="small" :bordered="false" class="panel-card" title="基本资料">
    <ASpin :spinning="loading || uploading">
      <div class="panel-scroll">
        <div class="profile-body">
          <AForm
            ref="formRef"
            :model="formState"
            :label-col="{ style: { width: '90px' } }"
            class="profile-form"
          >
            <AFormItem label="登录账号">
              <AInput v-model:value="formState.username" disabled />
            </AFormItem>
            <AFormItem label="所属组织">
              <AInput v-model:value="formState.orgName" disabled />
            </AFormItem>
            <AFormItem
              label="昵称"
              name="nickname"
              :rules="[{ required: true, message: '请输入昵称' }]"
            >
              <AInput
                v-model:value="formState.nickname"
                placeholder="请输入昵称"
                :maxlength="32"
                allow-clear
              />
            </AFormItem>
            <AFormItem label="注册时间">
              <AInput v-model:value="formState.createdAt" disabled />
            </AFormItem>
            <AFormItem label="最近更新">
              <AInput v-model:value="formState.updatedAt" disabled />
            </AFormItem>
            <AFormItem :wrapper-col="{ offset: 0 }" class="form-actions">
              <AButton type="primary" :loading="saving" @click="onSave">保存</AButton>
            </AFormItem>
          </AForm>

          <div class="profile-avatar">
            <AAvatar
              :size="88"
              :src="avatarSrc || undefined"
              style="background: #1677ff; font-size: 32px"
            >
              {{ avatarText }}
            </AAvatar>
            <AButton type="link" size="small" :loading="uploading" @click="cropOpen = true">
              更换头像
            </AButton>
          </div>
        </div>
      </div>
    </ASpin>
    <AvatarCropper v-model:open="cropOpen" @confirm="onCropConfirm" />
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

.panel-scroll {
  flex: 1;
  min-height: 0;
  overflow-x: hidden;
  overflow-y: auto;
}

.profile-body {
  display: flex;
  gap: 32px;
  align-items: flex-start;
}

.profile-form {
  flex: 1;
  max-width: 460px;
}

.form-actions {
  margin-bottom: 0;
}

.profile-avatar {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 8px;
  padding-top: 8px;
}
</style>
