<script setup lang="ts">
/**
 * 门户用户：精简 CRUD（无组织树、无角色分配）。
 */
import { message, Modal } from 'antdv-next'
import { computed, reactive, ref } from 'vue'

import { fetchPublicKey } from '@/api/system/auth'
import {
  createBizUser,
  deleteBizUser,
  pageBizUser,
  unlockBizUser,
  updateBizUser,
} from '@/api/biz/user'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import {
  DEFAULT_AUTH_PUBLIC_POLICY,
  USERNAME_MAX_LEN,
  validateNewPassword,
  validateUsername,
} from '@/lib/auth/policy'
import {
  STATUS_DISABLED,
  STATUS_ENABLED,
  statusLabel,
  statusOptions,
  statusTagColor,
} from '@/lib/constants/status'
import { encryptPassword } from '@/lib/auth/sm2'
import { withEllipsisColumns } from '@/lib/ui/table'

defineOptions({ name: 'BizUser' })

const defaultQuery = {
  username: '',
  status: undefined as string | undefined,
}
const queryForm = reactive({ ...defaultQuery })

const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)
const selectedKeys = ref<string[]>([])

const columns = withEllipsisColumns([
  { title: '账号', dataIndex: 'username', width: 140 },
  { title: '昵称', dataIndex: 'nickname', width: 140 },
  { title: '状态', dataIndex: 'status', width: 90 },
  { title: '锁定', dataIndex: 'locked_until', width: 180 },
  { title: '创建时间', dataIndex: 'created_at', width: 180 },
  { title: '操作', dataIndex: 'action', width: 220, fixed: 'right' as const },
])

/** 锁定截止时间未过期则视为仍锁定 */
function isLocked(record: any) {
  if (!record?.locked_until) return false
  const t = Date.parse(String(record.locked_until).replace(/-/g, '/'))
  return Number.isFinite(t) && t > Date.now()
}

const rowSelection = computed(() => ({
  selectedRowKeys: selectedKeys.value,
  onChange: (keys: (string | number)[]) => {
    selectedKeys.value = keys.map(String)
  },
}))

async function loadData() {
  tableLoading.value = true
  try {
    const resp = await pageBizUser({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      username: queryForm.username || undefined,
      status: queryForm.status,
    })
    tableData.value = resp.items ?? []
    total.value = Number(resp.total || 0)
    selectedKeys.value = []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载门户用户失败')
  } finally {
    tableLoading.value = false
  }
}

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

const modalOpen = ref(false)
const modalSubmitting = ref(false)
const editingId = ref<string | null>(null)
const modalTitle = computed(() => (editingId.value ? '编辑门户用户' : '新建门户用户'))
const formRef = ref()
const formState = reactive({
  username: '',
  nickname: '',
  password: '',
  status: '1',
})

function openCreate() {
  editingId.value = null
  Object.assign(formState, {
    username: '',
    nickname: '',
    password: '',
    status: '1',
  })
  modalOpen.value = true
}

function openEdit(record: any) {
  editingId.value = record.id
  Object.assign(formState, {
    username: record.username,
    nickname: record.nickname,
    password: '',
    status: record.status || '1',
  })
  modalOpen.value = true
}

/** 表单校验（放 script，避免模板内 Promise 被当成组件属性） */
function validateUsernameRule(_r: unknown, v: string) {
  const err = validateUsername(String(v || ''))
  return err ? Promise.reject(err) : Promise.resolve()
}

function validateCreatePasswordRule(_r: unknown, v: string) {
  const err = validateNewPassword(String(v || ''), DEFAULT_AUTH_PUBLIC_POLICY)
  return err ? Promise.reject(err) : Promise.resolve()
}

function validateOptionalPasswordRule(_r: unknown, v: string) {
  if (!v) return Promise.resolve()
  const err = validateNewPassword(v, DEFAULT_AUTH_PUBLIC_POLICY)
  return err ? Promise.reject(err) : Promise.resolve()
}

const usernameRules = [{ validator: validateUsernameRule }]
const createPasswordRules = [{ validator: validateCreatePasswordRule }]
const optionalPasswordRules = [{ validator: validateOptionalPasswordRule }]

async function encryptIfNeeded(plain: string) {
  if (!plain) return ''
  const { public_key } = await fetchPublicKey()
  return encryptPassword(plain, public_key)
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
      const password = formState.password ? await encryptIfNeeded(formState.password) : undefined
      await updateBizUser({
        id: editingId.value,
        nickname: formState.nickname,
        password: password || undefined,
        status: formState.status,
      })
      message.success('更新成功')
    } else {
      const password = await encryptIfNeeded(formState.password)
      await createBizUser({
        username: formState.username,
        password,
        nickname: formState.nickname || undefined,
        status: formState.status,
      })
      message.success('创建成功')
    }
    modalOpen.value = false
    await loadData()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    modalSubmitting.value = false
  }
}

