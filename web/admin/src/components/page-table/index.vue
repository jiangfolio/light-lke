<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, useAttrs, watch } from 'vue'

import { tableScrollX, withEllipsisColumns } from '@/lib/ui/table'

/**
 * 内容卡片：工具栏（左操作/右工具）+ 表体滚动区 + 独立分页脚部。
 * 卡片高度由页面 flex 布局撑满剩余空间，不随内容变化；只有表体滚动。
 * 表格属性经 attrs 透传；列默认开启 ellipsis，scroll.x 按列宽求和。
 * 表头固定依赖 ant-table 的 scroll.y（中间层 overflow:hidden 会让 CSS sticky 失效）。
 */
defineOptions({ inheritAttrs: false })

const props = defineProps<{
  /** 总条数；传入即显示分页脚部，不传则不渲染分页器 */
  total?: number
  /** 当前页码，配合 v-model:current 使用 */
  current?: number
  /** 每页条数，配合 v-model:page-size 使用 */
  pageSize?: number
}>()

const emit = defineEmits<{
  'update:current': [value: number]
  'update:pageSize': [value: number]
  /** 页码或每页条数变化（含切换每页条数），页面在此重新拉取列表 */
  change: [current: number, pageSize: number]
}>()

const attrs = useAttrs()
const bodyRef = ref<HTMLElement>()
/** 表体可视高度，写入 ATable scroll.y 以固定表头 */
const bodyScrollY = ref<number>()

let resizeObserver: ResizeObserver | undefined

/**
 * 按表体容器高度计算 scroll.y：扣除表头高度，保证表体在卡片内滚动、表头固定。
 */
function measureScrollY() {
  // 1. 无容器或高度未撑开时清空，避免错误的 y 把表格压扁
  const el = bodyRef.value
  if (!el) {
    bodyScrollY.value = undefined
    return
  }
  const containerH = el.clientHeight
  if (containerH <= 0) {
    bodyScrollY.value = undefined
    return
  }
  // 2. 读取当前表头高度（有 scroll.y 时在 .ant-table-header，否则在 thead）
  const header =
    (el.querySelector('.ant-table-header') as HTMLElement | null) ||
    (el.querySelector('.ant-table-thead') as HTMLElement | null)
  const headerH = header?.getBoundingClientRect().height || 39
  // 3. 预留 2px 避免边框把纵向滚动条顶出容器
  const nextY = Math.floor(containerH - headerH - 2)
  bodyScrollY.value = nextY > 40 ? nextY : undefined
}

onMounted(() => {
  // 1. 首帧后量一次，等 flex 定高生效
  void nextTick(() => measureScrollY())
  // 2. 容器尺寸变化（侧栏折叠、窗口缩放）时重算 scroll.y
  if (typeof ResizeObserver !== 'undefined' && bodyRef.value) {
    resizeObserver = new ResizeObserver(() => {
      measureScrollY()
    })
    resizeObserver.observe(bodyRef.value)
  }
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = undefined
})

/* 数据变化后 DOM 可能重排，补测一次高度 */
watch(
  () => (attrs.dataSource as unknown[] | undefined)?.length,
  async () => {
    await nextTick()
    measureScrollY()
  },
)

/** 文本列默认 ellipsis；操作列 / 显式配置保持原样 */
const tableColumns = computed(() => withEllipsisColumns(((attrs.columns as any[]) ?? []) as any[]))

/**
 * 合并横向 scroll.x 与纵向 scroll.y：
 * max-content 会按内容撑开列宽导致省略失效，改为列宽求和；
 * y 由容器高度测量，页面未显式传入时使用测量值。
 */
const tableScroll = computed(() => {
  const scroll = { ...((attrs.scroll as Record<string, unknown> | undefined) ?? {}) }
  if (scroll.x == null || scroll.x === 'max-content') {
    scroll.x = tableScrollX(tableColumns.value)
  }
  if (scroll.y == null && bodyScrollY.value != null) {
    scroll.y = bodyScrollY.value
  }
  return scroll
})

/** 去掉已单独处理的 columns/scroll，避免覆盖 */
const tableBind = computed(() => {
  const rest: Record<string, unknown> = { ...attrs }
  delete rest.columns
  delete rest.scroll
  return rest
})

const currentPage = computed({
  get: () => props.current ?? 1,
  set: (value: number) => emit('update:current', value),
})
const currentPageSize = computed({
  get: () => props.pageSize ?? 10,
  set: (value: number) => emit('update:pageSize', value),
})

function onPageChange(page: number, size: number) {
  emit('change', page, size)
}

const showTotal = (t: number) => `共 ${t} 条`
</script>

<template>
  <ACard size="small" :bordered="false" class="page-table">
    <div v-if="$slots.toolbar || $slots.toolbarRight" class="page-table-toolbar">
      <div class="page-table-toolbar-left">
        <slot name="toolbar" />
      </div>
      <div class="page-table-toolbar-right">
        <slot name="toolbarRight" />
      </div>
    </div>

    <div ref="bodyRef" class="page-table-body">
      <ATable
        v-bind="tableBind"
        :columns="tableColumns"
        :scroll="tableScroll"
        :pagination="false"
        table-layout="fixed"
      >
        <template v-for="(_, name) in $slots" :key="name" #[name]="slotProps">
          <slot :name="name" v-bind="slotProps ?? {}" />
        </template>
      </ATable>
    </div>

    <div v-if="total !== undefined" class="page-table-footer">
      <APagination
        v-model:current="currentPage"
        v-model:page-size="currentPageSize"
        :total="total"
        size="small"
        show-size-changer
        :show-total="showTotal"
        @change="onPageChange"
        @show-size-change="onPageChange"
      />
    </div>
  </ACard>
</template>

<style scoped lang="less">
.page-table {
  display: flex;
  flex: 1;
  flex-direction: column;
  box-sizing: border-box;
  min-height: 0;
  /* 底边空隙改由布局 content padding / 页面 gap 承担，避免 margin 撑破定高 */
  margin-bottom: 0;

  :deep(.ant-card-body) {
    display: flex;
    flex: 1;
    flex-direction: column;
    box-sizing: border-box;
    min-height: 0;
    /* 底边内边距：分页与卡片底边有间隙 */
    padding: 12px 12px 20px;
  }

  /* 兜底省略；自定义 bodyCell 请包 EllipsisText */
  :deep(.ant-table-cell-ellipsis),
  :deep(.ant-table-cell-ellipsis .ant-table-cell-content) {
    overflow: hidden;
    white-space: nowrap;
    text-overflow: ellipsis;
    word-break: keep-all;
  }
}

.page-table-toolbar {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;

  .page-table-toolbar-left {
    display: flex;
    align-items: center;
    gap: 12px;
  }

  .page-table-toolbar-right {
    display: flex;
    align-items: center;
    gap: 8px;
  }
}

.page-table-body {
  flex: 1;
  min-height: 0;
  /* scroll.y 由表体内部滚动；外层 hidden 避免双滚动条 */
  overflow: hidden;

  :deep(.ant-table-cell-fix-left),
  :deep(.ant-table-cell-fix-right) {
    z-index: 2;
  }
}

.page-table-footer {
  display: flex;
  flex-shrink: 0;
  align-items: center;
  justify-content: flex-end;
  margin-top: 12px;
  padding-top: 12px;
  padding-bottom: 4px;
  border-top: 1px solid var(--ant-color-split, #f0f0f0);
}
</style>
