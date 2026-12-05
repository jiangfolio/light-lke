<script setup lang="ts">
/**
 * &lt;think&gt; 深度思考块：流式展开，结束后默认收起，可手动展开。
 */
import { BrainIcon } from '@lucide/vue'
import { ref, watch } from 'vue'

import {
  Trace,
  TraceCollapsible,
  TraceCollapsibleContent,
  TraceCollapsibleTrigger,
  TraceIcon,
  TraceTitle,
} from '@/components/ui/trace'

const props = defineProps<{
  streaming?: boolean
}>()

const open = ref(true)

watch(
  () => props.streaming,
  (s) => {
    open.value = Boolean(s)
  },
  { immediate: true },
)
</script>

<template>
  <Trace class="my-2">
    <TraceCollapsible v-model:open="open">
      <TraceCollapsibleTrigger class="flex w-full items-center gap-2 text-left text-sm text-muted-foreground">
        <TraceIcon>
          <BrainIcon class="size-4" />
        </TraceIcon>
        <TraceTitle>{{ streaming ? '深度思考中…' : '已完成思考' }}</TraceTitle>
      </TraceCollapsibleTrigger>
      <TraceCollapsibleContent class="mt-2 text-sm text-muted-foreground">
        <slot />
      </TraceCollapsibleContent>
    </TraceCollapsible>
  </Trace>
</template>
