<script setup lang="ts">
/**
 * AI 回复操作条：复制 / 重生成 / 反馈 / 知识库。
 */
import {
  CheckIcon,
  CopyIcon,
  DatabaseIcon,
  RefreshCcwIcon,
  ThumbsDownIcon,
  ThumbsUpIcon,
} from '@lucide/vue'
import { useClipboard } from '@vueuse/core'
import { computed } from 'vue'

import { Button } from '@/components/ui/button'
import { MessageFooter } from '@/components/ui/message'
import { Tooltip, TooltipContent, TooltipTrigger } from '@/components/ui/tooltip'

const props = defineProps<{
  content: string
  feedback?: 'like' | 'dislike' | 'default'
  /** 有检索引用时才展示知识库入口 */
  hasSources?: boolean
}>()

const emit = defineEmits<{
  regenerate: []
  feedback: [value: 'like' | 'dislike' | 'default']
  sources: []
}>()

const { copy, copied } = useClipboard({ copiedDuring: 2000, legacy: true })

const feedback = computed(() => props.feedback || 'default')

function toggleFeedback(value: 'like' | 'dislike') {
  emit('feedback', feedback.value === value ? 'default' : value)
}
</script>

<template>
  <MessageFooter class="mt-1 gap-0.5 px-0">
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
        <Button variant="ghost" size="icon-sm" aria-label="重新生成" @click="emit('regenerate')">
          <RefreshCcwIcon />
        </Button>
      </TooltipTrigger>
      <TooltipContent>重新生成</TooltipContent>
    </Tooltip>

    <Tooltip>
      <TooltipTrigger as-child>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="有用"
          :aria-pressed="feedback === 'like'"
          @click="toggleFeedback('like')"
        >
          <ThumbsUpIcon :class="feedback === 'like' ? 'fill-current' : undefined" />
        </Button>
      </TooltipTrigger>
      <TooltipContent>有用</TooltipContent>
    </Tooltip>

    <Tooltip>
      <TooltipTrigger as-child>
        <Button
          variant="ghost"
          size="icon-sm"
          aria-label="无用"
          :aria-pressed="feedback === 'dislike'"
          @click="toggleFeedback('dislike')"
        >
          <ThumbsDownIcon :class="feedback === 'dislike' ? 'fill-current' : undefined" />
        </Button>
      </TooltipTrigger>
      <TooltipContent>无用</TooltipContent>
    </Tooltip>

    <Tooltip v-if="hasSources">
      <TooltipTrigger as-child>
        <Button variant="ghost" size="icon-sm" aria-label="引用列表" @click="emit('sources')">
          <DatabaseIcon />
        </Button>
      </TooltipTrigger>
      <TooltipContent>引用列表</TooltipContent>
    </Tooltip>
  </MessageFooter>
</template>
