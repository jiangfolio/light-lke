<script setup lang="ts">
/**
 * 用户消息操作条：复制 / 编辑（回填输入框）。
 */
import { CheckIcon, CopyIcon, PencilIcon } from '@lucide/vue'
import { useClipboard } from '@vueuse/core'

import { Button } from '@/components/ui/button'
import { MessageFooter } from '@/components/ui/message'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

defineProps<{
  content: string
}>()

const emit = defineEmits<{
  edit: []
}>()

const { copy, copied } = useClipboard({ copiedDuring: 2000, legacy: true })
</script>

<template>
  <MessageFooter class="mt-1 justify-end gap-0.5 px-0">
    <Tooltip>
      <TooltipTrigger as-child>
        <Button
          variant="ghost"
          size="icon-sm"
          :aria-label="copied ? '已复制' : '复制'"
          @click="copy(content || '')"
        >
          <CheckIcon v-if="copied" />
          <CopyIcon v-else />
        </Button>
      </TooltipTrigger>
      <TooltipContent>{{ copied ? '已复制' : '复制' }}</TooltipContent>
    </Tooltip>

    <Tooltip>
      <TooltipTrigger as-child>
        <Button variant="ghost" size="icon-sm" aria-label="编辑" @click="emit('edit')">
          <PencilIcon />
        </Button>
      </TooltipTrigger>
      <TooltipContent>编辑</TooltipContent>
    </Tooltip>
  </MessageFooter>
</template>
