<script setup lang="ts">
/**
 * 门户对话页：纯 shadcn-vue AI Elements，无 antd / 旧样式。
 */
import {
  ArrowUpIcon,
  FileTextIcon,
  Loader2Icon,
  MenuIcon,
  MessageCircleIcon,
  PlusIcon,
  SquareIcon,
  XIcon,
} from '@lucide/vue'
import { useFileDialog } from '@vueuse/core'
import { message, Modal } from 'antdv-next'
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'

import * as chatApi from '@/api/chat'
import * as fileApi from '@/api/file'
import {
  Attachment,
  AttachmentAction,
  AttachmentActions,
  AttachmentContent,
  AttachmentDescription,
  AttachmentMedia,
  AttachmentTitle,
} from '@/components/ui/attachment'
import { Bubble, BubbleContent } from '@/components/ui/bubble'
import { Button } from '@/components/ui/button'
import {
  Empty,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from '@/components/ui/empty'
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupTextarea,
} from '@/components/ui/input-group'
import { Message, MessageContent } from '@/components/ui/message'
import { Sheet, SheetContent } from '@/components/ui/sheet'
import { Tooltip, TooltipContent, TooltipProvider, TooltipTrigger } from '@/components/ui/tooltip'
import { getToken } from '@/lib/auth-token'
import { http } from '@/lib/http'
import { useUserStore } from '@/stores/user'
import { uploadMultipartFile } from '@light/shared/file-upload'

import type { ChatCitation } from '@/api/chat'

import ChatAiActions from './components/chat-ai-actions.vue'
import ChatMarkdown from './components/chat-markdown.vue'
import ChatSidebar from './components/chat-sidebar.vue'
import ChatSourcesPill from './components/chat-sources-pill.vue'
import ChatUserActions from './components/chat-user-actions.vue'

const router = useRouter()
const userStore = useUserStore()

const MOBILE_MQ = '(max-width: 768px)'
const isMobile = ref(false)
/** 侧栏：桌面折叠 / 移动端 Sheet */
const siderOpen = ref(true)
let mobileMql: MediaQueryList | null = null

const sessions = ref<any[]>([])
const activeKey = ref('')
const messages = ref<any[]>([])
const inputValue = ref('')
const sending = ref(false)
/** 附件列表；另挂 fileId 供发送。 */
const fileItems = ref<any[]>([])
const abortCtrl = ref<AbortController | null>(null)
const listRef = ref<HTMLElement | null>(null)

const accept =
  '.jpg,.jpeg,.png,.gif,.webp,.txt,.md,.pdf,image/jpeg,image/png,image/gif,image/webp,text/plain,text/markdown,application/pdf'
const maxCount = 6

type SessionItem = { key: string; label: string; group: string }

/** 会话 ID 一律按十进制字符串处理，禁止 Number 化丢精度 */
function normalizeSessionId(id: unknown): string {
  const s = String(id ?? '').trim()
  if (!/^\d{1,20}$/.test(s)) return ''
  return s
}

const conversationItems = computed(() =>
  sessions.value
    .map((s) => {
      const key = normalizeSessionId(s?.id)
      if (!key) return null
      const updated = s.updated_at ? new Date(String(s.updated_at).replace(' ', 'T')) : new Date()
      const today = new Date()
      const isToday =
        updated.getFullYear() === today.getFullYear() &&
        updated.getMonth() === today.getMonth() &&
        updated.getDate() === today.getDate()
      return {
        key,
        label: s.title || '新对话',
        group: isToday ? '今天' : '更早',
      } satisfies SessionItem
    })
    .filter((x): x is SessionItem => Boolean(x)),
)

const groupedSessions = computed(() => {
  const map = new Map<string, SessionItem[]>()
  for (const item of conversationItems.value) {
    const list = map.get(item.group) || []
    list.push(item)
    map.set(item.group, list)
  }
  return [...map.entries()] as [string, SessionItem[]][]
})

const canSend = computed(() => {
  if (sending.value) return false
  const text = inputValue.value.trim()
  const files = fileItems.value.filter((f) => f.status === 'done')
  const uploading = fileItems.value.some((f) => f.status === 'uploading')
  if (uploading) return false
  return Boolean(text) || files.length > 0
})

const desktopSiderOpen = computed(() => !isMobile.value && siderOpen.value)

function scrollBottom() {
  nextTick(() => {
    const el = listRef.value
    if (!el) return
    el.scrollTo({ top: el.scrollHeight, behavior: 'smooth' })
  })
}

