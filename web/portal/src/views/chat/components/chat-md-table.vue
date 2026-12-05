<script setup lang="ts">
/**
 * Markdown table → shadcn Table：外边框 + 横向滚动容器。
 */
import { Table } from '@/components/ui/table'
</script>

<template>
  <div class="my-3 max-w-full min-w-0 overflow-hidden rounded-lg border border-border">
    <Table class="my-0">
      <slot />
    </Table>
  </div>
</template>
