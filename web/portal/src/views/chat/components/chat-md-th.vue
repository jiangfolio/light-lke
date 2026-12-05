<script setup lang="ts">
/**
 * Markdown th：允许长文换行，避免 nowrap 把列撑飞。
 */
import { TableHead } from '@/components/ui/table'
import { useAttrs } from 'vue'

defineOptions({ inheritAttrs: false })
const attrs = useAttrs()
</script>

<template>
  <TableHead
    v-bind="attrs"
    class="h-auto min-w-[4.5rem] whitespace-normal break-words bg-muted/40 px-3 py-2 align-top"
  >
    <slot />
  </TableHead>
</template>