async function loadSessions() {
  const data = await chatApi.pageChatSessions(1, 50)
  sessions.value = data?.items || []
}

async function loadMessages(sessionId: string) {
  if (!sessionId) {
    messages.value = []
    return
  }
  const data = await chatApi.pageChatMessages(sessionId, 1, 100)
  messages.value = (data?.items || []).map((m: any) => ({
    ...m,
    _key: m.id,
    _citations: Array.isArray(m.citations) ? m.citations : [],
  }))
  scrollBottom()
}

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

function newChat() {
  if (sending.value) {
    message.warning('请等待当前回复结束')
    return
  }
  activeKey.value = ''
  messages.value = []
  inputValue.value = ''
  fileItems.value = []
  closeSiderIfMobile()
}

async function onActiveChange(key: string) {
  if (sending.value) {
    message.warning('请等待当前回复结束')
    return
  }
  activeKey.value = key
  await loadMessages(key)
  closeSiderIfMobile()
}

function removeSession(id: string) {
  // 1. 入参固化为字符串 ID，避免异步后串台 / 精度丢失
  const sid = normalizeSessionId(id)
  if (!sid) {
    message.error('会话 ID 无效')
    return
  }
  Modal.confirm({
    title: '删除对话？',
    content: '删除后不可恢复，该会话下的消息与附件索引也会清除。',
    okText: '删除',
    okType: 'danger',
    cancelText: '取消',
    onOk: async () => {
      try {
        await chatApi.deleteChatSession(sid)
        if (activeKey.value === sid) newChat()
        await loadSessions()
        message.success('已删除')
      } catch (e: any) {
        message.error(e?.message || '删除失败')
        throw e
      }
    },
  })
}

function revokeBlobUrl(url?: string) {
  if (url && String(url).startsWith('blob:')) {
    URL.revokeObjectURL(url)
  }
}

/**
 * 分片上传；预览优先本地 blob，完成后再换 download_url。
 */
async function customUpload(file: File) {
  // 1. 写入列表项 + blob 预览
  const id = `${Date.now()}-${file.name}`
  fileItems.value = [
    ...(fileItems.value || []),
    {
      uid: id,
      name: file.name,
      size: file.size,
      type: file.type,
      status: 'uploading',
      percent: 0,
      originFileObj: file,
      url: URL.createObjectURL(file),
    },
  ]
  const patch = (partial: Record<string, any>) => {
    const next = [...(fileItems.value || [])]
    const i = next.findIndex((f) => f.uid === id)
    if (i >= 0) next[i] = { ...next[i], ...partial }
    fileItems.value = next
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

    // 3. 换可访问地址
    let previewUrl = fileItems.value.find((f) => f.uid === id)?.url as string | undefined
    try {
      const dl = await fileApi.getFileDownloadUrl(done.id)
      const remote = String(dl?.download_url || '').trim()
      if (remote) {
        revokeBlobUrl(previewUrl)
        previewUrl = remote
      }
    } catch {
      // 保留 blob
    }

    patch({
      status: 'done',
      percent: 100,
      response: done,
      fileId: done.id,
      url: previewUrl,
    })
  } catch (e: any) {
    patch({ status: 'error' })
    message.error(e?.message || '上传失败')
  }
}

const fileDialog = useFileDialog({
  multiple: true,
  accept,
  reset: true,
})

fileDialog.onChange((selected) => {
  if (!selected) return
  const room = maxCount - fileItems.value.length
  for (const f of Array.from(selected).slice(0, Math.max(0, room))) {
    void customUpload(f)
  }
})

function removeFile(uid: string) {
  const next = []
  for (const f of fileItems.value || []) {
    if (String(f.uid) === uid) revokeBlobUrl(f.url)
    else next.push(f)
  }
  fileItems.value = next
}

function onPasteFile(ev: ClipboardEvent) {
  const files = Array.from(ev.clipboardData?.files || [])
  if (!files.length) return
  ev.preventDefault()
  const room = maxCount - fileItems.value.length
  for (const f of files.slice(0, Math.max(0, room))) {
    void customUpload(f)
  }
}

function isTempMsgId(id: unknown) {
  const s = String(id || '')
  return !s || s.startsWith('u-') || s.startsWith('a-')
}

/**
 * 发起助手流式回复（不重复插入用户气泡）。
 */
