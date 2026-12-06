<script setup lang="ts">
/**
 * 文件元数据管理：统一查看 sys/biz 文件，硬删对象+行，按配置组装下载 URL；支持系统文件分片上传。
 */
import { message, Modal } from 'antdv-next'
import { computed, reactive, ref, watch } from 'vue'

import {
  abortFileUpload,
  completeFileUpload,
  deleteFile,
  getFileDetail,
  getFileDownloadUrl,
  getFileUploadPartUrl,
  initFileUpload,
  pageFile,
} from '@/api/system/file'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import { sha256Hex } from '@/lib/file/upload'
import { withEllipsisColumns } from '@/lib/ui/table'

defineOptions({ name: 'SystemFile' })

const sourceOptions = [
  { label: '系统文件', value: 'sys' },
  { label: '门户文件', value: 'biz' },
]
const sourceLabel: Record<string, string> = Object.fromEntries(
  sourceOptions.map((o) => [o.value, o.label]),
)

const defaultQuery = {
  source: 'sys' as string,
  original_name: '',
  object_key: '',
  biz_type: '',
}
const queryForm = reactive({ ...defaultQuery })

const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)
const selectedKeys = ref<string[]>([])
const uploading = ref(false)
const fileInputRef = ref<HTMLInputElement | null>(null)

const columns = withEllipsisColumns([
  { title: '来源', dataIndex: 'source', width: 100 },
  { title: '原始文件名', dataIndex: 'original_name', width: 200 },
  { title: 'Object Key', dataIndex: 'object_key', width: 280 },
  { title: '业务类型', dataIndex: 'biz_type', width: 120 },
  { title: '大小', dataIndex: 'size_bytes', width: 100 },
  { title: '类型', dataIndex: 'content_type', width: 140 },
  { title: '驱动', dataIndex: 'provider', width: 80 },
  { title: '访问', dataIndex: 'access_mode', width: 90 },
  { title: '创建时间', dataIndex: 'created_at', width: 180 },
  { title: '操作', dataIndex: 'action', width: 200, fixed: 'right' as const },
])

const rowSelection = computed(() => ({
  selectedRowKeys: selectedKeys.value,
  onChange: (keys: (string | number)[]) => {
    selectedKeys.value = keys.map(String)
  },
}))

