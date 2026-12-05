<script setup lang="ts">
/**
 * 会话侧栏：新对话 + 分组列表 + 用户区（纯 shadcn）。
 * 删除必须按会话 id 闭包捕获，禁止依赖不稳定的循环索引。
 */
import { MessageCircleIcon, PanelLeftCloseIcon, PlusIcon, XIcon } from '@lucide/vue'

import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { ScrollArea } from '@/components/ui/scroll-area'

import ChatUserSpace from './chat-user-space.vue'

defineProps<{
  groups: [string, { key: string; label: string; group: string }[]][]
  activeKey: string
  isMobile?: boolean
}>()

const emit = defineEmits<{
  home: []
  close: []
  create: []
  select: [key: string]
  remove: [key: string]
}>()

/** 删除动作：用入参 id，避免菜单传送后闭包串台 */
function onDelete(sessionId: string) {
  const id = String(sessionId || '').trim()
  if (!id) return
  emit('remove', id)
}
</script>

<template>
  <div class="flex h-full w-full flex-col bg-sidebar text-sidebar-foreground">
    <div class="flex shrink-0 items-center justify-between gap-2 px-3 pt-5 pb-3">
      <Button variant="ghost" class="gap-2 px-2 font-semibold tracking-wide" @click="emit('home')">
        <MessageCircleIcon class="size-4" />
        LIGHT
      </Button>
      <Button
        variant="ghost"
        size="icon-sm"
        :aria-label="isMobile ? '关闭' : '收起侧栏'"
        @click="emit('close')"
      >
        <XIcon v-if="isMobile" class="size-4" />
        <PanelLeftCloseIcon v-else class="size-4" />
      </Button>
    </div>

    <div class="px-3 pb-2">
      <Button variant="outline" class="w-full justify-start gap-2" @click="emit('create')">
        <PlusIcon class="size-4" />
        新对话
      </Button>
    </div>

    <ScrollArea class="min-h-0 flex-1 px-2">
      <div class="flex flex-col gap-3 pb-3">
        <div v-for="[group, items] in groups" :key="group">
          <div class="px-2 py-1 text-xs font-medium text-muted-foreground">{{ group }}</div>
          <div class="flex flex-col gap-0.5">
            <div
              v-for="item in items"
              :key="item.key"
              class="group flex items-center gap-0.5 rounded-lg"
              :class="
                activeKey === item.key
                  ? 'bg-sidebar-accent text-sidebar-accent-foreground'
                  : 'hover:bg-sidebar-accent/70'
              "
            >
              <button
                type="button"
                class="min-w-0 flex-1 truncate px-2.5 py-2 text-left text-sm"
                @click="emit('select', item.key)"
              >
                {{ item.label }}
              </button>
              <!-- 每行独立菜单 + 显式 sessionId，避免 Teleport 后串 id -->
              <DropdownMenu :key="`menu-${item.key}`">
                <DropdownMenuTrigger as-child>
                  <Button
                    variant="ghost"
                    size="icon-xs"
                    class="mr-1 opacity-0 group-hover:opacity-100 data-[state=open]:opacity-100"
                    aria-label="会话菜单"
                    @click.stop
                  >
                    <span class="text-base leading-none">⋯</span>
                  </Button>
                </DropdownMenuTrigger>
                <DropdownMenuContent
                  align="end"
                  side="bottom"
                  :side-offset="4"
                  :collision-padding="12"
                  class="z-[80] min-w-28 !w-auto"
                >
                  <DropdownMenuItem variant="destructive" @select="onDelete(item.key)">
                    删除
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>
        </div>
      </div>
    </ScrollArea>

    <div class="shrink-0 border-t border-sidebar-border px-2 py-2">
      <ChatUserSpace />
    </div>
  </div>
</template>
