<script setup lang="ts">
/**
 * Markdown 代码块：映射到 shadcn CodeBlock（标题 / 复制 / 高亮内容）。
 * Shiki 已写入 slot 的 token span；原文用 __node + textContent 取回供复制。
 */
import type { ElementNode } from '@comark/vue'
import { textContent } from '@comark/vue/utils'
import { computed, useAttrs } from 'vue'

import {
  CodeBlock,
  CodeBlockActions,
  CodeBlockContent,
  CodeBlockCopyButton,
  CodeBlockHeader,
  CodeBlockTitle,
} from '@/components/ui/code-block'

defineOptions({ inheritAttrs: false })

const props = defineProps<{
  __node?: ElementNode
  language?: string
  filename?: string
  class?: string
  style?: string | Record<string, string>
}>()

const attrs = useAttrs()

const code = computed(() => (props.__node ? textContent(props.__node) : ''))
const label = computed(() => props.filename || props.language || 'text')

const contentClass = computed(() => {
  const parts = [props.class, attrs.class].filter(Boolean)
  return parts.length ? String(parts.join(' ')) : undefined
})
</script>

<template>
  <CodeBlock class="my-2 bg-muted/40">
    <CodeBlockHeader>
      <CodeBlockTitle class="font-mono text-xs capitalize text-muted-foreground">
        {{ label }}
      </CodeBlockTitle>
      <CodeBlockActions>
        <CodeBlockCopyButton :value="code" />
      </CodeBlockActions>
    </CodeBlockHeader>
    <!-- Shiki 高亮结果走默认 slot；容器背景交给 CodeBlock -->
    <CodeBlockContent
      :class="contentClass"
      :style="(props.style as any) || undefined"
      class="max-h-[32rem] bg-transparent text-[13px] [&_.shiki]:bg-transparent!"
    >
      <slot />
    </CodeBlockContent>
  </CodeBlock>
</template>
