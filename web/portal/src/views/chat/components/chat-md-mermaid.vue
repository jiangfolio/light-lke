<script setup lang="ts">
/**
 * Mermaid 图：官方 Beautiful Mermaid + shadcn CodeBlock 外壳，隔离对话排版避免裁切。
 */
import { Mermaid } from '@comark/plugin-beautiful-mermaid/vue'
import { computed } from 'vue'

import { CodeBlock, CodeBlockHeader, CodeBlockTitle } from '@/components/ui/code-block'

const props = withDefaults(
  defineProps<{
    content: string
    class?: string
    height?: string
    width?: string
  }>(),
  {
    height: 'auto',
    width: '100%',
  },
)

const diagramClass = computed(() =>
  ['chat-md-mermaid-svg max-w-full', props.class].filter(Boolean).join(' '),
)
</script>

<template>
  <CodeBlock class="my-2 bg-muted/40">
    <CodeBlockHeader>
      <CodeBlockTitle class="font-mono text-xs text-muted-foreground">mermaid</CodeBlockTitle>
    </CodeBlockHeader>
    <!-- 不用 CodeBlockContent(pre)，避免把 SVG 塞进 pre；重置断词以免破坏 SVG -->
    <div
      class="max-h-[min(36rem,70vh)] min-w-0 overflow-auto bg-background p-3 [overflow-wrap:normal] [word-break:normal]"
    >
      <Mermaid
        :content="content"
        :class="diagramClass"
        :height="height"
        :width="width"
      />
    </div>
  </CodeBlock>
</template>

<style scoped>
.chat-md-mermaid-svg :deep(svg) {
  display: block;
  max-width: none;
  height: auto;
  margin-inline: auto;
}
</style>
