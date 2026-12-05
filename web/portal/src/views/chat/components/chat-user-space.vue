<script setup lang="ts">
/**
 * 对话侧栏底部用户条：AAvatar 失败回退首字，菜单用 shadcn Dropdown。
 */
import { EllipsisIcon } from '@lucide/vue'
import { message } from 'antdv-next'
import { computed } from 'vue'
import { useRouter } from 'vue-router'

import { profileAvatarUrl } from '@/api/profile'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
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
const avatarText = computed(() => displayName.value.slice(0, 1))

async function onLogout() {
  await userStore.logout(true)
  message.success('已退出登录')
  await vueRouter.replace('/login')
}
</script>

<template>
  <div
    class="group flex w-full items-center gap-2 rounded-lg px-2 py-1.5 transition-colors hover:bg-sidebar-accent"
  >
    <!-- AAvatar：图片失败自动回退到插槽首字，避免裂图 -->
    <AAvatar :size="32" :src="avatarSrc || undefined" style="background: #1677ff; flex-shrink: 0">
      {{ avatarText }}
    </AAvatar>
    <div class="min-w-0 flex-1 truncate text-sm font-medium">{{ displayName }}</div>
    <DropdownMenu>
      <DropdownMenuTrigger as-child>
        <Button
          variant="ghost"
          size="icon-sm"
          class="opacity-0 group-hover:opacity-100 data-[state=open]:opacity-100"
          aria-label="用户菜单"
        >
          <EllipsisIcon />
        </Button>
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" class="w-40">
        <DropdownMenuItem @click="vueRouter.push('/profile')">个人中心</DropdownMenuItem>
        <DropdownMenuItem @click="vueRouter.push({ path: '/profile', query: { tab: 'password' } })">
          修改密码
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem variant="destructive" @click="onLogout">退出登录</DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  </div>
</template>
