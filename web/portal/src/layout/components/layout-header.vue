<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import { useUserStore } from '@/stores/user'

import HeaderUserSpace from './header-user-space.vue'

const router = useRouter()
const userStore = useUserStore()

const navOpen = ref(false)

const navItems = [
  { path: '/home', label: '首页' },
  { path: '/chat', label: '对话' },
  { path: '/product', label: '产品' },
  { path: '/solution', label: '解决方案' },
  { path: '/docs', label: '文档' },
  { path: '/about', label: '关于我们' },
]

const activePath = computed(() => {
  const path = router.currentRoute.value.path
  if (path.startsWith('/home') || path === '/') return '/home'
  return path
})

const isLogin = computed(() => userStore.isLogin)

/**
 * 关闭抽屉并跳转目标页。
 */
function go(path: string) {
  // 1. 先关抽屉，避免跳转后仍遮挡
  navOpen.value = false
  // 2. 路由跳转
  router.push(path)
}

function goHome() {
  go('/home')
}

// 路由变化时收起移动端抽屉（走 currentRoute，避免 setup 早期 route 未就绪）
watch(
  () => router.currentRoute.value.fullPath,
  () => {
    navOpen.value = false
  },
)
</script>

<template>
  <header class="portal-header">
    <button type="button" class="brand" @click="goHome">LIGHT</button>

    <nav class="header-nav desktop-nav" aria-label="主导航">
      <button
        v-for="item in navItems"
        :key="item.path"
        type="button"
        class="nav-item"
        :class="{ active: activePath === item.path }"
        @click="go(item.path)"
      >
        {{ item.label }}
      </button>
    </nav>

    <div class="header-right">
      <button
        type="button"
        class="menu-btn"
        aria-label="打开导航菜单"
        :aria-expanded="navOpen"
        @click="navOpen = true"
      >
        <IconParkHamburgerButton size="20" />
      </button>
      <template v-if="isLogin">
        <HeaderUserSpace />
      </template>
      <template v-else>
        <AButton type="link" @click="go('/login')">登录</AButton>
        <AButton type="primary" @click="go('/register')">注册</AButton>
      </template>
    </div>
  </header>

  <ADrawer
    v-model:open="navOpen"
    placement="right"
    :size="280"
    :title="'导航'"
    class="portal-nav-drawer"
    :styles="{ body: { padding: '8px 12px' } }"
  >
    <nav class="drawer-nav" aria-label="主导航">
      <button
        v-for="item in navItems"
        :key="item.path"
        type="button"
        class="drawer-nav-item"
        :class="{ active: activePath === item.path }"
        @click="go(item.path)"
      >
        {{ item.label }}
      </button>
      <template v-if="!isLogin">
        <button type="button" class="drawer-nav-item" @click="go('/login')">登录</button>
        <button type="button" class="drawer-nav-item" @click="go('/register')">注册</button>
      </template>
    </nav>
  </ADrawer>
</template>

<style scoped lang="less">
.portal-header {
  display: flex;
  height: 56px;
  align-items: center;
  gap: 12px;
  padding: 0 20px;
  padding-top: env(safe-area-inset-top, 0);
  padding-left: max(12px, env(safe-area-inset-left, 0px));
  padding-right: max(12px, env(safe-area-inset-right, 0px));
  background: #fff;
  box-shadow: var(--app-card-shadow);
  flex-shrink: 0;
  position: sticky;
  top: 0;
  z-index: 100;
}

.brand {
  margin: 0;
  padding: 0;
  border: 0;
  background: transparent;
  font-size: 16px;
  font-weight: 600;
  color: #1e293b;
  cursor: pointer;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  max-width: 200px;
  text-align: left;
  flex-shrink: 1;
  min-width: 0;
}

.header-nav {
  display: flex;
  align-items: center;
  gap: 4px;
  flex: 1;
  min-width: 0;
}

.nav-item {
  border: 0;
  background: transparent;
  padding: 6px 12px;
  font-size: 14px;
  color: rgba(0, 0, 0, 0.65);
  cursor: pointer;
  line-height: 22px;
  border-radius: 0;

  &:hover {
    color: #1677ff;
  }

  &.active {
    color: #1677ff;
    font-weight: 500;
  }
}

.header-right {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-left: auto;
  flex-shrink: 0;
}

.menu-btn {
  display: none;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  margin: 0;
  padding: 0;
  border: 0;
  border-radius: 6px;
  background: transparent;
  color: rgba(0, 0, 0, 0.75);
  cursor: pointer;

  &:hover {
    background: rgba(0, 0, 0, 0.04);
    color: #1677ff;
  }
}

.drawer-nav {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.drawer-nav-item {
  display: block;
  width: 100%;
  border: 0;
  background: transparent;
  padding: 12px 14px;
  border-radius: 8px;
  font-size: 15px;
  color: rgba(0, 0, 0, 0.75);
  cursor: pointer;
  text-align: left;
  line-height: 22px;
  min-height: 44px;

  &:hover {
    color: #1677ff;
    background: rgba(22, 119, 255, 0.06);
  }

  &.active {
    color: #1677ff;
    font-weight: 500;
    background: rgba(22, 119, 255, 0.08);
  }
}

@media (max-width: 640px) {
  .portal-header {
    height: calc(56px + env(safe-area-inset-top, 0px));
    padding-top: env(safe-area-inset-top, 0);
    padding-bottom: 0;
    padding-left: max(16px, env(safe-area-inset-left, 0px));
    padding-right: max(16px, env(safe-area-inset-right, 0px));
  }

  .brand {
    font-size: 15px;
    max-width: calc(100vw - 120px);
  }

  .desktop-nav {
    display: none;
  }

  .menu-btn {
    display: inline-flex;
  }
}
</style>
