<script setup lang="ts">
/**
 * 对话 Markdown：Comark 插件解析 + shadcn UI 呈现（代码 / 公式 / Mermaid）。
 * 引用不在正文角注，由下方 Sources（Trace）组件展示。
 */
import mermaid from '@comark/plugin-beautiful-mermaid'
import math from '@comark/plugin-katex'
import shiki from '@comark/plugin-shiki'
import { Markdown } from '@comark/vue'
import { computed, defineComponent, h } from 'vue'

import {
  TableBody,
  TableCaption,
  TableFooter,
  TableHeader,
  TableRow,
} from '@/components/ui/table'

import { stripCiteMarkers } from '../lib/cite-markers'
import ChatMdCode from './chat-md-code.vue'
import ChatMdMath from './chat-md-math.vue'
import ChatMdMermaid from './chat-md-mermaid.vue'
import ChatMdTable from './chat-md-table.vue'
import ChatMdTd from './chat-md-td.vue'
import ChatMdTh from './chat-md-th.vue'
import ChatMdThink from './chat-md-think.vue'

const props = defineProps<{
  content: string
  /** 是否仍有流式分片 */
  streaming?: boolean
}>()

const ThinkBridge = defineComponent({
  name: 'ChatMdThinkBridge',
  setup(_, { slots }) {
    return () => h(ChatMdThink, { streaming: Boolean(props.streaming) }, slots)
  },
})

const plugins = [
  shiki({ preStyles: true }),
  math({ brackets: true }),
  mermaid(),
]

const components = {
  pre: ChatMdCode,
  think: ThinkBridge,
  math: ChatMdMath,
  mermaid: ChatMdMermaid,
  // GFM 表格 → shadcn Table
  table: ChatMdTable,
  thead: TableHeader,
  tbody: TableBody,
  tfoot: TableFooter,
  tr: TableRow,
  th: ChatMdTh,
  td: ChatMdTd,
  caption: TableCaption,
}

const streaming = computed(() => Boolean(props.streaming))
const rendered = computed(() => stripCiteMarkers(props.content || ''))
</script>

<template>
  <div class="chat-markdown w-full max-w-full min-w-0 text-sm leading-relaxed break-words">
    <Suspense>
      <Markdown
        class="typeset [&_a]:text-primary [&_a]:underline-offset-2 hover:[&_a]:underline [&_p]:my-2 [&_ul]:my-2 [&_ol]:my-2 [&_li]:my-0.5 [&_blockquote]:border-l-2 [&_blockquote]:border-border [&_blockquote]:pl-3 [&_blockquote]:text-muted-foreground"
        :value="rendered"
        :components="components"
        :plugins="plugins"
        :streaming="streaming"
      />
      <template #fallback>
        <div class="whitespace-pre-wrap text-sm text-foreground/80">{{ rendered }}</div>
      </template>
    </Suspense>
  </div>
</template>

<style scoped>
:global(html.dark) .chat-markdown :deep(.shiki span) {
  color: var(--shiki-dark) !important;
  background-color: var(--shiki-dark-bg) !important;
  font-style: var(--shiki-dark-font-style) !important;
  font-weight: var(--shiki-dark-font-weight) !important;
  text-decoration: var(--shiki-dark-text-decoration) !important;
}
</style>
