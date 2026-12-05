<script setup lang="ts">
/**
 * shadcn AI Sources：回答下方「N 个来源」可折叠列表（基于 Trace）。
 */
import type { HTMLAttributes } from 'vue'
import { cn } from 'cn'

import { Trace } from '@/components/ui/trace'

const props = defineProps<{
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <Trace data-slot="sources" :class="cn('mt-2', props.class)">
    <slot />
  </Trace>
</template>