function formatSize(bytes: string | number) {
  const n = Number(bytes || 0)
  if (!Number.isFinite(n) || n < 0) return '-'
  if (n < 1024) return `${n} B`
  if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`
  if (n < 1024 * 1024 * 1024) return `${(n / 1024 / 1024).toFixed(1)} MB`
  return `${(n / 1024 / 1024 / 1024).toFixed(2)} GB`
}

async function loadData() {
  tableLoading.value = true
  try {
    const resp = await pageFile({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      source: queryForm.source || 'sys',
      original_name: queryForm.original_name || undefined,
      object_key: queryForm.object_key || undefined,
      biz_type: queryForm.biz_type || undefined,
    })
    tableData.value = resp.items ?? []
    total.value = Number(resp.total || 0)
    selectedKeys.value = []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载文件列表失败')
  } finally {
    tableLoading.value = false
  }
}

function onSearch() {
  pageNum.value = 1
  loadData()
}

function onReset() {
  Object.assign(queryForm, { ...defaultQuery })
  onSearch()
}

function onPageChange(page: number, size: number) {
  pageNum.value = page
  pageSize.value = size
  loadData()
}

watch(
  () => queryForm.source,
  () => {
    pageNum.value = 1
    loadData()
  },
)

const detailOpen = ref(false)
const detailLoading = ref(false)
const detail = ref<any>(null)

async function openDetail(record: any) {
  detailOpen.value = true
  detailLoading.value = true
  detail.value = null
  try {
    detail.value = await getFileDetail(record.id, record.source || queryForm.source)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载详情失败')
    detailOpen.value = false
  } finally {
    detailLoading.value = false
  }
}

async function copyDownloadUrl(record: any) {
  try {
    const resp = await getFileDownloadUrl(record.id, record.source || queryForm.source)
    const url = resp.download_url as string
    if (!url) {
      message.warning('无可用下载地址')
      return
    }
    await navigator.clipboard.writeText(url)
    message.success(resp.expires_at ? `已复制（过期 ${resp.expires_at}）` : '已复制下载地址')
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '获取下载地址失败')
  }
}

function confirmDelete(ids: string[]) {
  if (!ids.length) {
    message.warning('请先选择文件')
    return
  }
  const source = queryForm.source || 'sys'
  Modal.confirm({
    title: '确认删除',
    content: `将删除选中的 ${ids.length} 条元数据及对应存储对象，且不可恢复。确定继续？`,
    okType: 'danger',
    async onOk() {
      try {
        await deleteFile(ids, source)
        message.success('删除成功')
        await loadData()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '删除失败')
        throw e
      }
    },
  })
}

function openUploadPicker() {
  if (uploading.value) return
  fileInputRef.value?.click()
}

/**
 * 选择本地文件后按分片协议上传到系统文件库。
 */
async function onFileSelected(ev: Event) {
  const input = ev.target as HTMLInputElement
  const file = input.files?.[0]
  input.value = ''
  if (!file) return

  uploading.value = true
  let objectKey = ''
  let uploadId = ''
  try {
    // 1. 初始化上传会话，拿到 object_key / chunk_size / upload_id
    const init = await initFileUpload({
      original_name: file.name,
      content_type: file.type || 'application/octet-stream',
    })
    objectKey = init.object_key as string
    uploadId = init.upload_id as string
    const chunkSize = Math.max(1, Number(init.chunk_size || 5 * 1024 * 1024))
    const maxParts = Math.max(1, Number(init.max_parts || 10000))
    if (file.size > chunkSize * maxParts) {
      throw new Error(`文件过大，超过上限 ${formatSize(chunkSize * maxParts)}`)
    }

    // 2. 按 chunk_size 切分并逐片：算摘要 → part_url → PUT → 收集 etag
    const parts: Array<{ part_number: string; size: string; sha256: string; etag: string }> = []
    const totalParts = Math.max(1, Math.ceil(file.size / chunkSize))
    const token = localStorage.getItem('token') || ''
    for (let i = 0; i < totalParts; i++) {
      const start = i * chunkSize
      const end = Math.min(file.size, start + chunkSize)
      const blob = file.slice(start, end)
      const buf = await blob.arrayBuffer()
      const hash = await sha256Hex(buf)
      const partNumber = String(i + 1)
      const size = String(buf.byteLength)
      const urlResp = await getFileUploadPartUrl({
        object_key: objectKey,
        upload_id: uploadId,
        part_number: partNumber,
        size,
        chunk_sha256: hash,
      })
      const headers: Record<string, string> = {
        ...(urlResp.headers || {}),
        'Content-Length': size,
      }
      // local 网关 PUT 需要登录态；S3 预签名则不带 Authorization
      if (String(urlResp.upload_url || '').startsWith('/')) {
        headers.Authorization = token
      }
      const putResp = await fetch(urlResp.upload_url as string, {
        method: 'PUT',
        headers,
        body: buf,
      })
      if (!putResp.ok) {
        throw new Error(`分片 ${partNumber} 上传失败（HTTP ${putResp.status}）`)
      }
      let etag = (putResp.headers.get('etag') || '').replace(/"/g, '')
      if (!etag) {
        try {
          const body = await putResp.clone().json()
          etag = body?.data?.sha256 || body?.data?.etag || hash
        } catch {
          etag = hash
        }
      }
      parts.push({ part_number: partNumber, size, sha256: hash, etag })
    }

    // 3. complete 落库元数据，切到来源「系统文件」并刷新列表
    await completeFileUpload({ object_key: objectKey, upload_id: uploadId, parts })
    message.success('上传成功')
    if (queryForm.source !== 'sys') {
      queryForm.source = 'sys'
    } else {
      await loadData()
    }
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '上传失败')
    // 4. 失败时尽力 abort，避免残留上传会话
    if (objectKey && uploadId) {
      try {
        await abortFileUpload({ object_key: objectKey, upload_id: uploadId })
      } catch {
        /* ignore */
      }
    }
  } finally {
    uploading.value = false
  }
}

usePageReload(loadData)
</script>

<template>
  <div class="page">
    <PageSearch @search="onSearch" @reset="onReset">
      <AFormItem label="来源">
        <ARadioGroup v-model:value="queryForm.source" button-style="solid">
          <ARadioButton value="sys">系统文件</ARadioButton>
          <ARadioButton value="biz">门户文件</ARadioButton>
        </ARadioGroup>
      </AFormItem>
      <AFormItem label="文件名">
        <AInput
          v-model:value="queryForm.original_name"
          placeholder="原始文件名"
          allow-clear
          style="width: 180px"
        />
      </AFormItem>
      <AFormItem label="Object Key">
        <AInput
          v-model:value="queryForm.object_key"
          placeholder="对象键"
          allow-clear
          style="width: 220px"
        />
      </AFormItem>
      <AFormItem label="业务类型">
        <AInput
          v-model:value="queryForm.biz_type"
          placeholder="biz_type"
          allow-clear
          style="width: 140px"
        />
      </AFormItem>
    </PageSearch>

    <PageTable
      v-model:current="pageNum"
      v-model:page-size="pageSize"
      :total="total"
      :columns="columns"
      :data-source="tableData"
      :loading="tableLoading || uploading"
      :row-selection="rowSelection"
      row-key="id"
      size="small"
      bordered
      :scroll="{ x: 'max-content' }"
      @change="onPageChange"
    >
      <template #toolbar>
        <AButton
          v-privilege="'system:file:delete'"
          danger
          :disabled="!selectedKeys.length || uploading"
          @click="confirmDelete(selectedKeys)"
        >
          批量删除
        </AButton>
        <AButton
          v-privilege="'system:file:upload'"
          type="primary"
          :loading="uploading"
          @click="openUploadPicker"
        >
          <template #icon>
            <IconParkUpload />
          </template>
          上传
        </AButton>
        <input ref="fileInputRef" type="file" class="hidden-file-input" @change="onFileSelected" />
      </template>
      <template #toolbarRight>
        <AButton type="text" :disabled="uploading" @click="loadData">
          <template #icon>
            <IconParkRefresh />
          </template>
        </AButton>
      </template>
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'source'">
          {{ sourceLabel[record.source] || record.source }}
        </template>
        <template v-else-if="column.dataIndex === 'original_name'">
          <EllipsisText :text="record.original_name" />
        </template>
        <template v-else-if="column.dataIndex === 'object_key'">
          <EllipsisText :text="record.object_key" />
        </template>
        <template v-else-if="column.dataIndex === 'biz_type'">
          {{ record.biz_type || '-' }}
        </template>
        <template v-else-if="column.dataIndex === 'size_bytes'">
          {{ formatSize(record.size_bytes) }}
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <AButton
            v-privilege="'system:file:detail'"
            type="link"
            size="small"
            @click="openDetail(record)"
          >
            详情
          </AButton>
          <AButton
            v-privilege="'system:file:download_url'"
            type="link"
            size="small"
            @click="copyDownloadUrl(record)"
          >
            下载链接
          </AButton>
          <AButton
            v-privilege="'system:file:delete'"
            type="link"
            size="small"
            danger
            @click="confirmDelete([record.id])"
          >
            删除
          </AButton>
        </template>
      </template>
    </PageTable>

    <AModal
      v-model:open="detailOpen"
      title="文件详情"
      :footer="null"
      destroy-on-close
      width="640px"
    >
      <ASpin :spinning="detailLoading">
        <template v-if="detail">
          <ADescriptions :column="1" size="small" bordered>
            <ADescriptionsItem label="来源">
              {{ sourceLabel[detail.source] || detail.source }}
            </ADescriptionsItem>
            <ADescriptionsItem label="原始文件名">{{ detail.original_name }}</ADescriptionsItem>
            <ADescriptionsItem label="Object Key">{{ detail.object_key }}</ADescriptionsItem>
            <ADescriptionsItem label="大小">{{ formatSize(detail.size_bytes) }}</ADescriptionsItem>
            <ADescriptionsItem label="Content-Type">{{
              detail.content_type || '-'
            }}</ADescriptionsItem>
            <ADescriptionsItem label="Merkle">{{ detail.merkle_sha256 || '-' }}</ADescriptionsItem>
            <ADescriptionsItem label="分片数">{{ detail.chunk_count }}</ADescriptionsItem>
            <ADescriptionsItem label="驱动">{{ detail.provider }}</ADescriptionsItem>
            <ADescriptionsItem label="访问模式">{{ detail.access_mode }}</ADescriptionsItem>
            <ADescriptionsItem label="业务类型">{{ detail.biz_type || '-' }}</ADescriptionsItem>
            <ADescriptionsItem label="公开 URL">{{
              detail.url || '（private 无永久链）'
            }}</ADescriptionsItem>
            <ADescriptionsItem label="创建时间">{{ detail.created_at }}</ADescriptionsItem>
          </ADescriptions>
        </template>
      </ASpin>
    </AModal>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  height: 100%;
  min-height: 0;
  flex-direction: column;
  gap: 10px;
  overflow: hidden;
}

.hidden-file-input {
  display: none;
}
</style>
