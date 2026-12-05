<script setup lang="ts">
/**
 * KaTeX 公式：官方 Math 组件外包一层，块级公式可横向滚动。
 */
import { Math as KatexMath } from '@comark/plugin-katex/vue'
import { computed, useAttrs } from 'vue'

defineOptions({ inheritAttrs: false })

const props = defineProps<{
  content: string
  class?: string
}>()

const attrs = useAttrs()

const mathClass = computed(() =>
  [props.class, attrs.class as string | undefined].filter(Boolean).join(' '),
)
const isInline = computed(() => /\binline\b/.test(mathClass.value))
</script>

<template>
  <span
    v-if="isInline"
    class="chat-md-math-inline mx-0.5 inline-block max-w-full align-middle overflow-x-auto"
  >
    <KatexMath :content="content" :class="mathClass" />
  </span>
  <div
    v-else
    class="chat-md-math-display my-3 w-full max-w-full overflow-x-auto rounded-lg border border-border bg-muted/30 px-3 py-2"
  >
    <KatexMath :content="content" :class="mathClass" />
  </div>
</template>