function confirmUnlock(record: any) {
  Modal.confirm({
    title: '确认解锁',
    content: `确定解除账号「${record.username}」的登录锁定？`,
    async onOk() {
      try {
        await unlockBizUser(record.id)
        message.success('已解锁')
        await loadData()
      } catch (e: unknown) {
        const err = e as { message?: string }
        message.error(err.message || '解锁失败')
        throw e
      }
    },
  })
}

function confirmDelete(ids: string[]) {
  if (!ids.length) {
    message.warning('请先选择用户')
    return
  }
  Modal.confirm({
    title: '确认删除',
    content: `确定删除选中的 ${ids.length} 个门户用户？`,
    okType: 'danger',
    async onOk() {
      try {
        await deleteBizUser(ids)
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

usePageReload(loadData)
</script>

<template>
  <div class="page">
    <PageSearch @search="onSearch" @reset="onReset">
      <AFormItem label="账号">
        <AInput
          v-model:value="queryForm.username"
          placeholder="请输入账号"
          allow-clear
          style="width: 180px"
        />
      </AFormItem>
      <AFormItem label="状态">
        <ASelect
          v-model:value="queryForm.status"
          placeholder="请选择状态"
          allow-clear
          style="width: 140px"
          :options="[...statusOptions]"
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
      :row-selection="rowSelection"
      row-key="id"
      size="small"
      bordered
      :scroll="{ x: 'max-content' }"
      @change="onPageChange"
    >
      <template #toolbar>
        <AButton v-privilege="'biz:user:create'" type="primary" @click="openCreate">新建</AButton>
        <AButton
          v-privilege="'biz:user:delete'"
          danger
          :disabled="!selectedKeys.length"
          @click="confirmDelete(selectedKeys)"
        >
          批量删除
        </AButton>
      </template>
      <template #toolbarRight>
        <AButton type="text" @click="loadData">
          <template #icon>
            <IconParkRefresh />
          </template>
        </AButton>
      </template>
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'username'">
          <EllipsisText :text="record.username" />
        </template>
        <template v-else-if="column.dataIndex === 'nickname'">
          <EllipsisText :text="record.nickname" />
        </template>
        <template v-else-if="column.dataIndex === 'status'">
          <ATag :color="statusTagColor(record.status)">
            {{ statusLabel(record.status) }}
          </ATag>
        </template>
        <template v-else-if="column.dataIndex === 'locked_until'">
          <span v-if="isLocked(record)">{{ record.locked_until }}</span>
          <span v-else class="muted">-</span>
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <AButton
            v-privilege="'biz:user:update'"
            type="link"
            size="small"
            @click="openEdit(record)"
          >
            编辑
          </AButton>
          <AButton
            v-if="isLocked(record)"
            v-privilege="'biz:user:update'"
            type="link"
            size="small"
            @click="confirmUnlock(record)"
          >
            解锁
          </AButton>
          <AButton
            v-privilege="'biz:user:delete'"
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
      v-model:open="modalOpen"
      :title="modalTitle"
      :confirm-loading="modalSubmitting"
      destroy-on-close
      ok-text="确定"
      cancel-text="取消"
      @ok="submitForm"
    >
      <AForm ref="formRef" :model="formState" layout="vertical">
        <AFormItem label="账号" name="username" :rules="editingId ? [] : usernameRules">
          <AInput
            v-model:value="formState.username"
            :disabled="Boolean(editingId)"
            placeholder="字母、数字、下划线"
            :maxlength="USERNAME_MAX_LEN"
            allow-clear
          />
        </AFormItem>
        <AFormItem label="昵称" name="nickname">
          <AInput v-model:value="formState.nickname" placeholder="可选" allow-clear />
        </AFormItem>
        <AFormItem
          label="密码"
          name="password"
          :rules="editingId ? optionalPasswordRules : createPasswordRules"
        >
          <AInputPassword
            v-model:value="formState.password"
            :placeholder="editingId ? '不填则不修改' : '请输入密码'"
            allow-clear
          />
        </AFormItem>
        <AFormItem label="状态" name="status" :rules="[{ required: true, message: '请选择状态' }]">
          <ARadioGroup v-model:value="formState.status" button-style="solid">
            <ARadioButton :value="STATUS_ENABLED">启用</ARadioButton>
            <ARadioButton :value="STATUS_DISABLED">禁用</ARadioButton>
          </ARadioGroup>
        </AFormItem>
      </AForm>
    </AModal>
  </div>
</template>

<style scoped>
/* 全高：检索区固定，PageTable 占满剩余并由表体内部滚动 */
.page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  gap: 10px;
  overflow: hidden;
}

.muted {
  color: var(--ant-color-text-secondary, rgba(0, 0, 0, 0.45));
}
</style>
