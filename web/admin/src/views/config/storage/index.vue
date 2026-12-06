<script setup lang="ts">
import { message } from 'antdv-next'
import { reactive, ref } from 'vue'

import { pageConfig, updateConfig } from '@/api/system/config'
import { usePageReload } from '@/composables/use-page-reload'
import { fetchAllPages } from '@/lib/ui/fetch-all-pages'

defineOptions({ name: 'SystemStorageConfig' })

/** 硬编码 KEY；基础 / Local / S3 三分 Tab */
const KEY = {
  provider: 'storage.provider',
  accessMode: 'storage.access_mode',
  publicBaseURL: 'storage.public_base_url',
  chunkSize: 'storage.chunk_size_bytes',
  maxObject: 'storage.max_object_bytes',
  uploadExpire: 'storage.upload_expire_seconds',
  fullHash: 'storage.integrity.full_content_hash',
  localRoot: 'storage.local.root',
  s3Endpoint: 'storage.s3.endpoint',
  s3Region: 'storage.s3.region',
  s3Bucket: 'storage.s3.bucket',
  s3AccessKey: 'storage.s3.access_key',
  s3SecretKey: 'storage.s3.secret_key',
  s3ForcePath: 'storage.s3.force_path_style',
  s3Presign: 'storage.s3.presign_expire_seconds',
  allowedExtensions: 'storage.allowed_extensions',
} as const

const DEFAULT_ALLOWED_EXTENSIONS = [
  'jpg',
  'jpeg',
  'png',
  'gif',
  'webp',
  'bmp',
  'pdf',
  'txt',
  'csv',
  'doc',
  'docx',
  'xls',
  'xlsx',
  'ppt',
  'pptx',
  'zip',
  '7z',
  'mp3',
  'mp4',
]

const providerOptions = [
  { label: 'local', value: 'local' },
  { label: 's3', value: 's3' },
]
const accessModeOptions = [
  { label: 'private', value: 'private' },
  { label: 'public', value: 'public' },
]

const publicBaseURLPlaceholder = 'https://cdn.example.com'
/** Endpoint 占位勿写死在模板字面量（含 :// 会触发 vue-tsc 误报） */
const s3EndpointPlaceholder = 'https://s3.amazonaws.com 或 MinIO 地址'
const activeTab = ref('basic')
const loading = ref(false)
const submitting = ref(false)
const formRef = ref()

const formState = reactive({
  provider: 'local',
  accessMode: 'private',
  publicBaseURL: '',
  chunkSize: 8388608,
  maxObject: 34359738368,
  uploadExpire: 86400,
  fullHash: false,
  localRoot: './data/storage',
  s3Endpoint: '',
  s3Region: 'us-east-1',
  s3Bucket: 'light-gozero',
  s3AccessKey: '',
  s3SecretKey: '',
  s3ForcePath: true,
  s3Presign: 900,
})
const allowedExtensions = ref<string[]>([...DEFAULT_ALLOWED_EXTENSIONS])

function parseBool(v: string | undefined, def = false) {
  if (v == null || v === '') return def
  return v === 'true' || v === '1'
}

function parseIntSafe(v: string | undefined, def: number) {
  const n = Number(v)
  return Number.isFinite(n) ? n : def
}

/** 规范化扩展名 tag：去空白、去点、小写、去重。 */
function normalizeExtensionTags(tags: string[]): string[] {
  const seen = new Set<string>()
  const out: string[] = []
  for (const part of tags || []) {
    const ext = String(part || '')
      .trim()
      .toLowerCase()
      .replace(/^\./, '')
    if (!ext || seen.has(ext)) continue
    seen.add(ext)
    out.push(ext)
  }
  return out
}

/** 配置串 → tag 列表；空则回退默认白名单。 */
function parseExtensionTags(raw: string | undefined): string[] {
  if (!raw || !String(raw).trim()) return [...DEFAULT_ALLOWED_EXTENSIONS]
  const tags = normalizeExtensionTags(String(raw).split(/[,;\s]+/))
  return tags.length ? tags : [...DEFAULT_ALLOWED_EXTENSIONS]
}

