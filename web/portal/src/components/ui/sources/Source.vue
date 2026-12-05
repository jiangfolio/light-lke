<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { FileTextIcon } from '@lucide/vue'
import { cn } from 'cn'

import { TraceIcon, TraceLine, TraceTitle } from '@/components/ui/trace'

const props = defineProps<{
  title: string
  description?: string
  class?: HTMLAttributes['class']
}>()
</script>

<template>
  <div data-slot="source" :class="cn('w-full min-w-0', props.class)">
    <TraceLine class="w-full max-w-full items-start">
      <TraceIcon class="mt-0.5">
        <slot name="icon">
          <FileTextIcon />
        </slot>
      </TraceIcon>
      <div class="flex min-w-0 flex-1 flex-col gap-0.5">
        <TraceTitle class="text-foreground/90">{{ title }}</TraceTitle>
        <p
          v-if="description"
          class="line-clamp-2 text-xs leading-relaxed text-muted-foreground"
        >
          {{ description }}
        </p>
      </div>
      <span v-if="$slots.badge" class="ml-auto shrink-0 text-xs text-muted-foreground">
        <slot name="badge" />
      </span>
    </TraceLine>
  </div>
</template>
