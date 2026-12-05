<script setup lang="ts">
import {
  BulbOutlined,
  CloudUploadOutlined,
  CommentOutlined,
  FireOutlined,
  LinkOutlined,
  MenuFoldOutlined,
  MenuOutlined,
  MessageOutlined,
  PlusOutlined,
  ReadOutlined,
} from '@antdv-next/icons'
import type {
  AttachmentsProps,
  BubbleItemType,
  ConversationItemType,
  PromptsClickInfo,
  PromptsProps,
  SenderRef,
} from '@antdv-next/x'
import {
  Attachments,
  BubbleList,
  Conversations,
  FileCard,
  Prompts,
  Sender,
  Welcome,
  XProvider,
} from '@antdv-next/x'
import { XMarkdown } from '@antdv-next/x-markdown'
import { Badge, Button, Flex, message as antMessage, theme } from 'antdv-next'
import { computed, h, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import * as chatApi from '@/api/chat'
import * as fileApi from '@/api/file'
import { getToken } from '@/lib/auth-token'
import { http } from '@/lib/http'
import { useUserStore } from '@/stores/user'
import { uploadMultipartFile } from '@light/shared/file-upload'

import ChatUserSpace from './components/chat-user-space.vue'

const router = useRouter()
const userStore = useUserStore()
const { token } = theme.useToken()

const MOBILE_MQ = '(max-width: 768px)'
const isMobile = ref(false)
/** 侧栏是否展开；桌面默认开，移动端默认关（抽屉）。 */
const siderOpen = ref(true)
let mobileMql: MediaQueryList | null = null

const sessions = ref<any[]>([])
const activeKey = ref<string>('')
const messages = ref<any[]>([])
const inputValue = ref('')
const sending = ref(false)
const attachmentsOpen = ref(false)
/** 附件列表；字段对齐 Attachments/UploadFile，另挂 fileId 供发送。 */
const fileItems = ref<any[]>([])
const abortCtrl = ref<AbortController | null>(null)
const listRef = ref<{ scrollTo?: (opt: any) => void } | null>(null)
const senderRef = ref<SenderRef>()

const accept =
  '.jpg,.jpeg,.png,.gif,.webp,.txt,.md,.pdf,image/jpeg,image/png,image/gif,image/webp,text/plain,text/markdown,application/pdf'
const maxCount = 6

const conversationItems = computed(() =>
  sessions.value.map((s) => {
    const updated = s.updated_at ? new Date(String(s.updated_at).replace(' ', 'T')) : new Date()
    const today = new Date()
    const isToday =
      updated.getFullYear() === today.getFullYear() &&
      updated.getMonth() === today.getMonth() &&
      updated.getDate() === today.getDate()
    return {
      key: String(s.id),
      label: s.title || '新对话',
      group: isToday ? '今天' : '更早',
    } satisfies ConversationItemType
  }),
)

/**
 * 将消息转成 BubbleList items；附件放进 extraInfo 供 role.header 渲染 FileCard。
 * AI 流式中 status=updating，供 XMarkdown hasNextChunk 使用。
 */
const bubbleItems = computed<BubbleItemType[]>(() =>
  messages.value.map((m) => {
    const isUser = m.role === 'user'
    const streaming = Boolean(m._streaming)
    return {
      key: m.id || m._key,
      role: isUser ? 'user' : 'ai',
      content: m.content || '',
      loading: Boolean(m._loading),
      streaming,
      status: streaming ? 'updating' : 'success',
      extraInfo: {
        attachments: (m.attachments || []).map((att: any) => ({
          uid: String(att.file_id || att.name),
          name: att.name || '附件',
          url: att.url || undefined,
          byte: Number(att.size || 0) || undefined,
          type: att.content_type || undefined,
        })),
      },
    }
  }),
)

/**
 * 角色配置：AI 用 XMarkdown 渲染（含流式），用户侧附件挂 header。
 */
const roleConfig = computed(() => ({
  user: (data: BubbleItemType) => {
    const atts = (data.extraInfo?.attachments || []) as any[]
    return {
      placement: 'end' as const,
      variant: 'filled' as const,
      header:
        atts.length > 0
          ? () =>
              h(FileCard.List, {
                size: 'small',
                overflow: 'scrollX',
                removable: false,
                items: atts.map((a) => ({
                  name: a?.name || '附件',
                  src: a?.url,
                  byte: typeof a?.byte === 'number' ? a.byte : undefined,
                  type: a?.type,
                })),
              })
          : undefined,
    }
  },
  ai: {
    placement: 'start' as const,
    variant: 'filled' as const,
    styles: {
      content: { maxWidth: '100%', overflow: 'auto' },
    },
    contentRender: (content: unknown, info: { status?: string }) => {
      // 1. 兜底空内容，避免流式首包前 XMarkdown 收到 undefined
      const md = typeof content === 'string' ? content : String(content ?? '')
      // 2. 按 Bubble status 驱动流式尾巴/动画（对齐官方 independent 样板）
      const hasNextChunk = info?.status === 'updating'
      return h(XMarkdown, {
        content: md,
        className: 'x-markdown-light chat-bubble-md',
        paragraphTag: 'div',
        streaming: {
          hasNextChunk,
          enableAnimation: true,
          tail: hasNextChunk,
        },
      })
    },
  },
}))

const canSend = computed(() => {
  if (sending.value) return false
  const text = inputValue.value.trim()
  const files = fileItems.value.filter((f) => f.status === 'done')
  const uploading = fileItems.value.some((f) => f.status === 'uploading')
  if (uploading) return false
  return Boolean(text) || files.length > 0
})

/** 输入区上方快捷提示（官方 wrap 用法）。 */
const senderPrompts = computed(
  () =>
    [
      {
        key: 's1',
        icon: h(FireOutlined, { style: { color: '#ff4d4f' } }),
        description: '总结这段文档要点',
      },
      {
        key: 's2',
        icon: h(ReadOutlined, { style: { color: '#1677ff' } }),
        description: '解释一个技术概念',
      },
      {
        key: 's3',
        icon: h(BulbOutlined, { style: { color: '#faad14' } }),
        description: '给我三个改进建议',
      },
    ] as PromptsProps['items'],
)

/**
 * 滚动消息列表到底部。
 */
function scrollBottom() {
  nextTick(() => {
    listRef.value?.scrollTo?.({ top: 'bottom', behavior: 'smooth' })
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
 * 同步视口：进入移动端时收起侧栏，回到桌面时展开。
 */
function syncViewport() {
  const mobile = window.matchMedia(MOBILE_MQ).matches
  const wasMobile = isMobile.value
  isMobile.value = mobile
  if (mobile && !wasMobile) siderOpen.value = false
  if (!mobile && wasMobile) siderOpen.value = true
}

function closeSiderIfMobile() {
  if (isMobile.value) siderOpen.value = false
}

/**
 * 新建空会话（仅本地清空，真正创建在首次发送）。
 */
function newChat() {
  if (sending.value) {
    antMessage.warning('请等待当前回复结束')
    return
  }
  activeKey.value = ''
  messages.value = []
  inputValue.value = ''
  fileItems.value = []
  attachmentsOpen.value = false
  closeSiderIfMobile()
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
  closeSiderIfMobile()
}

/**
 * 删除会话。
 */
async function removeSession(id: string) {
  await chatApi.deleteChatSession(id)
  if (activeKey.value === id) newChat()
  await loadSessions()
}

function sessionMenu(item: ConversationItemType) {
  return {
    items: [{ key: 'delete', label: '删除', danger: true }],
    onClick: () => removeSession(String(item.key)),
  }
}

/** 释放附件上的 blob 预览地址。 */
function revokeBlobUrl(url?: string) {
  if (url && String(url).startsWith('blob:')) {
    URL.revokeObjectURL(url)
  }
}

/**
 * 自定义分片上传到门户文件接口；预览优先本地 blob，完成后再换可访问 download_url。
 */
async function customUpload(options: any) {
  // 1. 定位/创建列表项，补 originFileObj + blob 预览，避免 FileCard 裂图
  const file = options.file as File
  const uid = options.file?.uid || `${Date.now()}`
  const list = [...(fileItems.value || [])]
  const idx = list.findIndex((f) => f.uid === uid)
  const patch = (partial: Record<string, any>) => {
    const next = [...(fileItems.value || [])]
    const i = next.findIndex((f) => f.uid === uid)
    if (i >= 0) next[i] = { ...next[i], ...partial }
    fileItems.value = next
  }
  if (idx < 0) {
    fileItems.value = [
      ...list,
      {
        uid,
        name: file.name,
        size: file.size,
        type: file.type,
        status: 'uploading',
        percent: 0,
        originFileObj: file,
        url: URL.createObjectURL(file),
      },
    ]
  } else {
    const cur = list[idx]
    const nextPatch: Record<string, any> = {
      status: 'uploading',
      percent: 0,
      originFileObj: cur?.originFileObj || file,
    }
    if (!cur?.url) {
      nextPatch.url = URL.createObjectURL(file)
    }
    patch(nextPatch)
  }

  // 2. 分片上传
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

    // 3. 换可访问地址（私有桶预签名）；失败则保留 blob，不写不可用的公开 URL
    let previewUrl = fileItems.value.find((f) => f.uid === uid)?.url as string | undefined
    try {
      const dl = await fileApi.getFileDownloadUrl(done.id)
      const remote = String(dl?.download_url || '').trim()
      if (remote) {
        revokeBlobUrl(previewUrl)
        previewUrl = remote
      }
    } catch {
      // 预览仍可用本地 blob
    }

    patch({
      status: 'done',
      percent: 100,
      response: done,
      fileId: done.id,
      url: previewUrl,
    })
    options.onSuccess?.(done)
  } catch (e: any) {
    patch({ status: 'error' })
    options.onError?.(e)
    antMessage.error(e?.message || '上传失败')
  }
}

/**
 * 粘贴文件时打开附件面板并走同一上传链路。
 */
function onPasteFile(files: FileList) {
  attachmentsOpen.value = true
  for (const f of Array.from(files || [])) {
    customUpload({ file: Object.assign(f, { uid: `${Date.now()}-${f.name}` }) })
  }
}

/**
 * 发送消息（含附件 file_ids）。
 */
async function onSubmit(text?: string) {
  if (!canSend.value) return
  const content = (text ?? inputValue.value).trim()
  const readyFiles = (fileItems.value || []).filter((f: any) => f.status === 'done' && f.fileId)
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
    attachments: snapshotFiles.map((f: any) => ({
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
      fileIds: snapshotFiles.map((f: any) => String(f.fileId)),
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
      onError: async (msg, data) => {
        const m = messages.value.find((x) => x._key === asstKey)
        if (m) {
          m._loading = false
          m._streaming = false
          if (!m.content) m.content = `（${msg}）`
        }
        if (data?.session_id) {
          activeKey.value = data.session_id
        }
        await loadSessions()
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

/**
 * 点击 Prompts：分组项忽略，叶子项直接发送。
 */
function onPromptClick(info: PromptsClickInfo) {
  const data = info.data as {
    label?: unknown
    description?: unknown
    children?: unknown[]
  }
  if (data.children?.length) return
  const text = String(data.description || data.label || '').trim()
  if (!text) return
  inputValue.value = text
  void onSubmit(text)
}

function goHome() {
  router.push('/home')
}

/** 与官方 with-sender 一致的占位文案。 */
const attachmentPlaceholder: AttachmentsProps['placeholder'] = (type) =>
  type === 'drop'
    ? { title: '将文件拖到此处' }
    : {
        title: '上传文件',
        description: '点击或拖拽文件到此区域上传',
      }

/**
 * Attachments @change：同步列表；为新文件生成 blob 预览，并保留上传写入的 fileId。
 */
function onAttachmentsChange(info: { file?: any; fileList: any[] }) {
  // 1. 先记住旧项，便于合并 fileId / blob url
  const prev = new Map((fileItems.value || []).map((f) => [String(f.uid), f]))
  const changed = info.file

  // 2. 按官方 with-sender：新选中且带 originFileObj 时用本地 blob 作预览
  fileItems.value = (info.fileList || []).map((item) => {
    const old = prev.get(String(item.uid))
    let next = { ...item }
    if (old) {
      next = {
        ...next,
        fileId: next.fileId ?? old.fileId,
        response: next.response ?? old.response,
        percent: next.percent ?? old.percent,
        status: next.status || old.status,
        originFileObj: next.originFileObj || old.originFileObj,
        url: next.url || old.url,
      }
    }

    const isChanged =
      changed &&
      String(changed.uid) === String(item.uid) &&
      changed.status !== 'removed' &&
      item.originFileObj
    if (isChanged && !String(next.url || '').startsWith('blob:') && !next.fileId) {
      revokeBlobUrl(next.url)
      next.url = URL.createObjectURL(item.originFileObj)
    }
    return next
  })

  // 3. 被移除的项释放 blob，避免泄漏
  const keep = new Set((info.fileList || []).map((f) => String(f.uid)))
  for (const [uid, old] of prev) {
    if (!keep.has(uid)) revokeBlobUrl(old.url)
  }
}

onMounted(async () => {
  // 1. 监听视口，移动端默认抽屉收起
  syncViewport()
  mobileMql = window.matchMedia(MOBILE_MQ)
  mobileMql.addEventListener('change', syncViewport)
  // 2. 刷新门户用户资料（侧栏用户区）
  userStore.hydrateFromStorage()
  try {
    await userStore.refreshProfile()
  } catch {
    // 本地缓存仍可展示
  }
  // 3. 拉会话列表
  await loadSessions()
})

onBeforeUnmount(() => {
  mobileMql?.removeEventListener('change', syncViewport)
  for (const f of fileItems.value || []) {
    revokeBlobUrl(f.url)
  }
})

watch(activeKey, (v) => {
  // 发送过程中由 SSE 回调维护本地消息，避免中途 loadMessages 冲掉流式内容
  if (v && !sending.value) void loadMessages(v)
})
</script>

<template>
  <XProvider>
    <div
      class="chat-layout"
      :class="{ 'sider-open': siderOpen, 'is-mobile': isMobile }"
    >
      <div
        v-if="isMobile && siderOpen"
        class="chat-mask"
        @click="siderOpen = false"
      />

      <aside class="chat-sider">
        <Flex class="chat-logo" align="center" justify="space-between">
          <Button type="text" class="brand-btn" @click="goHome">
            <template #icon><CommentOutlined /></template>
            LIGHT
          </Button>
          <Button
            type="text"
            :icon="h(isMobile ? MessageOutlined : MenuFoldOutlined)"
            :title="isMobile ? '关闭' : '收起侧栏'"
            @click="siderOpen = false"
          />
        </Flex>

        <Conversations
          class="chat-conversations"
          :active-key="activeKey || undefined"
          :items="conversationItems"
          groupable
          :creation="{ onClick: newChat }"
          :menu="sessionMenu"
          :styles="{ item: { paddingInline: '8px' } }"
          @active-change="onActiveChange"
        />

        <div class="chat-sider-foot">
          <ChatUserSpace />
        </div>
      </aside>

      <main class="chat-main">
        <Flex class="chat-topbar" align="center" justify="space-between">
          <Button
            type="text"
            :icon="h(MenuOutlined)"
            title="打开侧栏"
            @click="siderOpen = true"
          />
          <Button type="text" :icon="h(PlusOutlined)" title="新对话" @click="newChat" />
        </Flex>

        <div class="chat-list">
          <BubbleList
            v-if="bubbleItems.length"
            :key="activeKey || 'new'"
            ref="listRef"
            class="chat-bubble-list"
            :items="bubbleItems"
            :role="roleConfig"
            auto-scroll
            :styles="{
              root: { width: '100%', height: '100%' },
            }"
          />

          <div v-else class="chat-placeholder">
            <Welcome
              class="chat-welcome"
              variant="borderless"
              title="你好，我是 LIGHT"
              description="基于知识库与多模态附件的对话助手，今天想做什么？"
              :icon="
                h(CommentOutlined, {
                  style: { fontSize: '32px', color: token.colorPrimary },
                })
              "
            />
          </div>
        </div>

        <Flex vertical :gap="12" align="center" class="chat-composer">
          <Prompts
            v-if="!bubbleItems.length && !attachmentsOpen"
            class="chat-sender-prompts"
            :items="senderPrompts"
            wrap
            :styles="{
              item: { paddingBlock: '6px', paddingInline: '12px' },
            }"
            @item-click="onPromptClick"
          />

          <Sender
            ref="senderRef"
            v-model:value="inputValue"
            class="chat-sender"
            :loading="sending"
            placeholder="输入消息，或粘贴/上传附件…"
            :auto-size="{ minRows: 2, maxRows: 8 }"
            @submit="onSubmit"
            @cancel="onCancel"
            @paste-file="onPasteFile"
          >
            <template #header>
              <Sender.Header
                title="附件"
                :open="attachmentsOpen"
                :styles="{ content: { padding: 0 } }"
                @open-change="(v: boolean) => (attachmentsOpen = v)"
              >
                <Attachments
                  :items="fileItems"
                  :max-count="maxCount"
                  :accept="accept"
                  multiple
                  overflow="scrollX"
                  :placeholder="attachmentPlaceholder"
                  :custom-request="customUpload"
                  :get-drop-container="() => senderRef?.nativeElement"
                  :classes="{ file: 'antd-file-card-file-small' }"
                  @change="onAttachmentsChange"
                >
                  <template #placeholder-icon>
                    <CloudUploadOutlined />
                  </template>
                </Attachments>
              </Sender.Header>
            </template>
            <template #prefix>
              <Badge :dot="(fileItems?.length || 0) > 0 && !attachmentsOpen">
                <Button :icon="h(LinkOutlined)" @click="attachmentsOpen = !attachmentsOpen" />
              </Badge>
            </template>
          </Sender>
        </Flex>
      </main>
    </div>
  </XProvider>
</template>

<style scoped lang="less">
.chat-layout {
  display: flex;
  width: 100%;
  max-width: 100%;
  height: 100dvh;
  overflow: hidden;
  background: var(--ant-color-bg-container, #fff);
  box-sizing: border-box;
}

.chat-mask {
  position: fixed;
  inset: 0;
  z-index: 90;
  background: rgba(0, 0, 0, 0.45);
}

.chat-sider {
  width: 280px;
  flex-shrink: 0;
  display: flex;
  flex-direction: column;
  padding: 0 12px;
  box-sizing: border-box;
  overflow: hidden;
  background: color-mix(in srgb, var(--ant-color-bg-layout, #f5f5f5) 50%, transparent);
  border-inline-end: 1px solid var(--ant-color-border-secondary, #f0f0f0);
  transition:
    width 0.2s ease,
    padding 0.2s ease,
    border-color 0.2s ease,
    transform 0.2s ease;
}

/* 桌面：收起时占位归零，避免负 margin 撑出横向滚动 */
.chat-layout:not(.sider-open):not(.is-mobile) .chat-sider {
  width: 0;
  padding: 0;
  border-inline-end-color: transparent;
  pointer-events: none;
}

.chat-logo {
  margin: 20px 0 12px;
  padding-inline: 4px;
  flex-shrink: 0;
}

.brand-btn {
  font-weight: 700;
  font-size: 16px;
  letter-spacing: 0.04em;
}

.chat-conversations {
  flex: 1;
  min-height: 0;
  min-width: 0;
  overflow: auto;
  padding: 0;
}

.chat-sider-foot {
  border-top: 1px solid var(--ant-color-border-secondary, #f0f0f0);
  min-height: 52px;
  padding: 8px 4px;
  flex-shrink: 0;
  display: flex;
  align-items: center;
  width: 100%;
  box-sizing: border-box;
}

.chat-main {
  flex: 1;
  min-width: 0;
  max-width: 100%;
  display: flex;
  flex-direction: column;
  position: relative;
  box-sizing: border-box;
  overflow: hidden;
}

.chat-topbar {
  display: none;
  flex-shrink: 0;
  padding: 4px 8px;
  box-sizing: border-box;
}

/* 桌面收起侧栏时显示顶栏开关 */
.chat-layout:not(.sider-open):not(.is-mobile) .chat-topbar {
  display: flex;
}

.chat-list {
  flex: 1;
  min-height: 0;
  min-width: 0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
  align-items: stretch;
  width: 100%;
  box-sizing: border-box;
}

/* 列表铺满主栏，滚动条贴右缘；气泡内容居中限宽 */
.chat-bubble-list {
  flex: 1;
  min-height: 0;
  width: 100%;
  height: 100%;
}

.chat-list :deep([class*='bubble-list-scroll-content']) {
  width: 100%;
  max-width: 840px;
  margin-inline: auto;
  padding-block: 12px;
  padding-inline: 16px;
  box-sizing: border-box;
}

/* 覆盖 BubbleList 内置滚动条（cssinjs 默认 8px + tertiary，偏突兀） */
.chat-list :deep([class*='bubble-list-scroll-box']) {
  scrollbar-width: thin !important;
  scrollbar-color: rgba(0, 0, 0, 0.14) transparent !important;
}

.chat-list :deep([class*='bubble-list-scroll-box'])::-webkit-scrollbar {
  width: 4px !important;
  height: 4px !important;
  background: transparent !important;
}

.chat-list :deep([class*='bubble-list-scroll-box'])::-webkit-scrollbar-track {
  background: transparent !important;
}

.chat-list :deep([class*='bubble-list-scroll-box'])::-webkit-scrollbar-thumb {
  border-radius: 999px !important;
  background: rgba(0, 0, 0, 0.14) !important;
}

.chat-list :deep([class*='bubble-list-scroll-box'])::-webkit-scrollbar-thumb:hover {
  background: rgba(0, 0, 0, 0.28) !important;
}

.chat-placeholder {
  flex: 1;
  width: 100%;
  max-width: 840px;
  min-width: 0;
  min-height: 0;
  box-sizing: border-box;
  margin: auto;
  padding: 12px 16px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.chat-welcome,
.chat-sender-prompts {
  width: 100%;
  max-width: 840px;
  min-width: 0;
}

.chat-composer {
  width: 100%;
  max-width: 100%;
  min-width: 0;
  padding: 8px 16px 16px;
  box-sizing: border-box;
}

.chat-sender {
  width: 100%;
  max-width: 840px;
  min-width: 0;
}

.chat-bubble-md {
  font-size: 14px;
  line-height: 1.7;
  word-break: break-word;
}

.chat-bubble-md :deep(pre) {
  max-width: 100%;
  overflow-x: auto;
}

@media (max-width: 768px) {
  .chat-topbar {
    display: flex;
  }

  .chat-sider {
    position: fixed;
    inset-block: 0;
    inset-inline-start: 0;
    z-index: 100;
    width: min(280px, 85vw);
    height: 100dvh;
    background: var(--ant-color-bg-container, #fff);
    box-shadow: 8px 0 24px rgba(0, 0, 0, 0.08);
    transform: translateX(-105%);
    border-inline-end: 1px solid var(--ant-color-border-secondary, #f0f0f0);
  }

  .chat-layout.sider-open .chat-sider {
    transform: translateX(0);
  }

  .chat-list :deep([class*='bubble-list-scroll-content']),
  .chat-placeholder {
    padding-inline: 12px;
  }

  .chat-composer {
    padding-inline: 12px;
    padding-bottom: calc(12px + env(safe-area-inset-bottom, 0px));
  }
}
</style>