/** tag 变更时规范化（支持粘贴 jpg,.PNG）。 */
function onAllowedExtensionsChange(tags: string[]) {
  allowedExtensions.value = normalizeExtensionTags(tags || [])
}

async function loadData() {
  loading.value = true
  try {
    const items = await fetchAllPages((page, pageSize) =>
      pageConfig({ page: String(page), page_size: String(pageSize), group_name: 'storage' }),
    )
    const map: Record<string, string> = {}
    for (const it of items) {
      if (it?.config_key) map[it.config_key] = String(it.config_value ?? '')
    }
    formState.provider = map[KEY.provider] || 'local'
    formState.accessMode = map[KEY.accessMode] || 'private'
    formState.publicBaseURL = map[KEY.publicBaseURL] || ''
    formState.chunkSize = parseIntSafe(map[KEY.chunkSize], 8388608)
    formState.maxObject = parseIntSafe(map[KEY.maxObject], 34359738368)
    formState.uploadExpire = parseIntSafe(map[KEY.uploadExpire], 86400)
    formState.fullHash = parseBool(map[KEY.fullHash], false)
    formState.localRoot = map[KEY.localRoot] || './data/storage'
    formState.s3Endpoint = map[KEY.s3Endpoint] || ''
    formState.s3Region = map[KEY.s3Region] || 'us-east-1'
    formState.s3Bucket = map[KEY.s3Bucket] || 'light-gozero'
    formState.s3AccessKey = map[KEY.s3AccessKey] || ''
    formState.s3SecretKey = map[KEY.s3SecretKey] || ''
    formState.s3ForcePath = parseBool(map[KEY.s3ForcePath], true)
    formState.s3Presign = parseIntSafe(map[KEY.s3Presign], 900)
    allowedExtensions.value = parseExtensionTags(map[KEY.allowedExtensions])
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '加载存储配置失败')
  } finally {
    loading.value = false
  }
}

async function onSave() {
  try {
    await formRef.value?.validate()
  } catch {
    return
  }
  if (formState.accessMode === 'public' && !String(formState.publicBaseURL || '').trim()) {
    message.error('AccessMode=public 时须填写公开基址')
    return
  }
  if (!String(formState.localRoot || '').trim()) {
    message.error('本地根目录不能为空')
    return
  }
  // 掩码值（****…）视为未改，提交空串让后端保留原密钥
  const akRaw = String(formState.s3AccessKey || '').trim()
  const skRaw = String(formState.s3SecretKey || '').trim()
  const akSubmit = akRaw.startsWith('****') ? '' : akRaw
  const skSubmit = skRaw.startsWith('****') ? '' : skRaw
  if (formState.provider === 's3' && !akSubmit && !akRaw) {
    message.error('provider=s3 时须填写 AccessKey')
    return
  }
  if (formState.provider === 's3' && !skSubmit && !skRaw) {
    message.error('provider=s3 时须填写 SecretKey')
    return
  }
  const allowedExtValue = allowedExtensions.value
    .map((x) =>
      String(x || '')
        .trim()
        .toLowerCase()
        .replace(/^\./, ''),
    )
    .filter(Boolean)
    .join(',')
  if (!allowedExtValue) {
    message.error('允许上传的文件类型不能为空')
    return
  }
  if (allowedExtValue === '*' || allowedExtensions.value.includes('*')) {
    message.error('不允许使用 * 放开全部扩展名')
    return
  }
  submitting.value = true
  try {
    await updateConfig(
      [
        { config_key: KEY.provider, config_value: String(formState.provider) },
        { config_key: KEY.accessMode, config_value: String(formState.accessMode) },
        { config_key: KEY.publicBaseURL, config_value: String(formState.publicBaseURL || '') },
        { config_key: KEY.chunkSize, config_value: String(formState.chunkSize) },
        { config_key: KEY.maxObject, config_value: String(formState.maxObject) },
        { config_key: KEY.uploadExpire, config_value: String(formState.uploadExpire) },
        {
          config_key: KEY.fullHash,
          config_value: formState.fullHash ? 'true' : 'false',
        },
        {
          config_key: KEY.allowedExtensions,
          config_value: allowedExtValue,
        },
        { config_key: KEY.localRoot, config_value: String(formState.localRoot || '') },
        { config_key: KEY.s3Endpoint, config_value: String(formState.s3Endpoint || '') },
        { config_key: KEY.s3Region, config_value: String(formState.s3Region || 'us-east-1') },
        { config_key: KEY.s3Bucket, config_value: String(formState.s3Bucket || '') },
        { config_key: KEY.s3AccessKey, config_value: akSubmit },
        { config_key: KEY.s3SecretKey, config_value: skSubmit },
        {
          config_key: KEY.s3ForcePath,
          config_value: formState.s3ForcePath ? 'true' : 'false',
        },
        { config_key: KEY.s3Presign, config_value: String(formState.s3Presign) },
      ],
      { reauth: true },
    )
    message.success('保存成功')
    await loadData()
  } catch (e: unknown) {
    const err = e as { message?: string }
    message.error(err.message || '保存失败')
  } finally {
    submitting.value = false
  }
}

