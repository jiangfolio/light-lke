<script setup lang="ts">
import {
  Attachments,
  Bubble,
  Conversations,
  Sender,
  Welcome,
  XProvider,
} from '@antdv-next/x'
import { message as antMessage } from 'antdv-next'
import { computed, nextTick, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import * as chatApi from '@/api/chat'
import { http } from '@/lib/http'
import { getToken } from '@/lib/auth-token'
import { useUserStore } from '@/stores/user'
import { uploadMultipartFile } from '@light/shared/file-upload'

const router = useRouter()
const userStore = useUserStore()

const siderCollapsed = ref(false)
const sessions = ref<any[]>([])
const activeKey = ref<string>('')
const messages = ref<any[]>([])
const inputValue = ref('')
const sending = ref(false)
const attachmentsOpen = ref(false)
const fileItems = ref<any[]>([])
const abortCtrl = ref<AbortController | null>(null)
const listRef = ref<HTMLElement | null>(null)

const accept =
  '.jpg,.jpeg,.png,.gif,.webp,.txt,.md,.pdf,image/jpeg,image/png,image/gif,image/webp,text/plain,text/markdown,application/pdf'
const maxCount = 6

const conversationItems = computed(() =>
  sessions.value.map((s) => {
    const updated = s.updated_at ? new Date(s.updated_at.replace(' ', 'T')) : new Date()
    const today = new Date()
    const isToday =
      updated.getFullYear() === today.getFullYear() &&
      updated.getMonth() === today.getMonth() &&
      updated.getDate() === today.getDate()
    return {
      key: s.id,
      label: s.title || '新对话',
      group: isToday ? '今天' : '更早',
    }
  }),
)

const bubbleItems = computed(() =>
  messages.value.map((m) => ({
    key: m.id || m._key,
    role: m.role,
    content: m.content || '',
    placement: (m.role === 'user' ? 'end' : 'start') as 'end' | 'start',
    loading: Boolean(m._loading),
    streaming: Boolean(m._streaming),
    attachments: m.attachments || [],
  })),
)

const canSend = computed(() => {
  if (sending.value) return false
  const text = inputValue.value.trim()
  const files = fileItems.value.filter((f) => f.status === 'done')
  const uploading = fileItems.value.some((f) => f.status === 'uploading')
  if (uploading) return false
  return Boolean(text) || files.length > 0
})

/**
 * 滚动消息区到底部。
 */
function scrollBottom() {
  nextTick(() => {
    const el = listRef.value
    if (el) el.scrollTop = el.scrollHeight
  })
}

/**
 * 拉取会话列表。
 */
async function loadSessions() {
  const data = await chatApi.pageChatSessions(1, 50)
  sessions.value = data?.items || []
}

/**
 * 加载某会话消息。
 */
async function loadMessages(sessionId: string) {
  if (!sessionId) {
    messages.value = []
    return
  }
  const data = await chatApi.pageChatMessages(sessionId, 1, 100)
  messages.value = (data?.items || []).map((m: any) => ({
    ...m,
    _key: m.id,
  }))
  scrollBottom()
}

/**
 * 新建空会话（仅本地清空，真正创建在首次发送）。
 */
function newChat() {
  activeKey.value = ''
  messages.value = []
  inputValue.value = ''
  fileItems.value = []
  attachmentsOpen.value = false
}

/**
 * 切换会话。
 */
async function onActiveChange(key: string | number) {
  const id = String(key)
  if (sending.value) {
    antMessage.warning('请等待当前回复结束')
    return
  }
  activeKey.value = id
  await loadMessages(id)
}

/**
 * 删除会话。
 */
async function removeSession(id: string) {
  await chatApi.deleteChatSession(id)
  if (activeKey.value === id) newChat()
  await loadSessions()
}

/**
 * 自定义分片上传到门户文件接口。
 */
async function customUpload(options: any) {
  const file = options.file as File
  const uid = options.file?.uid || `${Date.now()}`
  const idx = fileItems.value.findIndex((f) => f.uid === uid)
  const patch = (partial: any) => {
    const i = fileItems.value.findIndex((f) => f.uid === uid)
    if (i >= 0) fileItems.value[i] = { ...fileItems.value[i], ...partial }
  }
  if (idx < 0) {
    fileItems.value = [
      ...fileItems.value,
      {
        uid,
        name: file.name,
        size: file.size,
        type: file.type,
        status: 'uploading',
        percent: 0,
      },
    ]
  } else {
    patch({ status: 'uploading', percent: 0 })
  }
  try {
    const done = await uploadMultipartFile({
      http,
      apiBase: '/api/v1',
      file,
      originalName: file.name,
      contentType: file.type || 'application/octet-stream',
      bizType: 'chat',
      bizId: activeKey.value || undefined,
      authToken: getToken() || undefined,
      onProgress: (doneParts, totalParts) => {
        patch({ percent: Math.round((doneParts / totalParts) * 100) })
      },
    })
    patch({
      status: 'done',
      percent: 100,
      response: done,
      fileId: done.id,
      url: done.url,
    })
    options.onSuccess?.(done)
  } catch (e: any) {
    patch({ status: 'error' })
    options.onError?.(e)
    antMessage.error(e?.message || '上传失败')
  }
}

/**
 * 发送消息（含附件 file_ids）。
 */
async function onSubmit(text: string) {
  if (!canSend.value) return
  const content = (text ?? inputValue.value).trim()
  const readyFiles = fileItems.value.filter((f) => f.status === 'done' && f.fileId)
  if (!content && readyFiles.length === 0) return

  sending.value = true
  inputValue.value = ''
  const snapshotFiles = [...readyFiles]
  fileItems.value = []
  attachmentsOpen.value = false

  const userKey = `u-${Date.now()}`
  const asstKey = `a-${Date.now()}`
  messages.value.push({
    id: userKey,
    _key: userKey,
    role: 'user',
    content,
    attachments: snapshotFiles.map((f) => ({
      file_id: f.fileId,
      name: f.name,
      content_type: f.type,
      size: String(f.size || 0),
      url: f.url || '',
    })),
  })
  messages.value.push({
    id: asstKey,
    _key: asstKey,
    role: 'assistant',
    content: '',
    _loading: true,
    _streaming: true,
  })
  scrollBottom()

  const ctrl = new AbortController()
  abortCtrl.value = ctrl
  try {
    await chatApi.streamChatCompletions({
      sessionId: activeKey.value || undefined,
      message: content,
      fileIds: snapshotFiles.map((f) => String(f.fileId)),
      signal: ctrl.signal,
      onDelta: (delta) => {
        const m = messages.value.find((x) => x._key === asstKey)
        if (!m) return
        m._loading = false
        m.content = (m.content || '') + delta
        scrollBottom()
      },
      onDone: async (data) => {
        const m = messages.value.find((x) => x._key === asstKey)
        if (m) {
          m._loading = false
          m._streaming = false
          m.id = data.message_id || m.id
        }
        if (data.session_id) {
          activeKey.value = data.session_id
        }
        await loadSessions()
      },
      onError: (msg) => {
        const m = messages.value.find((x) => x._key === asstKey)
        if (m) {
          m._loading = false
          m._streaming = false
          if (!m.content) m.content = `（${msg}）`
        }
        antMessage.error(msg)
      },
    })
  } catch (e: any) {
    if (e?.name !== 'AbortError') {
      antMessage.error(e?.message || '发送失败')
    }
  } finally {
    sending.value = false
    abortCtrl.value = null
    const m = messages.value.find((x) => x._key === asstKey)
    if (m) {
      m._loading = false
      m._streaming = false
    }
  }
}

function onCancel() {
  abortCtrl.value?.abort()
  sending.value = false
}

function goHome() {
  router.push('/home')
}

onMounted(async () => {
  await loadSessions()
})

watch(activeKey, (v) => {
  if (v) loadMessages(v)
})
</script>

<template>
  <XProvider>
    <div class="chat-page" :class="{ collapsed: siderCollapsed }">
      <aside class="chat-sider">
        <div class="sider-top">
          <button type="button" class="brand" @click="goHome">LIGHT</button>
          <button type="button" class="icon-btn" title="收起" @click="siderCollapsed = true">
            «
          </button>
        </div>
        <button type="button" class="new-chat" @click="newChat">+ 新对话</button>
        <div class="conv-wrap">
          <Conversations
            :active-key="activeKey"
            :items="conversationItems"
            groupable
            :menu="(item) => ({
              items: [{ key: 'delete', label: '删除', danger: true }],
              onClick: () => removeSession(String(item.key)),
            })"
            @active-change="onActiveChange"
          />
        </div>
        <div class="sider-foot">
          <div class="user">{{ userStore.userInfo?.nickname || userStore.userInfo?.username || '用户' }}</div>
        </div>
      </aside>

      <button
        v-if="siderCollapsed"
        type="button"
        class="expand-btn"
        title="展开侧栏"
        @click="siderCollapsed = false"
      >
        »
      </button>

      <main class="chat-main">
        <div ref="listRef" class="msg-area">
          <div v-if="!messages.length" class="welcome-wrap">
            <Welcome title="今天想做什么？" description="支持文本、图片与文档附件，结合知识库检索回答。" />
          </div>
          <template v-else>
            <div v-for="item in bubbleItems" :key="item.key" class="bubble-row">
              <Bubble
                :content="item.content"
                :placement="item.placement"
                :loading="item.loading"
                :streaming="item.streaming"
              />
              <div v-if="item.attachments?.length" class="att-row" :class="item.placement">
                <a
                  v-for="att in item.attachments"
                  :key="att.file_id"
                  class="att-chip"
                  :href="att.url || undefined"
                  target="_blank"
                  rel="noopener"
                >
                  {{ att.name || '附件' }}
                </a>
              </div>
            </div>
          </template>
        </div>

        <div class="composer">
          <Sender
            v-model:value="inputValue"
            :loading="sending"
            :disabled="sending && !inputValue"
            placeholder="输入消息，或粘贴/上传附件…"
            :auto-size="{ minRows: 2, maxRows: 8 }"
            @submit="onSubmit"
            @cancel="onCancel"
            @paste-file="(files: FileList) => {
              attachmentsOpen = true
              for (const f of Array.from(files || [])) {
                customUpload({ file: Object.assign(f, { uid: `${Date.now()}-${f.name}` }) })
              }
            }"
          >
            <template #header>
              <Sender.Header
                title="附件"
                :open="attachmentsOpen"
                force-render
                @open-change="(v: boolean) => (attachmentsOpen = v)"
              >
                <Attachments
                  v-model:items="fileItems"
                  :max-count="maxCount"
                  :accept="accept"
                  multiple
                  :custom-request="customUpload"
                />
              </Sender.Header>
            </template>
            <template #prefix>
              <button
                type="button"
                class="attach-btn"
                title="附件"
                @click="attachmentsOpen = !attachmentsOpen"
              >
                📎
              </button>
            </template>
          </Sender>
        </div>
      </main>
    </div>
  </XProvider>
