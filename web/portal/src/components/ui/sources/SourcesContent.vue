<script setup lang="ts">
import type { CollapsibleContentProps } from 'reka-ui'
import type { HTMLAttributes } from 'vue'
import { reactiveOmit } from '@vueuse/core'
import { cn } from 'cn'

import { Trace, TraceCollapsibleContent } from '@/components/ui/trace'

const props = defineProps<CollapsibleContentProps & { class?: HTMLAttributes['class'] }>()
const delegatedProps = reactiveOmit(props, 'class')
</script>

<template>
  <TraceCollapsibleContent data-slot="sources-content" v-bind="delegatedProps">
    <Trace :class="cn('gap-1.5', props.class)">
      <slot />
    </Trace>
  </TraceCollapsibleContent>
</template>
