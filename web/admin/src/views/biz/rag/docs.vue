<script setup lang="ts">
/**
 * 库内文档：上传 → 索引；文档详情与向量分块分开展示。
 */
import { message, Modal } from 'antdv-next'
import { computed, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'

import {
  createBizRagDoc,
  deleteBizRagDoc,
  getBizRagDocDetail,
  getBizRagKbDetail,
  pageBizRagDoc,
  reindexBizRagDoc,
  updateBizRagDoc,
} from '@/api/biz/rag'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import { getToken } from '@/lib/auth-token'
import { http } from '@/lib/http'
import { withEllipsisColumns } from '@/lib/table'
import { uploadMultipartFile } from '@light/shared/file-upload'

defineOptions({ name: 'BizRagDocs' })

const route = useRoute()
const router = useRouter()
const kbId = computed(() => String(route.query.kb_id || ''))
const kbName = ref('')

const statusOptions = [
  { label: '启用', value: '1' },
  { label: '停用', value: '0' },
]
const indexOptions = [
  { label: '待处理', value: '0' },
  { label: '成功', value: '1' },
  { label: '失败', value: '2' },
]

const defaultQuery = {
  title: '',
  status: undefined as string | undefined,
  index_status: undefined as string | undefined,
}
const queryForm = reactive({ ...defaultQuery })

const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)
const uploading = ref(false)
/** 批量上传进度文案，如 2/5 */
const uploadProgress = ref('')
const reindexingId = ref('')
const fileInputRef = ref<HTMLInputElement | null>(null)
/** 单次最多选多少个文件，避免一次打爆存储/索引 */
const MAX_BATCH_FILES = 20
const ALLOWED_UPLOAD_EXT = new Set([
  'txt',
  'md',
  'pdf',
  'jpg',
  'jpeg',
  'png',
  'gif',
  'webp',
  'bmp',
])
const detailOpen = ref(false)
const detailLoading = ref(false)
const detailRow = ref<any>(null)

const chunksOpen = ref(false)
const chunksLoading = ref(false)
const chunksRow = ref<any>(null)
const detailChunks = ref<Array<{ id: string; index: string; content: string }>>([])
const chunkPage = ref(1)
const chunkPageSize = 5
const expandedChunkIds = ref<Record<string, boolean>>({})
/** 超过该字符数才显示展开（按 rune，避免短块也出按钮） */
const CHUNK_EXPAND_MIN = 90

const pagedChunks = computed(() => {
  const start = (chunkPage.value - 1) * chunkPageSize
  return detailChunks.value.slice(start, start + chunkPageSize).map((c) => {
    const text = normalizeChunkText(c.content)
    const expanded = Boolean(expandedChunkIds.value[c.id])
    const expandable = Array.from(text).length > CHUNK_EXPAND_MIN
    return { ...c, text, expanded, expandable }
  })
})

/**
 * 展示用：把 PDF「碎行/一字一行」拼成横排，再折叠空白。
 * 短行（≤8 字）占比高时整段拼接，避免竖排刷屏。
 */
function normalizeChunkText(raw: string) {
  const lines = String(raw || '')
    .replace(/\r\n/g, '\n')
    .replace(/\r/g, '\n')
    .split('\n')
    .map((l) => l.trim())
    .filter(Boolean)
  if (!lines.length) return ''

  let short = 0
  for (const t of lines) {
    if (Array.from(t).length <= 8) short++
  }
  const joinBroken = lines.length >= 5 && short / lines.length >= 0.45
  if (joinBroken) {
    return lines.join('').replace(/\s+/g, ' ').trim()
  }
  return lines.join('\n').replace(/[ \t]+/g, ' ').trim()
}

function toggleChunkExpand(id: string) {
  expandedChunkIds.value = {
    ...expandedChunkIds.value,
    [id]: !expandedChunkIds.value[id],
  }
}

function onChunkPageChange(page: number) {
  chunkPage.value = page
  expandedChunkIds.value = {}
}

