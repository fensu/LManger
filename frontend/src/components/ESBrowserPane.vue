<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import {
  Search,
  RefreshCw,
  KeyRound,
  X,
  Database,
  FileJson,
  Terminal,
  Play,
  Copy,
  Braces,
  ChevronLeft,
  ChevronRight,
  ChevronDown,
  ChevronUp,
  EyeOff,
  Eye,
} from 'lucide-vue-next'
import { api } from '../api'
import type {
  ESConnSpec,
  ESDSLResult,
  ESIndexMeta,
  ESOverview,
  ESSearchResult,
} from '../types'

const props = defineProps<{
  serverId: number
  containerName: string
  hostPort: string
  containerIp: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'notify', msg: string): void
  (e: 'request-confirm', opts: {
    title: string
    message: string
    detail?: string
    confirmText?: string
    danger?: boolean
    forceConfirm?: boolean
    onConfirm: () => void
  }): void
}>()

// --- Connection & Auth ---
const scheme = ref<'http' | 'https'>('http')
const username = ref('')
const password = ref('')
const saveAuth = ref(true)
const showAuthPanel = ref(false)
const connecting = ref(false)
const overview = ref<ESOverview | null>(null)

const currentSpec = computed<ESConnSpec>(() => ({
  serverId: props.serverId,
  containerName: props.containerName,
  hostPort: props.hostPort,
  containerIp: props.containerIp,
  scheme: scheme.value,
  username: username.value.trim(),
  password: password.value,
  saveAuth: saveAuth.value,
}))

// --- Index Sidebar ---
const indexFilter = ref('')
const hideSystemIndices = ref(true)
const indexRenderLimit = ref(100) // Large index list protection
const selectedIndex = ref<string | null>(null)

const filteredIndices = computed(() => {
  const list = overview.value?.indices || []
  const q = indexFilter.value.trim().toLowerCase()
  return list.filter((idx) => {
    if (hideSystemIndices.value && idx.name.startsWith('.')) return false
    if (q && !idx.name.toLowerCase().includes(q)) return false
    return true
  })
})

const visibleIndices = computed(() => filteredIndices.value.slice(0, indexRenderLimit.value))

// --- Right Workspace Tabs ---
const activeTab = ref<'docs' | 'meta' | 'dsl'>('docs')

// Docs viewer state
const docQuery = ref('*')
const pageSize = ref(20)
const pageIndex = ref(0)
const loadingDocs = ref(false)
const searchResult = ref<ESSearchResult | null>(null)
const expandedDocIds = ref<Record<string, boolean>>({})

// Meta viewer state
const loadingMeta = ref(false)
const indexMeta = ref<ESIndexMeta | null>(null)
const metaSubTab = ref<'mapping' | 'settings'>('mapping')

// DSL Console state
const dslMethod = ref<'GET' | 'POST' | 'PUT' | 'DELETE'>('POST')
const dslPath = ref('/_search')
const dslBody = ref(`{\n  "size": 10,\n  "query": {\n    "match_all": {}\n  }\n}`)
const dslBusy = ref(false)
const dslResult = ref<ESDSLResult | null>(null)

async function connectAndLoad() {
  connecting.value = true
  try {
    const ov = await api.esGetOverview(currentSpec.value)
    overview.value = ov
    if (ov.scheme === 'https' || ov.scheme === 'http') {
      scheme.value = ov.scheme
    }
    if (ov.authRequired) {
      showAuthPanel.value = true
      return
    }
    if (ov.connected) {
      showAuthPanel.value = false
      if (!selectedIndex.value && filteredIndices.value.length > 0) {
        selectIndex(filteredIndices.value[0].name)
      }
    }
  } catch (err: any) {
    overview.value = {
      connected: false,
      authRequired: false,
      targetAddr: '',
      scheme: scheme.value,
      clusterName: '',
      status: '',
      version: '',
      nodeCount: 0,
      indexCount: 0,
      totalDocs: 0,
      indices: [],
      error: String(err),
    }
  } finally {
    connecting.value = false
  }
}

async function selectIndex(name: string) {
  selectedIndex.value = name
  pageIndex.value = 0
  docQuery.value = '*'
  dslPath.value = `/${name}/_search`
  expandedDocIds.value = {}
  indexMeta.value = null
  if (activeTab.value === 'docs') {
    await runDocSearch()
  } else if (activeTab.value === 'meta') {
    await loadIndexMeta()
  }
}

