<script setup lang="ts">
/**
 * Markdown td：长中文/标签串换行，保持列对齐可读。
 */
import { TableCell } from '@/components/ui/table'
import { useAttrs } from 'vue'

defineOptions({ inheritAttrs: false })
const attrs = useAttrs()
</script>

<template>
  <TableCell
    v-bind="attrs"
    class="max-w-[22rem] whitespace-normal break-words px-3 py-2 align-top"
  >
    <slot />
  </TableCell>
</template>
