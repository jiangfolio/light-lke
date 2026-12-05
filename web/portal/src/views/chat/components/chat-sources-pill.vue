<script setup lang="ts">
/**
 * 回答下方来源：shadcn Sources（Trace）折叠列表，无正文角注。
 */
import { computed } from 'vue'

import type { ChatCitation } from '@/api/chat'
import {
  Source,
  Sources,
  SourcesContent,
  SourcesTrigger,
} from '@/components/ui/sources'
import { TraceCollapsible } from '@/components/ui/trace'

/** 摘要最多字符（按 rune） */
const SNIPPET_MAX = 120

const props = defineProps<{
  items: ChatCitation[]
  open?: boolean
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
}>()

const count = computed(() => props.items?.length || 0)
const expanded = computed({
  get: () => Boolean(props.open),
  set: (v: boolean) => emit('update:open', v),
})

function scopeLabel(scope?: string) {
  return scope === 'session' ? '本会话附件' : '知识库'
}

function refNum(c: ChatCitation, i: number) {
  const raw = String(c.ref || '').replace(/[\[\]]/g, '')
  if (/^\d+$/.test(raw)) return raw
  return String(i + 1)
}

function titleOf(c: ChatCitation) {
  if (c.scope === 'session') return c.file_name || '会话附件'
  if (c.kb_name && c.file_name) return `${c.kb_name} · ${c.file_name}`
  return c.file_name || c.kb_name || '未知来源'
}

function snippetPreview(raw?: string) {
  const text = String(raw || '')
    .replace(/\s+/g, ' ')
    .trim()
  if (!text) return ''
  const runes = Array.from(text)
  if (runes.length <= SNIPPET_MAX) return text
  return runes.slice(0, SNIPPET_MAX).join('') + '…'
}
</script>

<template>
  <Sources v-if="count > 0">
    <TraceCollapsible v-model:open="expanded">
      <SourcesTrigger :count="count" />
      <SourcesContent>
        <Source
          v-for="(c, i) in items"
          :key="c.id || i"
          :title="titleOf(c)"
          :description="snippetPreview(c.snippet)"
        >
          <template #badge>{{ scopeLabel(c.scope) }} · {{ refNum(c, i) }}</template>
        </Source>
      </SourcesContent>
    </TraceCollapsible>
  </Sources>
</template>