</template>

<style scoped lang="less">
.chat-page {
  display: flex;
  height: 100dvh;
  width: 100%;
  background: #f7f8fa;
  color: #1f1f1f;
}

.chat-sider {
  width: 280px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  background: #fff;
  border-right: 1px solid #ececec;
  transition: margin 0.2s ease;
}

.chat-page.collapsed .chat-sider {
  margin-left: -280px;
}

.sider-top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 14px 12px 8px;
}

.brand {
  border: 0;
  background: transparent;
  font-weight: 700;
  font-size: 18px;
  letter-spacing: 0.04em;
  cursor: pointer;
}

.icon-btn,
.expand-btn,
.attach-btn,
.new-chat {
  border: 0;
  background: transparent;
  cursor: pointer;
}

.icon-btn,
.expand-btn {
  width: 32px;
  height: 32px;
  border-radius: 8px;
  color: #666;
}

.expand-btn {
  position: absolute;
  left: 8px;
  top: 12px;
  z-index: 2;
  background: #fff;
  border: 1px solid #e5e5e5;
}

.new-chat {
  margin: 4px 12px 12px;
  height: 40px;
  border-radius: 999px;
  border: 1px solid #dbe3ff;
  background: #eef2ff;
  color: #3b5bdb;
  font-weight: 600;
}

.conv-wrap {
  flex: 1;
  min-height: 0;
  overflow: auto;
  padding: 0 8px;
}

.sider-foot {
  border-top: 1px solid #f0f0f0;
  padding: 12px 14px;
  font-size: 13px;
  color: #555;
}

.chat-main {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  position: relative;
}

.msg-area {
  flex: 1;
  overflow: auto;
  padding: 24px 16px 12px;
}

.welcome-wrap {
  max-width: 720px;
  margin: 12vh auto 0;
}

.bubble-row {
  max-width: 820px;
  margin: 0 auto 16px;
}

.att-row {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 6px;
  &.end {
    justify-content: flex-end;
  }
}

.att-chip {
  font-size: 12px;
  color: #3b5bdb;
  background: #eef2ff;
  border-radius: 8px;
  padding: 4px 8px;
  text-decoration: none;
}

.composer {
  max-width: 820px;
  width: 100%;
  margin: 0 auto;
  padding: 8px 16px 20px;
}

.attach-btn {
  font-size: 18px;
  line-height: 1;
  padding: 4px 6px;
}
</style>
