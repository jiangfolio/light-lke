<script setup lang="ts">
/**
 * 知识库列表：多库管理；进入库内文档页。
 */
import { message, Modal } from 'antdv-next'
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'

import {
  createBizRagKb,
  deleteBizRagKb,
  pageBizRagKb,
  updateBizRagKb,
} from '@/api/biz/rag'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import { withEllipsisColumns } from '@/lib/table'

defineOptions({ name: 'BizRag' })

const router = useRouter()

const statusOptions = [
  { label: '启用', value: '1' },
  { label: '停用', value: '0' },
]

const defaultQuery = {
  name: '',
  status: undefined as string | undefined,
}
const queryForm = reactive({ ...defaultQuery })

const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)

const modalOpen = ref(false)
const modalSubmitting = ref(false)
const editingId = ref<string | null>(null)
const formRef = ref()
const formState = reactive({
  name: '',
  description: '',
  status: '1',
})

const columns = withEllipsisColumns([
  { title: '名称', dataIndex: 'name', width: 200 },
  { title: '简介', dataIndex: 'description', width: 280 },
  { title: '状态', dataIndex: 'status', width: 90 },
  { title: '文档数', dataIndex: 'doc_count', width: 90 },
  { title: '更新时间', dataIndex: 'updated_at', width: 180 },
  { title: '操作', dataIndex: 'action', width: 280, fixed: 'right' as const },
])

const statusLabel = computed(() => Object.fromEntries(statusOptions.map((o) => [o.value, o.label])))
const modalTitle = computed(() => (editingId.value ? '编辑知识库' : '新建知识库'))

async function loadData() {
  tableLoading.value = true
  try {
    const resp = await pageBizRagKb({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      name: queryForm.name || undefined,
      status: queryForm.status || undefined,
    })
    tableData.value = resp.items ?? []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    message.error((e as { message?: string })?.message || '加载失败')
  } finally {
    tableLoading.value = false
  }
}

usePageReload(loadData)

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

function openCreate() {
  editingId.value = null
  Object.assign(formState, { name: '', description: '', status: '1' })
  modalOpen.value = true
}

function openEdit(row: any) {
  editingId.value = String(row.id)
  Object.assign(formState, {
    name: row.name || '',
    description: row.description || '',
    status: String(row.status ?? '1'),
  })
  modalOpen.value = true
}

async function submitForm() {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  modalSubmitting.value = true
  try {
    if (editingId.value) {
      await updateBizRagKb({
        id: editingId.value,
        name: formState.name,
        description: formState.description,
        status: formState.status,
      })
      message.success('已更新')
    } else {
      await createBizRagKb({
        name: formState.name,
        description: formState.description,
        status: formState.status,
      })
      message.success('已创建')
    }
    modalOpen.value = false
    await loadData()
  } catch (e: unknown) {
    message.error((e as { message?: string })?.message || '保存失败')
  } finally {
    modalSubmitting.value = false
  }
}

function goDocs(row: any) {
  router.push({ name: 'BizRagDocs', query: { kb_id: String(row.id) } })
}

function onToggleStatus(row: any) {
  const next = String(row.status) === '1' ? '0' : '1'
  Modal.confirm({
    title: next === '1' ? '启用知识库？' : '停用知识库？',
    content: next === '0' ? '停用后将清除该库全部向量，对话不再召回。' : '启用后请对文档执行「重建索引」。',
    onOk: async () => {
      await updateBizRagKb({ id: row.id, status: next })
      message.success('已更新')
      await loadData()
    },
  })
}

function onDelete(row: any) {
  Modal.confirm({
    title: '删除知识库？',
    content: '将删除库内全部文档记录与向量，不会删除对象存储文件。',
    okType: 'danger',
    onOk: async () => {
      await deleteBizRagKb(row.id)
      message.success('已删除')
      await loadData()
    },
  })
}
</script>

<template>
  <div class="page-wrap">
    <PageSearch :model="queryForm" :default-model="defaultQuery" @search="onSearch" @reset="onReset">
      <AFormItem label="名称" name="name">
        <AInput v-model:value="queryForm.name" allow-clear placeholder="知识库名称" />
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
    </PageSearch>

    <PageTable
      v-model:current="pageNum"
      v-model:page-size="pageSize"
      :total="total"
      :columns="columns"
      :data-source="tableData"
      :loading="tableLoading"
      row-key="id"
      size="small"
      bordered
      :scroll="{ x: 'max-content' }"
      @change="onPageChange"
    >
      <template #toolbar>
        <AButton v-privilege="'biz:rag:create'" type="primary" @click="openCreate">新建知识库</AButton>
      </template>
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'name'">
          <a @click="goDocs(record)"><EllipsisText :text="record.name" /></a>
        </template>
        <template v-else-if="column.dataIndex === 'description'">
          <EllipsisText :text="record.description || '-'" />
        </template>
        <template v-else-if="column.dataIndex === 'status'">
          {{ statusLabel[record.status] || record.status }}
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <ASpace>
            <AButton v-privilege="'biz:rag:page'" type="link" size="small" @click="goDocs(record)">
              管理文档
            </AButton>
            <AButton v-privilege="'biz:rag:update'" type="link" size="small" @click="openEdit(record)">
              编辑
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
      v-model:open="modalOpen"
      :title="modalTitle"
      :confirm-loading="modalSubmitting"
      destroy-on-close
      ok-text="确定"
      cancel-text="取消"
      @ok="submitForm"
    >
      <AForm ref="formRef" :model="formState" layout="vertical">
        <AFormItem label="名称" name="name" :rules="[{ required: true, message: '请输入名称' }]">
          <AInput v-model:value="formState.name" allow-clear placeholder="知识库名称" :maxlength="128" />
        </AFormItem>
        <AFormItem label="简介" name="description">
          <ATextarea v-model:value="formState.description" allow-clear :rows="3" placeholder="可选" />
        </AFormItem>
        <AFormItem label="状态" name="status" :rules="[{ required: true, message: '请选择状态' }]">
          <ARadioGroup v-model:value="formState.status" button-style="solid">
            <ARadioButton value="1">启用</ARadioButton>
            <ARadioButton value="0">停用</ARadioButton>
          </ARadioGroup>
        </AFormItem>
      </AForm>
    </AModal>
  </div>
</template>

<style scoped>
.page-wrap {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
</style>