usePageReload(loadData)
</script>

<template>
  <div class="page">
    <ASpin :spinning="loading" class="page-spin">
      <ACard variant="borderless" class="form-card" :bordered="false">
        <AForm ref="formRef" :model="formState" layout="vertical" class="sec-form">
          <div class="sec-body">
            <ATabs v-model:active-key="activeTab" class="top-tabs" tab-position="top">
              <ATabPane key="basic" tab="基础" force-render>
                <div class="panel">
                  <div class="section-title">基础配置</div>
                  <ARow :gutter="[16, 4]">
                    <ACol :span="24">
                      <AFormItem label="存储驱动" name="provider" required>
                        <ASelect
                          v-model:value="formState.provider"
                          class="field-control"
                          placeholder="请选择存储驱动"
                          :options="providerOptions"
                        />
                        <div class="hint">切换驱动后请到对应 Local / S3 Tab 核对专属项</div>
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="访问模式" name="accessMode" required>
                        <ASelect
                          v-model:value="formState.accessMode"
                          class="field-control"
                          placeholder="请选择访问模式"
                          :options="accessModeOptions"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="公开基址 PublicBaseURL" name="publicBaseURL">
                        <AInput
                          v-model:value="formState.publicBaseURL"
                          class="field-control"
                          :placeholder="publicBaseURLPlaceholder"
                          allow-clear
                        />
                        <div class="hint">AccessMode=public 时必填 https 地址</div>
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="分片大小" name="chunkSize" required>
                        <AInputNumber
                          v-model:value="formState.chunkSize"
                          :min="1024"
                          :max="67108864"
                          :precision="0"
                          class="field-control"
                          placeholder="请输入分片大小"
                          addon-after="字节"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="单对象上限" name="maxObject" required>
                        <AInputNumber
                          v-model:value="formState.maxObject"
                          :min="1024"
                          :precision="0"
                          class="field-control"
                          placeholder="请输入单对象上限"
                          addon-after="字节"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="上传会话过期" name="uploadExpire" required>
                        <AInputNumber
                          v-model:value="formState.uploadExpire"
                          :min="60"
                          :max="604800"
                          :precision="0"
                          class="field-control"
                          placeholder="请输入过期秒数"
                          addon-after="秒"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="整文件 content 哈希" name="fullHash">
                        <ASwitch
                          v-model:checked="formState.fullHash"
                          checked-children="开启"
                          un-checked-children="关闭"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="允许上传的文件类型" required>
                        <ASelect
                          v-model:value="allowedExtensions"
                          mode="tags"
                          :open="false"
                          class="field-control field-tags"
                          placeholder="输入扩展名后回车，如 jpg"
                          :token-separators="[',', ' ', ';']"
                          allow-clear
                          @change="onAllowedExtensionsChange"
                        />
                        <div class="hint">
                          输入扩展名后回车添加（不含点）；可点 × 删除。填单独一个 *
                          表示不限制扩展名（仍拒绝 html/js/svg 等危险 MIME）。头像另限
                          jpg/png/gif/webp/bmp。
                        </div>
                      </AFormItem>
                    </ACol>
                  </ARow>
                </div>
              </ATabPane>

              <ATabPane key="local" tab="Local" force-render>
                <div class="panel">
                  <div class="section-title">Local 配置</div>
                  <ARow :gutter="[16, 4]">
                    <ACol :span="24">
                      <AFormItem
                        label="本地根目录"
                        name="localRoot"
                        required
                        :rules="[{ required: true, message: '请输入本地根目录' }]"
                      >
                        <AInput
                          v-model:value="formState.localRoot"
                          class="field-control"
                          placeholder="请输入本地根目录，如 ./data/storage"
                          allow-clear
                        />
                        <div class="hint">provider=local 时使用；默认 ./data/storage</div>
                      </AFormItem>
                    </ACol>
                  </ARow>
                </div>
              </ATabPane>

              <ATabPane key="s3" tab="S3" force-render>
                <div class="panel">
                  <div class="section-title">S3 配置</div>
                  <ARow :gutter="[16, 4]">
                    <ACol :span="24">
                      <AFormItem label="Endpoint" name="s3Endpoint">
                        <AInput
                          v-model:value="formState.s3Endpoint"
                          class="field-control"
                          :placeholder="s3EndpointPlaceholder"
                          allow-clear
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="Region" name="s3Region" required>
                        <AInput
                          v-model:value="formState.s3Region"
                          class="field-control"
                          placeholder="请输入 Region，如 us-east-1"
                          allow-clear
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="Bucket" name="s3Bucket" required>
                        <AInput
                          v-model:value="formState.s3Bucket"
                          class="field-control"
                          placeholder="请输入 Bucket 名称"
                          allow-clear
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="AccessKey" name="s3AccessKey">
                        <AInputPassword
                          v-model:value="formState.s3AccessKey"
                          class="field-control"
                          placeholder="请输入 AccessKey"
                          autocomplete="off"
                        />
                        <div class="hint">provider=s3 时必填</div>
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="SecretKey" name="s3SecretKey">
                        <AInputPassword
                          v-model:value="formState.s3SecretKey"
                          class="field-control"
                          placeholder="请输入 SecretKey"
                          autocomplete="off"
                        />
                        <div class="hint">provider=s3 时必填</div>
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="Force Path Style" name="s3ForcePath">
                        <ASwitch
                          v-model:checked="formState.s3ForcePath"
                          checked-children="是"
                          un-checked-children="否"
                        />
                      </AFormItem>
                    </ACol>
                    <ACol :span="24">
                      <AFormItem label="预签名过期" name="s3Presign" required>
                        <AInputNumber
                          v-model:value="formState.s3Presign"
                          :min="60"
                          :max="86400"
                          :precision="0"
                          class="field-control"
                          placeholder="请输入预签名过期秒数"
                          addon-after="秒"
                        />
                      </AFormItem>
                    </ACol>
                  </ARow>
                </div>
              </ATabPane>
            </ATabs>
          </div>

          <div class="sec-footer">
            <ASpace>
              <AButton
                v-privilege="'system:config:update'"
                type="primary"
                :loading="submitting"
                @click="onSave"
              >
                保存
              </AButton>
              <AButton :loading="loading" @click="loadData">刷新</AButton>
            </ASpace>
          </div>
        </AForm>
      </ACard>
    </ASpin>
  </div>
</template>

<style scoped>
.page {
  display: flex;
  flex-direction: column;
  height: 100%;
  min-height: 0;
  overflow: hidden;
}

.page-spin {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.page :deep(.ant-spin-nested-loading),
.page :deep(.ant-spin-container) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.form-card {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.form-card :deep(.ant-card-body) {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
  padding: 16px 20px;
}

.sec-form {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-height: 0;
}

.sec-body {
  flex: 1;
  min-height: 0;
  overflow: auto;
}

.sec-footer {
  flex-shrink: 0;
  padding-top: 12px;
  border-top: 1px solid var(--ant-color-split, #f0f0f0);
}

.panel {
  max-width: 640px;
  padding: 8px 4px 16px;
}

.section-title {
  margin-bottom: 12px;
  font-size: 15px;
  font-weight: 600;
}

.field-control {
  width: 100%;
  max-width: 420px;
}

.field-tags {
  max-width: 560px;
}

.hint {
  margin-top: 4px;
  color: var(--ant-color-text-secondary, #8c8c8c);
  font-size: 12px;
  line-height: 1.5;
}
</style>