async function streamAssistantReply(opts: {
  content: string
  fileIds?: string[]
  reuseUserMsgId?: string
  userKey?: string
  asstKey?: string
}) {
  const asstKey = opts.asstKey || `a-${Date.now()}`
  // 1. 插入助手占位
  messages.value.push({
    id: asstKey,
    _key: asstKey,
    role: 'assistant',
    content: '',
    _loading: true,
    _streaming: true,
  })
  scrollBottom()

  // 2. SSE 流式拉取
  sending.value = true
  const ctrl = new AbortController()
  abortCtrl.value = ctrl
  try {
    await chatApi.streamChatCompletions({
      sessionId: activeKey.value || undefined,
      message: opts.content,
      fileIds: opts.fileIds || [],
      reuseUserMsgId: opts.reuseUserMsgId,
      signal: ctrl.signal,
      onSources: (items) => {
        const m = messages.value.find((x) => x._key === asstKey)
        if (!m) return
        m._citations = items || []
      },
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
        if (data.user_msg_id && opts.userKey) {
          const um = messages.value.find((x) => x._key === opts.userKey)
          if (um) um.id = data.user_msg_id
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
        message.error(msg)
      },
    })
  } catch (e: any) {
    if (e?.name !== 'AbortError') {
      message.error(e?.message || '发送失败')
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

async function onSubmit(text?: string) {
  if (!canSend.value) return
  const content = (text ?? inputValue.value).trim()
  const readyFiles = (fileItems.value || []).filter((f: any) => f.status === 'done' && f.fileId)
  if (!content && readyFiles.length === 0) return

  inputValue.value = ''
  const snapshotFiles = [...readyFiles]
  fileItems.value = []

  const userKey = `u-${Date.now()}`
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

  await streamAssistantReply({
    content,
    fileIds: snapshotFiles.map((f: any) => String(f.fileId)),
    userKey,
  })
}

/** 用户消息编辑：回填输入框，便于改完再发 */
function onUserEdit(m: any) {
  inputValue.value = String(m.content || '')
  message.success('已填入输入框，可修改后发送')
}

async function onAiRegenerate(m: any) {
  if (sending.value) {
    message.warning('请等待当前回复结束')
    return
  }
  const key = String(m.id || m._key)
  const idx = messages.value.findIndex((x) => String(x.id || x._key) === key)
  if (idx < 0) return

  // 1. 找到紧邻的上一条用户消息
  let userMsg: any = null
  for (let i = idx - 1; i >= 0; i--) {
    if (messages.value[i].role === 'user') {
      userMsg = messages.value[i]
      break
    }
  }
  if (!userMsg) {
    message.warning('找不到对应的用户消息')
    return
  }
  const reuseUserMsgId = String(userMsg.id || '')
  if (isTempMsgId(reuseUserMsgId)) {
    message.warning('用户消息尚未落库，请稍后再试')
    return
  }
  if (!activeKey.value) {
    message.warning('会话未就绪')
    return
  }

  // 2. 去掉本条 AI 及之后内容，再流式重答
  messages.value = messages.value.slice(0, idx)
  await streamAssistantReply({
    content: String(userMsg.content || ''),
    reuseUserMsgId,
  })
}

function onAiFeedback(m: any, value: 'like' | 'dislike' | 'default') {
  m._feedback = value
}

function citationsOf(m: any): ChatCitation[] {
  const items = (m?._citations || m?.citations || []) as ChatCitation[]
  return Array.isArray(items) ? items : []
}

function setSourcesOpen(m: any, open: boolean) {
  m._sourcesOpen = open
}

/** 展开/收起回答下方 Sources */
function onAiSources(m: any) {
  const items = citationsOf(m)
  if (!items.length) {
    message.info('本轮未命中知识库')
    return
  }
  setSourcesOpen(m, !m._sourcesOpen)
}

function onCancel() {
  abortCtrl.value?.abort()
  sending.value = false
}

function onComposerKeydown(ev: KeyboardEvent) {
  if (ev.key === 'Enter' && !ev.shiftKey) {
    ev.preventDefault()
    if (canSend.value) void onSubmit()
  }
}

function goHome() {
  router.push('/home')
}

onMounted(async () => {
  // 1. 监听视口
  syncViewport()
  mobileMql = window.matchMedia(MOBILE_MQ)
  mobileMql.addEventListener('change', syncViewport)
  // 2. 用户资料
  userStore.hydrateFromStorage()
  try {
    await userStore.refreshProfile()
  } catch {
    // 本地缓存仍可展示
  }
  // 3. 会话列表
  await loadSessions()
})

onBeforeUnmount(() => {
  mobileMql?.removeEventListener('change', syncViewport)
  for (const f of fileItems.value || []) {
    revokeBlobUrl(f.url)
  }
})

watch(activeKey, (v) => {
  if (v && !sending.value) void loadMessages(v)
})
</script>

<template>
  <TooltipProvider>
    <div class="chat-ai flex h-dvh w-full overflow-hidden bg-background text-foreground">
      <!-- 桌面侧栏 -->
      <aside
        class="hidden shrink-0 flex-col border-r border-sidebar-border transition-[width] duration-200 md:flex"
        :class="desktopSiderOpen ? 'w-[280px]' : 'w-0 overflow-hidden border-0'"
      >
        <ChatSidebar
          v-if="desktopSiderOpen"
          :groups="groupedSessions"
          :active-key="activeKey"
          @home="goHome"
          @close="siderOpen = false"
          @create="newChat"
          @select="onActiveChange"
          @remove="removeSession"
        />
      </aside>

      <!-- 移动端侧栏 Sheet -->
      <Sheet
        :open="isMobile && siderOpen"
        @update:open="(v: boolean) => (siderOpen = v)"
      >
        <SheetContent side="left" class="w-[min(280px,85vw)] p-0" :show-close-button="false">
          <ChatSidebar
            :groups="groupedSessions"
            :active-key="activeKey"
            is-mobile
            @home="goHome"
            @close="siderOpen = false"
            @create="newChat"
            @select="onActiveChange"
            @remove="removeSession"
          />
        </SheetContent>
      </Sheet>

      <main class="relative flex min-w-0 flex-1 flex-col overflow-hidden">
        <header
          class="flex shrink-0 items-center justify-between border-b border-border px-2 py-1.5 md:border-0"
          :class="desktopSiderOpen ? 'md:hidden' : ''"
        >
          <Button
            variant="ghost"
            size="icon-sm"
            aria-label="打开侧栏"
            @click="siderOpen = true"
          >
            <MenuIcon />
          </Button>
          <Button variant="ghost" size="icon-sm" aria-label="新对话" @click="newChat">
            <PlusIcon />
          </Button>
        </header>

        <div class="flex min-h-0 min-w-0 flex-1 flex-col">
          <!-- 不用 MessageScroller：其 content-visibility 会把正文裁成空白 -->
          <div
            v-if="messages.length"
            :key="activeKey || 'new'"
            ref="listRef"
            class="min-h-0 flex-1 overflow-y-auto"
          >
            <div class="mx-auto flex w-full max-w-[840px] flex-col gap-4 px-4 py-3">
              <div v-for="m in messages" :key="m._key || m.id" class="min-w-0">
                <Message v-if="m.role === 'user'" align="end">
                  <MessageContent class="max-w-[min(100%,40rem)] gap-2">
                    <div
                      v-if="(m.attachments || []).length"
                      class="flex max-w-full flex-wrap justify-end gap-2"
                    >
                      <Attachment v-for="(att, ai) in m.attachments" :key="ai" size="sm">
                        <AttachmentMedia
                          :variant="
                            att.url && String(att.content_type || '').startsWith('image/')
                              ? 'image'
                              : 'icon'
                          "
                        >
                          <img
                            v-if="att.url && String(att.content_type || '').startsWith('image/')"
                            :src="att.url"
                            alt=""
                          />
                          <FileTextIcon v-else />
                        </AttachmentMedia>
                        <AttachmentContent>
                          <AttachmentTitle>{{ att.name || '附件' }}</AttachmentTitle>
                        </AttachmentContent>
                      </Attachment>
                    </div>
                    <Bubble v-if="m.content" align="end" variant="muted">
                      <BubbleContent class="whitespace-pre-wrap">{{ m.content }}</BubbleContent>
                    </Bubble>
                    <ChatUserActions
                      v-if="m.content"
                      :content="m.content || ''"
                      @edit="onUserEdit(m)"
                    />
                  </MessageContent>
                </Message>

                <Message v-else>
                  <MessageContent class="w-full min-w-0 gap-2">
                    <Loader2Icon
                      v-if="m._loading && !m.content"
                      class="size-4 animate-spin text-muted-foreground"
                    />
                    <template v-else>
                      <ChatMarkdown
                        :content="m.content || ''"
                        :streaming="Boolean(m._streaming)"
                      />
                      <ChatSourcesPill
                        v-if="!m._streaming && !m._loading && citationsOf(m).length"
                        :items="citationsOf(m)"
                        :open="Boolean(m._sourcesOpen)"
                        @update:open="(v) => setSourcesOpen(m, v)"
                      />
                      <ChatAiActions
                        v-if="!m._streaming && !m._loading"
                        :content="m.content || ''"
                        :feedback="m._feedback || 'default'"
                        :has-sources="citationsOf(m).length > 0"
                        @regenerate="onAiRegenerate(m)"
                        @feedback="(v) => onAiFeedback(m, v)"
                        @sources="onAiSources(m)"
                      />
                    </template>
                  </MessageContent>
                </Message>
              </div>
            </div>
          </div>

          <div
            v-else
            class="m-auto flex w-full max-w-[840px] flex-1 items-center justify-center px-4"
          >
            <Empty class="border-0">
              <EmptyHeader>
                <EmptyMedia variant="icon">
                  <MessageCircleIcon class="size-5" />
                </EmptyMedia>
                <EmptyTitle>你好，我是 LIGHT</EmptyTitle>
                <EmptyDescription>
                  基于知识库与多模态附件的对话助手，今天想做什么？
                </EmptyDescription>
              </EmptyHeader>
            </Empty>
          </div>
        </div>

        <div class="mx-auto flex w-full max-w-[840px] flex-col gap-3 px-4 pt-2 pb-4">
          <form @submit.prevent="onSubmit()">
            <InputGroup>
              <InputGroupAddon
                v-if="fileItems.length"
                align="block-start"
                class="flex-wrap gap-2"
              >
                <Attachment
                  v-for="f in fileItems"
                  :key="f.uid"
                  size="sm"
                  :state="
                    f.status === 'error'
                      ? 'error'
                      : f.status === 'uploading'
                        ? 'uploading'
                        : 'done'
                  "
                >
                  <AttachmentMedia
                    :variant="
                      f.url && String(f.type || '').startsWith('image/') ? 'image' : 'icon'
                    "
                  >
                    <img
                      v-if="f.url && String(f.type || '').startsWith('image/')"
                      :src="f.url"
                      alt=""
                    />
                    <FileTextIcon v-else />
                  </AttachmentMedia>
                  <AttachmentContent>
                    <AttachmentTitle>{{ f.name }}</AttachmentTitle>
                    <AttachmentDescription>
                      <span v-if="f.status === 'uploading'">{{ f.percent || 0 }}%</span>
                      <span v-else-if="f.status === 'error'">失败</span>
                      <span v-else>就绪</span>
                    </AttachmentDescription>
                  </AttachmentContent>
                  <AttachmentActions>
                    <AttachmentAction
                      :aria-label="`移除 ${f.name}`"
                      @click="removeFile(String(f.uid))"
                    >
                      <XIcon />
                    </AttachmentAction>
                  </AttachmentActions>
                </Attachment>
              </InputGroupAddon>

              <InputGroupTextarea
                v-model="inputValue"
                rows="2"
                placeholder="输入消息，或粘贴/上传附件…"
                class="min-h-12 max-h-48 p-3"
                @keydown="onComposerKeydown"
                @paste="onPasteFile"
              />

              <!-- justify-between：antd reset 会清掉 button 的 ml-auto，不能靠 margin 顶到右侧 -->
              <InputGroupAddon align="block-end" class="w-full justify-between gap-1.5">
                <Tooltip>
                  <TooltipTrigger as-child>
                    <InputGroupButton
                      size="icon-sm"
                      variant="outline"
                      class="rounded-full"
                      aria-label="附件"
                      :disabled="fileItems.length >= maxCount"
                      @click="fileDialog.open()"
                    >
                      <PlusIcon />
                    </InputGroupButton>
                  </TooltipTrigger>
                  <TooltipContent>添加附件</TooltipContent>
                </Tooltip>

                <InputGroupButton
                  v-if="sending"
                  size="icon-sm"
                  variant="default"
                  class="rounded-full"
                  aria-label="停止"
                  type="button"
                  @click="onCancel"
                >
                  <SquareIcon class="size-3.5 fill-current" />
                </InputGroupButton>
                <InputGroupButton
                  v-else
                  type="submit"
                  size="icon-sm"
                  variant="default"
                  class="rounded-full"
                  aria-label="发送"
                  :disabled="!canSend"
                >
                  <ArrowUpIcon />
                </InputGroupButton>
              </InputGroupAddon>
            </InputGroup>
          </form>
        </div>
      </main>

    </div>

  </TooltipProvider>
</template>
