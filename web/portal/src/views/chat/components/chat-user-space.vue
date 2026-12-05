<script setup lang="ts">
/**
 * 对话侧栏底部用户条：灰底圆角、头像 / 名称 / 更多，独立于顶栏 HeaderUserSpace。
 */
import { EllipsisOutlined } from '@antdv-next/icons'
import { message } from 'antdv-next'
import { computed } from 'vue'
import { useRouter } from 'vue-router'

import { profileAvatarUrl } from '@/api/profile'
import { useUserStore } from '@/stores/user'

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
    void onLogout()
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
  <div class="chat-user-space">
    <ADropdown :menu="{ items: userMenuItems, onClick: onMenuClick }" placement="topLeft">
      <button type="button" class="chat-user-trigger" :title="displayName">
        <AAvatar
          class="chat-user-avatar"
          :size="28"
          :src="avatarSrc || undefined"
          style="background: #1677ff"
        >
          {{ displayName.slice(0, 1) }}
        </AAvatar>
        <span class="chat-user-name">{{ displayName }}</span>
        <EllipsisOutlined class="chat-user-more" />
      </button>
    </ADropdown>
  </div>
</template>

<style scoped lang="less">
.chat-user-space {
  width: 100%;
}

.chat-user-space :deep(.ant-dropdown-trigger) {
  width: 100%;
}

.chat-user-trigger {
  display: flex;
  align-items: center;
  gap: 10px;
  width: 100%;
  margin: 0;
  padding: 8px 12px;
  border: 0;
  border-radius: 6px;
  background: transparent;
  cursor: pointer;
  min-height: 44px;
  box-sizing: border-box;

  &:hover {
    background: var(--ant-color-fill-tertiary, #f2f3f5);
  }
}

.chat-user-avatar {
  flex-shrink: 0;
}

.chat-user-name {
  flex: 1;
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-align: start;
  font-size: 14px;
  line-height: 22px;
  color: rgba(0, 0, 0, 0.65);
}

.chat-user-more {
  flex-shrink: 0;
  font-size: 16px;
  color: rgba(0, 0, 0, 0.45);
}
</style>