const columns = withEllipsisColumns([
  { title: '标题', dataIndex: 'title', width: 200 },
  { title: '文件名', dataIndex: 'file_name', width: 180 },
  { title: '状态', dataIndex: 'status', width: 80 },
  { title: '索引', dataIndex: 'index_status', width: 90 },
  { title: '分块', dataIndex: 'chunk_count', width: 70 },
  { title: '错误', dataIndex: 'index_error', width: 220 },
  { title: '更新时间', dataIndex: 'updated_at', width: 170 },
  { title: '操作', dataIndex: 'action', width: 340, fixed: 'right' as const },
])

const statusLabel = computed(() => Object.fromEntries(statusOptions.map((o) => [o.value, o.label])))
const indexLabel = computed(() => Object.fromEntries(indexOptions.map((o) => [o.value, o.label])))

async function loadKbMeta() {
  if (!kbId.value) return
  try {
    const kb = await getBizRagKbDetail(kbId.value)
    kbName.value = kb?.name || ''
  } catch {
    kbName.value = ''
  }
}

async function loadData() {
  if (!kbId.value) {
    message.error('缺少知识库 ID')
    return
  }
  tableLoading.value = true
  try {
    const resp = await pageBizRagDoc({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      kb_id: kbId.value,
      title: queryForm.title || undefined,
      status: queryForm.status || undefined,
      index_status: queryForm.index_status || undefined,
    })
    tableData.value = resp.items ?? []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    message.error((e as { message?: string })?.message || '加载失败')
  } finally {
    tableLoading.value = false
  }
}

async function bootstrap() {
  await loadKbMeta()
  await loadData()
}

usePageReload(bootstrap)

function onSearch() {
  pageNum.value = 1
  loadData()
}

