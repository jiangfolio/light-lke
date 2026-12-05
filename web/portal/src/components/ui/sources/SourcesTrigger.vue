<script setup lang="ts">
import type { CollapsibleTriggerProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { BookOpenIcon } from '@lucide/vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'

import {
  TraceCollapsibleTrigger,
  TraceIcon,
  TraceLine,
  TraceTitle,
} from '@/components/ui/trace'

const props = defineProps<
  CollapsibleTriggerProps & {
    count: number
    class?: HTMLAttributes['class']
  }
>()

const delegatedProps = reactiveOmit(props, 'class', 'count')
</script>

<template>
  <TraceCollapsibleTrigger
    data-slot="sources-trigger"
    v-bind="delegatedProps"
    :class="cn(props.class)"
  >
    <TraceLine>
      <TraceIcon>
        <BookOpenIcon />
      </TraceIcon>
      <TraceTitle>
        <slot>
          {{ count }} 个来源
        </slot>
      </TraceTitle>
    </TraceLine>
  </TraceCollapsibleTrigger>
</template>
