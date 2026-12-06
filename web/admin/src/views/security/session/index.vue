<script setup lang="ts">
/**
 * 会话管理：B 端 admin / C 端 biz 在线会话查看与强退。
 */
import { message, Modal } from 'antdv-next'
import { reactive, ref, watch } from 'vue'

import { kickSession, listSessionTokens, pageSession } from '@/api/system/session'
import EllipsisText from '@/components/ellipsis-text/index.vue'
import PageSearch from '@/components/page-search/index.vue'
import PageTable from '@/components/page-table/index.vue'
import { usePageReload } from '@/composables/use-page-reload'
import { usePermission } from '@/composables/use-permission'
import { withEllipsisColumns } from '@/lib/ui/table'

defineOptions({ name: 'SecuritySession' })

const { hasPerm } = usePermission()

const activeRealm = ref<'admin' | 'biz'>('admin')

const defaultQuery = { username: '' }
const queryForm = reactive({ ...defaultQuery })

const pageNum = ref(1)
const pageSize = ref(10)
const total = ref(0)
const tableData = ref<any[]>([])
const tableLoading = ref(false)

const drawerOpen = ref(false)
const drawerLoading = ref(false)
const tokenItems = ref<any[]>([])
const currentUser = ref<{ user_id: string; username: string } | null>(null)

const columns = withEllipsisColumns([
  { title: '头像', dataIndex: 'avatar', width: 72 },
  { title: '账号', dataIndex: 'username', width: 140 },
  { title: '昵称', dataIndex: 'nickname', width: 140 },
  { title: '登录地点', dataIndex: 'location', width: 100 },
  { title: '最后登录', dataIndex: 'login_at', width: 180 },
  { title: '登录IP', dataIndex: 'ip', width: 140 },
  { title: '令牌数', dataIndex: 'token_count', width: 90 },
  { title: '操作', dataIndex: 'action', width: 180, fixed: 'right' as const },
])

async function loadData() {
  if (!hasPerm('system:session:page')) return
  tableLoading.value = true
  try {
    const resp = await pageSession({
      page: String(pageNum.value),
      page_size: String(pageSize.value),
      realm: activeRealm.value,
      username: queryForm.username || undefined,
    })
    tableData.value = resp.items ?? []
    total.value = Number(resp.total || 0)
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载会话失败')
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

watch(activeRealm, () => {
  pageNum.value = 1
  loadData()
})

async function openTokens(record: any) {
  if (!hasPerm('system:session:tokens')) {
    message.warning('无查看令牌权限')
    return
  }
  currentUser.value = { user_id: record.user_id, username: record.username }
  drawerOpen.value = true
  drawerLoading.value = true
  try {
    const resp = await listSessionTokens({
      realm: activeRealm.value,
      user_id: record.user_id,
    })
    tokenItems.value = resp.items ?? []
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载令牌失败')
  } finally {
    drawerLoading.value = false
  }
}

function confirmKickUser(record: any) {
  if (!hasPerm('system:session:kick')) {
    message.warning('无强退权限')
    return
  }
  Modal.confirm({
    title: '强退该用户全部会话？',
    content: `账号 ${record.username} 将被强制下线`,
    onOk: async () => {
      await kickSession({ realm: activeRealm.value, user_id: record.user_id })
      message.success('已强退')
      await loadData()
    },
  })
}

function confirmKickToken(tokenId: string) {
  if (!hasPerm('system:session:kick') || !currentUser.value) return
  Modal.confirm({
    title: '强退该令牌？',
    onOk: async () => {
      await kickSession({
        realm: activeRealm.value,
        user_id: currentUser.value!.user_id,
        token_id: tokenId,
      })
      message.success('已强退令牌')
      await openTokens(currentUser.value)
      await loadData()
    },
  })
}

usePageReload(loadData)
</script>

<template>
  <div class="page">
    <PageSearch @search="onSearch" @reset="onReset">
      <AFormItem label="会话端">
        <ARadioGroup v-model:value="activeRealm" button-style="solid">
          <ARadioButton value="admin">B端会话</ARadioButton>
          <ARadioButton value="biz">C端会话</ARadioButton>
        </ARadioGroup>
      </AFormItem>
      <AFormItem label="账号/昵称">
        <AInput
          v-model:value="queryForm.username"
          placeholder="模糊搜索"
          allow-clear
          style="width: 180px"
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
      row-key="user_id"
      size="small"
      bordered
      :scroll="{ x: 'max-content' }"
      @change="onPageChange"
    >
      <template #toolbarRight>
        <AButton type="text" @click="loadData">
          <template #icon>
            <IconParkRefresh />
          </template>
        </AButton>
      </template>
      <template #bodyCell="{ column, record }">
        <template v-if="column.dataIndex === 'avatar'">
          <AAvatar :size="28">{{
            (record.nickname || record.username || '?').slice(0, 1)
          }}</AAvatar>
        </template>
        <template v-else-if="column.dataIndex === 'action'">
          <ASpace>
            <AButton type="link" size="small" @click="openTokens(record)">令牌</AButton>
            <AButton type="link" size="small" danger @click="confirmKickUser(record)">强退</AButton>
          </ASpace>
        </template>
      </template>
    </PageTable>

    <ADrawer
      v-model:open="drawerOpen"
      :title="`令牌列表 · ${currentUser?.username || ''}`"
      :size="520"
      destroy-on-hidden
    >
      <ASpin :spinning="drawerLoading">
        <div v-if="!tokenItems.length" class="empty-tip">暂无有效令牌</div>
        <div v-for="item in tokenItems" :key="item.id" class="token-card">
          <div class="token-masked">
            <EllipsisText :text="item.masked" />
          </div>
          <div class="token-meta">IP {{ item.ip || '-' }} · {{ item.login_at || '-' }}</div>
          <div class="token-ua">
            <EllipsisText :text="item.user_agent || '-'" />
          </div>
          <AButton type="link" size="small" danger @click="confirmKickToken(item.id)">
            强退此令牌
          </AButton>
        </div>
      </ASpin>
    </ADrawer>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  height: 100%;
  gap: 10px;
  overflow: hidden;
  min-height: 0;
}

.empty-tip {
  color: rgba(0, 0, 0, 0.45);
}

.token-card {
  border: 1px solid #f0f0f0;
  border-radius: 0;
  padding: 10px 12px;
  margin-bottom: 10px;
}

.token-masked {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
}

.token-meta,
.token-ua {
  margin-top: 4px;
  font-size: 12px;
  color: rgba(0, 0, 0, 0.45);
}
</style>