function onReset() {
  Object.assign(queryForm, defaultQuery)
  onSearch()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

function onPickFile() {
  if (uploading.value) return
  fileInputRef.value?.click()
}

function fileExt(name: string): string {
  const i = name.lastIndexOf('.')
  if (i < 0 || i === name.length - 1) return ''
  return name.slice(i + 1).toLowerCase()
}

/**
 * 上传单个文件并创建知识库文档。
 */
async function uploadOneDoc(file: File) {
  // 1. 分片上传到对象存储
  const done = await uploadMultipartFile({
    http,
    apiBase: '/api/v1',
    file,
    originalName: file.name,
    contentType: file.type || 'application/octet-stream',
    bizType: 'knowledge',
    bizId: kbId.value || undefined,
    authToken: getToken() || undefined,
  })
  const fileId = String(done.id || '')
  if (!fileId) throw new Error('上传未返回文件 ID')
  // 2. 落库文档并触发索引
  const title = file.name.replace(/\.[^.]+$/, '') || file.name
  await createBizRagDoc({ kb_id: kbId.value, title, file_id: fileId })
}

/**
 * 多文件批量上传：逐个上传+建档，汇总成功/失败。
 */
async function onFileChange(ev: Event) {
  const input = ev.target as HTMLInputElement
  const picked = Array.from(input.files || [])
  input.value = ''
  if (!picked.length) return
  if (!kbId.value) {
    message.error('缺少知识库 ID')
    return
  }

  // 1. 校验扩展名与数量上限
  const rejected: string[] = []
  const files: File[] = []
  for (const f of picked) {
    const ext = fileExt(f.name)
    if (!ext || !ALLOWED_UPLOAD_EXT.has(ext)) {
      rejected.push(f.name)
      continue
    }
    files.push(f)
  }
  if (rejected.length) {
    message.warning(`已跳过不支持的类型：${rejected.slice(0, 3).join('、')}${rejected.length > 3 ? '…' : ''}`)
  }
  if (!files.length) {
    message.error('没有可上传的文件（支持 txt/md/pdf/图片）')
    return
  }
  const batch = files.slice(0, MAX_BATCH_FILES)
  if (files.length > MAX_BATCH_FILES) {
    message.warning(`单次最多 ${MAX_BATCH_FILES} 个，已截取前 ${MAX_BATCH_FILES} 个`)
  }

  // 2. 顺序上传，避免并发打满存储与索引
  uploading.value = true
  uploadProgress.value = `0/${batch.length}`
  let ok = 0
  const failed: string[] = []
  try {
    for (let i = 0; i < batch.length; i++) {
      const file = batch[i]
      uploadProgress.value = `${i + 1}/${batch.length}`
      try {
        await uploadOneDoc(file)
        ok++
      } catch (e: unknown) {
        const reason = (e as { message?: string })?.message || '失败'
        failed.push(`${file.name}（${reason}）`)
      }
    }
    await loadData()
    if (failed.length === 0) {
      message.success(ok === 1 ? '已上传并创建知识库文档' : `已批量上传 ${ok} 个文档`)
    } else if (ok === 0) {
      message.error(`全部失败：${failed[0]}`)
    } else {
      message.warning(`成功 ${ok} 个，失败 ${failed.length} 个：${failed[0]}${failed.length > 1 ? '…' : ''}`)
    }
  } finally {
    uploading.value = false
    uploadProgress.value = ''
  }
}

function onToggleStatus(row: any) {
  const next = String(row.status) === '1' ? '0' : '1'
  Modal.confirm({
    title: next === '1' ? '启用文档？' : '停用文档？',
    content: next === '0' ? '停用后将清除向量，对话不再召回。' : '启用后请点击「重建索引」。',
    onOk: async () => {
      await updateBizRagDoc({ id: row.id, status: next })
      message.success('已更新')
      await loadData()
    },
  })
}

/** 仅文档元信息，不含向量分块 */
async function openDetail(row: any) {
  detailOpen.value = true
  detailRow.value = row
  detailLoading.value = true
  try {
    const resp = await getBizRagDocDetail(row.id)
    detailRow.value = resp?.doc || row
  } catch (e: unknown) {
    message.error((e as { message?: string })?.message || '加载详情失败')
  } finally {
    detailLoading.value = false
  }
}

/** 单独查看向量分块 */
async function openChunks(row: any) {
  chunksOpen.value = true
  chunksRow.value = row
  detailChunks.value = []
  chunkPage.value = 1
  expandedChunkIds.value = {}
  chunksLoading.value = true
  try {
    const resp = await getBizRagDocDetail(row.id)
    chunksRow.value = resp?.doc || row
    detailChunks.value = resp?.chunks ?? []
  } catch (e: unknown) {
    message.error((e as { message?: string })?.message || '加载分块失败')
  } finally {
    chunksLoading.value = false
  }
}

function onReindex(row: any) {
  Modal.confirm({
    title: '重建索引？',
    content: '将重新抽取文本并写入向量库，大文件可能需要几十秒。',
    onOk: async () => {
      reindexingId.value = String(row.id)
      try {
        await reindexBizRagDoc(row.id)
        message.success('索引完成')
        await loadData()
      } catch (e: unknown) {
        message.error((e as { message?: string })?.message || '索引失败')
        await loadData()
        throw e
      } finally {
        reindexingId.value = ''
      }
    },
  })
}

function onDelete(row: any) {
  Modal.confirm({
    title: '删除知识库文档？',
    content: '将删除文档记录与向量，不会删除对象存储文件。',
    okType: 'danger',
    onOk: async () => {
      await deleteBizRagDoc(row.id)
      message.success('已删除')
      await loadData()
    },
  })
}
</script>

<template>
  <div class="page-wrap">
    <PageSearch :model="queryForm" :default-model="defaultQuery" @search="onSearch" @reset="onReset">
      <AFormItem>
        <ASpace :size="4">
          <AButton type="link" @click="router.push({ name: 'BizRag' })">← 返回知识库</AButton>
          <span v-if="kbName" class="kb-name">{{ kbName }}</span>
        </ASpace>
      </AFormItem>
      <AFormItem label="标题" name="title">
        <AInput v-model:value="queryForm.title" allow-clear placeholder="标题" />
      </AFormItem>
      <AFormItem label="状态" name="status">
        <ASelect
          v-model:value="queryForm.status"
          allow-clear
          :options="statusOptions"
          placeholder="全部"
          style="width: 120px"
        />
      </AFormItem>
      <AFormItem label="索引" name="index_status">
        <ASelect
          v-model:value="queryForm.index_status"
          allow-clear
          :options="indexOptions"
          placeholder="全部"
          style="width: 120px"
        />
      </AFormItem>
    </PageSearch>

    <PageTable
      v-model:current="pageNum"
      v-model:page-size="pageSize"
      :total="total"
      :columns="columns"
      :data-source="tableData"
      :loading="tableLoading || uploading || Boolean(reindexingId)"
      row-key="id"
      size="small"
      bordered
      :scroll="{ x: 'max-content' }"
      @change="onPageChange"
    >
      <template #toolbar>
        <AButton
          v-privilege="'biz:rag:create'"
          type="primary"
          :loading="uploading"
          @click="onPickFile"
        >
          {{ uploading && uploadProgress ? `上传中 ${uploadProgress}` : '上传文档' }}
        </AButton>
        <input
          ref="fileInputRef"
          type="file"
          multiple
          accept=".txt,.md,.pdf,.jpg,.jpeg,.png,.gif,.webp,.bmp,text/plain,text/markdown,application/pdf,image/*"
          class="hidden-input"
          @change="onFileChange"
        />

      </template>
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'title'">
          <EllipsisText :text="record.title" />
        </template>
        <template v-else-if="column.dataIndex === 'file_name'">
          <EllipsisText :text="record.file_name" />
        </template>
        <template v-else-if="column.dataIndex === 'status'">
          {{ statusLabel[record.status] || record.status }}
        </template>
        <template v-else-if="column.dataIndex === 'index_status'">
          {{ indexLabel[record.index_status] || record.index_status }}
        </template>
        <template v-else-if="column.dataIndex === 'chunk_count'">
          <a v-privilege="'biz:rag:detail'" @click="openChunks(record)">
            {{ record.chunk_count ?? 0 }}
          </a>
        </template>
        <template v-else-if="column.dataIndex === 'index_error'">
          <a
            v-if="record.index_error"
            class="error-link"
            @click="openDetail(record)"
          >
            <EllipsisText :text="record.index_error" />
          </a>
          <span v-else>-</span>
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <ASpace>
            <AButton
              v-privilege="'biz:rag:detail'"
              type="link"
              size="small"
              @click="openDetail(record)"
            >
              详情
            </AButton>
            <AButton
              v-privilege="'biz:rag:detail'"
              type="link"
              size="small"
              @click="openChunks(record)"
            >
              分块
            </AButton>
            <AButton
              v-privilege="'biz:rag:update'"
              type="link"
              size="small"
              @click="onToggleStatus(record)"
            >
              {{ String(record.status) === '1' ? '停用' : '启用' }}
            </AButton>
            <AButton
              v-privilege="'biz:rag:reindex'"
              type="link"
              size="small"
              :loading="reindexingId === String(record.id)"
              @click="onReindex(record)"
            >
              重建索引
            </AButton>
            <AButton
              v-privilege="'biz:rag:delete'"
              type="link"
              size="small"
              danger
              @click="onDelete(record)"
            >
              删除
            </AButton>
          </ASpace>
        </template>
      </template>
    </PageTable>

    <AModal
      v-model:open="detailOpen"
      title="文档详情"
      :footer="null"
      destroy-on-close
      width="560px"
    >
      <ASpin :spinning="detailLoading">
        <ADescriptions v-if="detailRow" :column="1" size="small" bordered>
          <ADescriptionsItem label="标题">{{ detailRow.title }}</ADescriptionsItem>
          <ADescriptionsItem label="文件">{{ detailRow.file_name || '-' }}</ADescriptionsItem>
          <ADescriptionsItem label="文件 ID">{{ detailRow.file_id }}</ADescriptionsItem>
          <ADescriptionsItem label="状态">
            {{ statusLabel[detailRow.status] || detailRow.status }}
          </ADescriptionsItem>
          <ADescriptionsItem label="索引状态">
            {{ indexLabel[detailRow.index_status] || detailRow.index_status }}
          </ADescriptionsItem>
          <ADescriptionsItem label="分块数">{{ detailRow.chunk_count ?? 0 }}</ADescriptionsItem>
          <ADescriptionsItem label="更新时间">{{ detailRow.updated_at }}</ADescriptionsItem>
          <ADescriptionsItem label="索引错误">
            <pre class="error-pre">{{ detailRow.index_error || '无' }}</pre>
          </ADescriptionsItem>
        </ADescriptions>
      </ASpin>
    </AModal>

    <ADrawer
      v-model:open="chunksOpen"
      :title="chunksRow ? `向量分块 · ${chunksRow.title || ''}` : '向量分块'"
      :size="720"
      destroy-on-hidden
    >
      <div class="chunks-panel">
        <ASpin :spinning="chunksLoading" class="chunks-spin">
          <AEmpty v-if="!chunksLoading && detailChunks.length === 0" description="暂无分块，请先重建索引" />
          <div v-else class="chunks-list">
            <div v-for="c in pagedChunks" :key="c.id" class="chunk-item">
              <div class="chunk-head">
                <span>#{{ Number(c.index) + 1 }}</span>
                <AButton
                  v-if="c.expandable"
                  type="link"
                  size="small"
                  class="chunk-toggle"
                  @click="toggleChunkExpand(c.id)"
                >
                  {{ c.expanded ? '收起' : '展开' }}
                </AButton>
              </div>
              <p
                class="chunk-body"
                :class="{ 'chunk-body--clamp': c.expandable && !c.expanded }"
              >
                {{ c.text }}
              </p>
            </div>
          </div>
        </ASpin>
        <div v-if="detailChunks.length > 0" class="chunks-pager">
          <APagination
            v-model:current="chunkPage"
            :total="detailChunks.length"
            :page-size="chunkPageSize"
            size="small"
            show-less-items
            :show-total="(t: number) => `共 ${t} 条`"
            @change="onChunkPageChange"
          />
        </div>
      </div>
    </ADrawer>
  </div>
</template>

<style scoped>
.page-wrap {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.kb-name {
  color: rgba(0, 0, 0, 0.65);
  font-weight: 500;
}
.hidden-input {
  display: none;
}
.error-link {
  color: var(--ant-color-error, #ff4d4f);
  cursor: pointer;
}
.error-pre {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  font-family: inherit;
  max-height: 160px;
  overflow: auto;
}
.chunks-panel {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
}
.chunks-spin {
  flex: 1;
  min-height: 0;
}
.chunks-spin :deep(.ant-spin-container) {
  height: 100%;
}
.chunks-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
  height: 100%;
  overflow: auto;
  padding-bottom: 8px;
}
.chunk-item {
  border: 1px solid var(--ant-color-border, #f0f0f0);
  border-radius: 6px;
  padding: 8px 10px;
  background: var(--ant-color-fill-alter, #fafafa);
}
.chunk-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  color: var(--ant-color-text-secondary, rgba(0, 0, 0, 0.45));
  margin-bottom: 4px;
}
.chunk-toggle {
  padding: 0;
  height: auto;
}
.chunk-body {
  margin: 0;
  white-space: pre-wrap;
  word-break: break-word;
  overflow-wrap: anywhere;
  font-family: inherit;
  font-size: 13px;
  line-height: 1.55;
  color: rgba(0, 0, 0, 0.88);
}
/* 按行省略：收起态固定 4 行 + 省略号 */
.chunk-body--clamp {
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 4;
  line-clamp: 4;
  overflow: hidden;
  white-space: normal;
}
.chunks-pager {
  flex-shrink: 0;
  display: flex;
  justify-content: flex-end;
  padding-top: 12px;
  border-top: 1px solid var(--ant-color-border, #f0f0f0);
}
</style>