async function runDocSearch() {
  if (!selectedIndex.value) return
  loadingDocs.value = true
  try {
    const from = pageIndex.value * pageSize.value
    searchResult.value = await api.esSearchDocs(
      currentSpec.value,
      selectedIndex.value,
      docQuery.value,
      from,
      pageSize.value
    )
    // Auto-expand first 3 docs for quick inspection, collapse rest for large-data smoothness
    const exp: Record<string, boolean> = {}
    ;(searchResult.value?.hits || []).slice(0, 3).forEach((h) => {
      exp[h.id] = true
    })
    expandedDocIds.value = exp
  } catch (err: any) {
    emit('notify', `ES 查询失败: ${err}`)
  } finally {
    loadingDocs.value = false
  }
}

async function loadIndexMeta() {
  if (!selectedIndex.value) return
  loadingMeta.value = true
  try {
    indexMeta.value = await api.esGetIndexMeta(currentSpec.value, selectedIndex.value)
  } catch (err: any) {
    emit('notify', `读取 Mapping 失败: ${err}`)
  } finally {
    loadingMeta.value = false
  }
}

function formatDslBody() {
  try {
    const obj = JSON.parse(dslBody.value)
    dslBody.value = JSON.stringify(obj, null, 2)
  } catch {
    emit('notify', 'DSL 请求体不是有效的 JSON')
  }
}

async function doExecuteDSL() {
  dslBusy.value = true
  try {
    dslResult.value = await api.esExecuteDSL(
      currentSpec.value,
      dslMethod.value,
      dslPath.value,
      dslMethod.value === 'GET' ? '' : dslBody.value
    )
  } catch (err: any) {
    emit('notify', `执行 DSL 失败: ${err}`)
  } finally {
    dslBusy.value = false
  }
}

function runDSL() {
  if (dslMethod.value === 'DELETE') {
    emit('request-confirm', {
      title: '确认执行 ES DELETE 操作',
      message: `即将向 Elasticsearch 发送高危删除请求，可能永久删除索引或文档。`,
      detail: `${dslMethod.value} ${dslPath.value}`,
      confirmText: '确认删除',
      danger: true,
      forceConfirm: true,
      onConfirm: () => void doExecuteDSL(),
    })
    return
  }
  void doExecuteDSL()
}

function healthDotClass(health: string): string {
  if (health === 'green') return 'bg-[#3fb950]'
  if (health === 'yellow') return 'bg-[#d29922]'
  if (health === 'red') return 'bg-[#f85149]'
  return 'bg-[#6e6e6e]'
}

function totalPages(): number {
  const total = searchResult.value?.total || 0
  return Math.max(1, Math.ceil(total / pageSize.value))
}

function prevPage() {
  if (pageIndex.value <= 0) return
  pageIndex.value--
  void runDocSearch()
}

function nextPage() {
  if (pageIndex.value + 1 >= totalPages()) return
  pageIndex.value++
  void runDocSearch()
}

watch(activeTab, (tab) => {
  if (tab === 'meta' && selectedIndex.value && !indexMeta.value) {
    void loadIndexMeta()
  } else if (tab === 'docs' && selectedIndex.value && !searchResult.value) {
    void runDocSearch()
  }
})

watch(
  () => `${props.serverId}:${props.containerName}:${props.hostPort}`,
  () => {
    selectedIndex.value = null
    searchResult.value = null
    indexMeta.value = null
    void connectAndLoad()
  }
)

onMounted(() => {
  void connectAndLoad()
})
</script>

