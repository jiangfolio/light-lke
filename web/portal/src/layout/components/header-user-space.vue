<script setup lang="ts">
import type { DropdownProps } from 'antdv-next'
import { message } from 'antdv-next'
import { computed } from 'vue'
import { useRouter } from 'vue-router'

import { profileAvatarUrl } from '@/api/profile'
import { useUserStore } from '@/stores/user'

withDefaults(
  defineProps<{
    /** 下拉菜单位置；侧栏底部建议 topLeft */
    placement?: DropdownProps['placement']
    /** 头像尺寸 */
    avatarSize?: number
    /** 窄屏仍显示用户名（对话侧栏） */
    alwaysShowName?: boolean
  }>(),
  {
    placement: 'bottomRight',
    avatarSize: 28,
    alwaysShowName: false,
  },
)

const vueRouter = useRouter()
const userStore = useUserStore()

const displayName = computed(
  () => userStore.userInfo?.nickname || userStore.userInfo?.username || '用户',
)
const avatarSrc = computed(() => {
  const u = userStore.userInfo
  if (!u?.id || !u.avatar) return ''
  return profileAvatarUrl(u.id, u.avatar)
})

async function onLogout() {
  await userStore.logout(true)
  message.success('已退出登录')
  await vueRouter.replace('/login')
}

function onMenuClick(info: { key: string | number }) {
  const key = String(info.key)
  if (key === 'logout') {
    onLogout()
    return
  }
  if (key === 'profile' || key === 'password') {
    vueRouter.push({ path: '/profile', query: key === 'password' ? { tab: 'password' } : {} })
  }
}

const userMenuItems = [
  { key: 'profile', label: '个人中心' },
  { key: 'password', label: '修改密码' },
  { type: 'divider' as const },
  { key: 'logout', label: '退出登录' },
]
</script>

<template>
  <ADropdown :menu="{ items: userMenuItems, onClick: onMenuClick }" :placement="placement">
    <button
      type="button"
      class="user-trigger"
      :class="{ 'always-name': alwaysShowName }"
      :title="displayName"
    >
      <AAvatar :size="avatarSize" :src="avatarSrc || undefined" style="background: #1677ff">
        {{ displayName.slice(0, 1) }}
      </AAvatar>
      <span class="user-name">{{ displayName }}</span>
    </button>
  </ADropdown>
</template>

<style scoped lang="less">
.user-trigger {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  padding: 4px 8px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
  min-height: 36px;
  flex-shrink: 0;
  max-width: 100%;

  &:hover {
    background: rgba(0, 0, 0, 0.04);
  }
}

.user-name {
  max-width: 140px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 14px;
  color: rgba(0, 0, 0, 0.85);
}

@media (max-width: 640px) {
  .user-trigger:not(.always-name) .user-name {
    display: none;
  }

  .user-trigger:not(.always-name) {
    padding: 4px;
  }
}
</style>