<template>
  <section class="w-full h-full bg-[#1e1e1e] flex flex-col overflow-hidden">
    <!-- Top Header Bar -->
    <div class="px-3 py-1.5 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between gap-2 shrink-0 flex-wrap">
      <div class="flex items-center gap-2 min-w-0">
        <Search :size="15" class="text-[#c586c0] shrink-0" />
        <span class="font-semibold fs-sm text-[#e5e5e5] truncate">Elasticsearch 浏览器 · {{ containerName }}</span>
        <span
          v-if="overview?.connected"
          class="px-1.5 py-0.5 rounded-[2px] bg-[#252526] border border-[#333] font-mono fs-xs flex items-center gap-1.5"
        >
          <span class="w-2 h-2 rounded-full" :class="healthDotClass(overview.status)" />
          <span class="text-[#e5e5e5]">v{{ overview.version || '?' }}</span>
          <span class="text-[#7a7a7a]">·</span>
          <span class="text-[#4fc1ff]">{{ overview.indexCount }} 索引</span>
          <span class="text-[#7a7a7a]">·</span>
          <span class="text-[#4ec9b0]">{{ overview.totalDocs.toLocaleString() }} 文档</span>
        </span>
      </div>

      <div class="flex items-center gap-1.5">
        <button
          class="px-2 h-[24px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] fs-xs flex items-center gap-1"
          :class="showAuthPanel ? 'text-[#4fc1ff] border-[#2f71e3]' : 'text-[#cccccc]'"
          @click="showAuthPanel = !showAuthPanel"
        >
          <KeyRound :size="12" />
          <span>认证 / 协议 ({{ scheme.toUpperCase() }})</span>
        </button>
        <button class="ide-icon-btn sm" title="刷新集群与索引" @click="connectAndLoad">
          <RefreshCw :size="13" :class="{ 'animate-spin': connecting }" />
        </button>
        <button class="ide-icon-btn sm" title="关闭 ES 浏览器" @click="emit('close')">
          <X :size="14" />
        </button>
      </div>
    </div>

    <!-- Auth / Protocol Drawer -->
    <div
      v-if="showAuthPanel || (overview && !overview.connected)"
      class="px-4 py-3 bg-[#161616] border-b border-[#2b2b2b] shrink-0"
    >
      <div class="max-w-[520px] space-y-2.5">
        <div v-if="overview?.error" class="p-2 rounded-[3px] bg-[#f48771]/10 border border-[#f48771]/30 fs-xs text-[#f48771] font-mono break-all">
          {{ overview.error }}
        </div>
        <div class="flex items-center gap-3 fs-xs">
          <span class="text-[#999] w-[70px]">协议:</span>
          <div class="flex items-center gap-1">
            <button
              v-for="sc in (['http', 'https'] as const)"
              :key="sc"
              class="px-2.5 h-[24px] rounded-[2px] font-mono uppercase border"
              :class="scheme === sc ? 'bg-[#04395e] border-[#2f71e3] text-white' : 'bg-[#252526] border-[#333] text-[#999]'"
              @click="scheme = sc"
            >
              {{ sc }}
            </button>
          </div>
          <span class="text-[#7a7a7a] font-mono ml-2">{{ overview?.targetAddr || `127.0.0.1:${hostPort || '9200'}` }}</span>
        </div>
        <div class="space-y-1.5">
          <div class="space-y-1">
            <label class="block fs-xs text-[#999]">用户名 (如 elastic，无密码可留空)</label>
            <input v-model="username" type="text" class="ide-input w-full font-mono fs-xs" placeholder="elastic" />
          </div>
          <div class="space-y-1">
            <label class="block fs-xs text-[#999]">密码</label>
            <input
              v-model="password"
              type="password"
              class="ide-input w-full font-mono fs-xs"
              placeholder="输入 ES 密码后回车连接"
              @keyup.enter="connectAndLoad"
            />
          </div>
        </div>
        <div class="flex items-center justify-between pt-0.5">
          <label class="flex items-center gap-1.5 fs-xs text-[#999] cursor-pointer">
            <input v-model="saveAuth" type="checkbox" class="accent-[#2f71e3]" />
            <span>记住密码 (AES 加密保存)</span>
          </label>
          <button
            class="px-4 h-[28px] rounded-[3px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-xs font-medium"
            :disabled="connecting"
            @click="connectAndLoad"
          >
            {{ connecting ? '连接中...' : '连接 Elasticsearch' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Main Connected Dual-Pane -->
    <div v-if="overview?.connected" class="flex-1 flex min-h-0 overflow-hidden">
      <!-- Left Index List -->
      <div class="w-[290px] h-full bg-[#181818] border-r border-[#2b2b2b] flex flex-col shrink-0 overflow-hidden">
        <div class="p-2 border-b border-[#2b2b2b] space-y-1.5 shrink-0">
          <div class="relative flex items-center">
            <Search :size="13" class="absolute left-2.5 text-[#858585] pointer-events-none" />
            <input
              v-model="indexFilter"
              type="text"
              class="ide-input w-full pl-8 pr-2 font-mono fs-xs"
              placeholder="筛选索引名..."
            />
          </div>
          <div class="flex items-center justify-between fs-xs text-[#858585]">
            <span>{{ filteredIndices.length }} 个索引</span>
            <button
              class="flex items-center gap-1 hover:text-[#cccccc]"
              @click="hideSystemIndices = !hideSystemIndices"
            >
              <component :is="hideSystemIndices ? EyeOff : Eye" :size="11" />
              <span>{{ hideSystemIndices ? '已隐藏系统索引' : '显示系统索引' }}</span>
            </button>
          </div>
        </div>

        <div class="flex-1 overflow-y-auto divide-y divide-[#222]">
          <div v-if="visibleIndices.length === 0" class="p-4 text-center fs-xs text-[#6e6e6e]">
            无匹配索引
          </div>
          <div
            v-for="idx in visibleIndices"
            :key="idx.name"
            class="px-2.5 py-2 cursor-pointer transition-colors"
            :class="selectedIndex === idx.name ? 'bg-[#04395e] text-white' : 'hover:bg-[#2a2d2e] text-[#cccccc]'"
            @click="selectIndex(idx.name)"
          >
            <div class="flex items-center gap-1.5 min-w-0">
              <span class="w-2 h-2 rounded-full shrink-0" :class="healthDotClass(idx.health)" />
              <span class="font-mono fs-xs font-medium truncate" :title="idx.name">{{ idx.name }}</span>
            </div>
            <div class="mt-0.5 pl-3.5 flex items-center justify-between font-mono text-[11px] opacity-75">
              <span>{{ idx.docsCount.toLocaleString() }} docs</span>
              <span>{{ idx.storeSize }}</span>
            </div>
          </div>

          <div v-if="filteredIndices.length > indexRenderLimit" class="p-2">
            <button
              class="w-full h-[26px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] fs-xs text-[#4fc1ff]"
              @click="indexRenderLimit += 100"
            >
              加载更多索引 ({{ indexRenderLimit }} / {{ filteredIndices.length }})
            </button>
          </div>
        </div>
      </div>

      <!-- Right Workspace -->
      <div class="flex-1 h-full flex flex-col min-w-0 overflow-hidden">
        <!-- Sub-Tab Strip -->
        <div class="h-[34px] px-3 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between shrink-0">
          <div class="flex items-center gap-1 h-full">
            <button
              class="px-3 h-full fs-xs flex items-center gap-1.5 border-b-2 transition-colors"
              :class="activeTab === 'docs' ? 'border-[#c586c0] text-white' : 'border-transparent text-[#858585] hover:text-[#cccccc]'"
              @click="activeTab = 'docs'"
            >
              <Database :size="13" />
              <span>文档检索</span>
            </button>
            <button
              class="px-3 h-full fs-xs flex items-center gap-1.5 border-b-2 transition-colors"
              :class="activeTab === 'meta' ? 'border-[#c586c0] text-white' : 'border-transparent text-[#858585] hover:text-[#cccccc]'"
              @click="activeTab = 'meta'"
            >
              <FileJson :size="13" />
              <span>Mapping / Settings</span>
            </button>
            <button
              class="px-3 h-full fs-xs flex items-center gap-1.5 border-b-2 transition-colors"
              :class="activeTab === 'dsl' ? 'border-[#c586c0] text-white' : 'border-transparent text-[#858585] hover:text-[#cccccc]'"
              @click="activeTab = 'dsl'"
            >
              <Terminal :size="13" />
              <span>DSL 控制台</span>
            </button>
          </div>

          <span v-if="selectedIndex" class="font-mono fs-xs text-[#c586c0] truncate max-w-[260px]">
            {{ selectedIndex }}
          </span>
        </div>

        <!-- TAB 1: Documents Viewer -->
        <div v-if="activeTab === 'docs'" class="flex-1 flex flex-col min-h-0 overflow-hidden">
          <div v-if="!selectedIndex" class="flex-1 flex items-center justify-center fs-sm text-[#6e6e6e]">
            请从左侧选择一个索引查看文档
          </div>
          <template v-else>
            <!-- Search & Pagination Bar -->
            <div class="p-2.5 bg-[#161616] border-b border-[#2b2b2b] flex items-center gap-2 flex-wrap shrink-0">
              <div class="relative flex-1 min-w-[200px] flex items-center">
                <Search :size="13" class="absolute left-2.5 text-[#858585] pointer-events-none" />
                <input
                  v-model="docQuery"
                  type="text"
                  class="ide-input w-full pl-8 pr-2 font-mono fs-xs"
                  placeholder="Lucene 查询，如 * 或 status:error AND level:500"
                  @keyup.enter="pageIndex = 0; runDocSearch()"
                />
              </div>
              <select
                v-model.number="pageSize"
                class="ide-input font-mono fs-xs w-[95px]"
                @change="pageIndex = 0; runDocSearch()"
              >
                <option :value="20">20 / 页</option>
                <option :value="50">50 / 页</option>
                <option :value="100">100 / 页</option>
              </select>
              <button
                class="px-3 h-[28px] rounded-[3px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-xs flex items-center gap-1"
                :disabled="loadingDocs"
                @click="pageIndex = 0; runDocSearch()"
              >
                <Play :size="12" />
                <span>查询</span>
              </button>
            </div>

            <!-- Stats & Pager -->
            <div class="px-3 py-1.5 bg-[#1a1a1a] border-b border-[#2b2b2b] flex items-center justify-between fs-xs font-mono text-[#858585] shrink-0">
              <span>
                共 <b class="text-[#e5e5e5]">{{ (searchResult?.total || 0).toLocaleString() }}</b> 条命中
                <template v-if="searchResult"> · 耗时 {{ searchResult.tookMs }}ms</template>
              </span>
              <div class="flex items-center gap-1.5">
                <button class="ide-icon-btn sm" :disabled="pageIndex <= 0" @click="prevPage">
                  <ChevronLeft :size="13" />
                </button>
                <span>第 {{ pageIndex + 1 }} / {{ totalPages() }} 页</span>
                <button class="ide-icon-btn sm" :disabled="pageIndex + 1 >= totalPages()" @click="nextPage">
                  <ChevronRight :size="13" />
                </button>
              </div>
            </div>

            <!-- Hits List -->
            <div class="flex-1 overflow-y-auto p-3 space-y-2 select-text">
              <div v-if="loadingDocs" class="p-6 text-center fs-xs font-mono text-[#858585]">
                正在查询文档...
              </div>
              <div v-else-if="!searchResult || searchResult.hits.length === 0" class="p-6 text-center fs-xs text-[#6e6e6e]">
                当前查询无匹配文档
              </div>
              <div
                v-for="hit in searchResult?.hits || []"
                :key="hit.id"
                class="rounded-[4px] border border-[#2b2b2b] bg-[#161616] overflow-hidden"
              >
                <div
                  class="px-3 py-1.5 bg-[#1d1d1d] flex items-center justify-between gap-2 cursor-pointer hover:bg-[#252526]"
                  @click="expandedDocIds[hit.id] = !expandedDocIds[hit.id]"
                >
                  <div class="flex items-center gap-2 min-w-0 font-mono fs-xs">
                    <component :is="expandedDocIds[hit.id] ? ChevronUp : ChevronDown" :size="13" class="text-[#858585]" />
                    <span class="text-[#4fc1ff] font-semibold">_id: {{ hit.id }}</span>
                    <span class="text-[#7a7a7a]">score: {{ hit.score?.toFixed(2) }}</span>
                  </div>
                  <button
                    class="ide-icon-btn sm"
                    title="复制 JSON"
                    @click.stop="api.copyText(hit.source); emit('notify', `已复制文档 ${hit.id}`)"
                  >
                    <Copy :size="12" />
                  </button>
                </div>
                <pre
                  v-if="expandedDocIds[hit.id]"
                  class="p-3 font-mono fs-xs text-[#d4d4d4] overflow-x-auto max-h-[360px] overflow-y-auto leading-relaxed"
                >{{ hit.source }}</pre>
              </div>
            </div>
          </template>
        </div>

        <!-- TAB 2: Mapping / Settings -->
        <div v-else-if="activeTab === 'meta'" class="flex-1 flex flex-col min-h-0 overflow-hidden">
          <div class="px-3 py-1.5 bg-[#161616] border-b border-[#2b2b2b] flex items-center justify-between shrink-0">
            <div class="flex items-center gap-1">
              <button
                class="px-2.5 h-[24px] rounded-[2px] fs-xs"
                :class="metaSubTab === 'mapping' ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
                @click="metaSubTab = 'mapping'"
              >
                _mapping
              </button>
              <button
                class="px-2.5 h-[24px] rounded-[2px] fs-xs"
                :class="metaSubTab === 'settings' ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
                @click="metaSubTab = 'settings'"
              >
                _settings
              </button>
            </div>
            <button
              class="ide-icon-btn sm"
              title="复制内容"
              @click="api.copyText(metaSubTab === 'mapping' ? (indexMeta?.mapping || '') : (indexMeta?.settings || '')); emit('notify', '已复制 JSON')"
            >
              <Copy :size="12" />
            </button>
          </div>
          <div class="flex-1 overflow-auto p-3 select-text">
            <div v-if="loadingMeta" class="fs-xs font-mono text-[#858585]">加载中...</div>
            <pre v-else class="font-mono fs-xs text-[#9cdcfe] whitespace-pre leading-relaxed">{{
              metaSubTab === 'mapping' ? indexMeta?.mapping : indexMeta?.settings
            }}</pre>
          </div>
        </div>

        <!-- TAB 3: DSL Console (Kibana DevTools style) -->
        <div v-else class="flex-1 flex flex-col min-h-0 overflow-hidden p-3 gap-2.5">
          <div class="flex items-center gap-1.5 shrink-0">
            <select v-model="dslMethod" class="ide-input w-[95px] font-mono fs-xs font-semibold">
              <option value="GET">GET</option>
              <option value="POST">POST</option>
              <option value="PUT">PUT</option>
              <option value="DELETE">DELETE</option>
            </select>
            <input
              v-model="dslPath"
              type="text"
              class="ide-input flex-1 font-mono fs-xs"
              placeholder="/_search 或 /index/_count"
              @keyup.enter="runDSL"
            />
            <button
              class="px-2.5 h-[28px] rounded-[3px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] fs-xs flex items-center gap-1"
              @click="formatDslBody"
            >
              <Braces :size="12" class="text-[#dcdcaa]" />
              <span>格式化</span>
            </button>
            <button
              class="px-3 h-[28px] rounded-[3px] fs-xs text-white flex items-center gap-1 font-medium"
              :class="dslMethod === 'DELETE' ? 'bg-[#c93c37] hover:bg-[#d94c47]' : 'bg-[#2f71e3] hover:bg-[#3f80f0]'"
              :disabled="dslBusy"
              @click="runDSL"
            >
              <Play :size="12" />
              <span>{{ dslBusy ? '执行中...' : '发送请求' }}</span>
            </button>
          </div>

          <div class="flex-1 grid grid-cols-2 gap-2.5 min-h-0">
            <div class="flex flex-col min-h-0">
              <div class="fs-xs text-[#858585] mb-1">Request Body (JSON)</div>
              <textarea
                v-model="dslBody"
                class="flex-1 w-full p-2.5 rounded-[3px] bg-[#141414] border border-[#2b2b2b] focus:border-[#2f71e3] font-mono fs-xs text-[#e5e5e5] outline-none resize-none"
                spellcheck="false"
                :disabled="dslMethod === 'GET'"
              />
            </div>

            <div class="flex flex-col min-h-0">
              <div class="flex items-center justify-between mb-1 fs-xs">
                <span class="text-[#858585]">
                  Response
                  <template v-if="dslResult">
                    ·
                    <b :class="dslResult.statusCode < 300 ? 'text-[#4ec9b0]' : 'text-[#f48771]'">
                      HTTP {{ dslResult.statusCode }}
                    </b>
                    · {{ dslResult.tookMs }}ms
                    <span v-if="dslResult.truncated" class="text-[#dcdcaa]">(已安全截断 8MB)</span>
                  </template>
                </span>
                <button
                  v-if="dslResult?.body"
                  class="ide-icon-btn sm"
                  title="复制响应"
                  @click="api.copyText(dslResult.body); emit('notify', '已复制响应')"
                >
                  <Copy :size="12" />
                </button>
              </div>
              <pre
                class="flex-1 w-full p-2.5 rounded-[3px] bg-[#141414] border border-[#2b2b2b] font-mono fs-xs text-[#9cdcfe] overflow-auto select-text whitespace-pre"
              >{{ dslResult?.body || '// 点击“发送请求”执行 DSL 查询' }}</pre>
            </div>
          </div>
        </div>
      </div>
    </div>
  </section>
</template>
