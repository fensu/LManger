<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import {
  Pause,
  Play,
  Trash2,
  WrapText,
  Square,
  Plus,
  X,
  Maximize2,
  Minimize2,
  Search,
  RotateCw,
  CheckCircle2,
  AlertCircle,
  Loader2,
  Archive,
  Columns2,
  ListTree,
  AlignLeft,
  Download,
  Regex,
  BookOpen,
} from 'lucide-vue-next'
import type {
  ContainerSummary,
  LogEntry,
  LogTabItem,
  Server,
  TerminalTabItem,
  TransferProgress,
} from '../types'
import TerminalInstance from './TerminalInstance.vue'
import { useI18n } from '../i18n'
import { isPluginEnabled } from '../plugins/registry'

const { t } = useI18n()

const props = defineProps<{
  activeTab: 'logs' | 'terminal' | 'transfers'
  maximized: boolean
  logTabs: LogTabItem[]
  activeLogId: string | null
  terminalTabs: TerminalTabItem[]
  activeTerminalId: string | null
  transfers: TransferProgress[]
  servers: Server[]
  serverContainers: Record<number, ContainerSummary[]>
  fontSize?: number
}>()

const emit = defineEmits<{
  (e: 'update:activeTab', tab: 'logs' | 'terminal' | 'transfers'): void
  (e: 'toggle-maximize'): void
  (e: 'close-panel'): void
  (e: 'select-log', id: string): void
  (e: 'close-log', id: string): void
  (e: 'clear-log', id: string): void
  (e: 'stop-log', id: string): void
  (e: 'add-log-stream', serverId: number, containerName: string): void
  (e: 'load-server-containers', serverId: number): void
  (e: 'export-logs', filename: string, content: string): void
  (e: 'open-snippets'): void
  (e: 'select-terminal', id: string): void
  (e: 'close-terminal', id: string): void
  (e: 'new-terminal'): void
  (e: 'terminal-exited', id: string): void
  (e: 'restart-after-transfer', serverId: number, containerName: string): void
  (e: 'clear-transfers'): void
}>()

// --- Logs View Modes & Filter ---
const logViewMode = ref<'single' | 'split' | 'timeline'>('single')
const logFilter = ref('')
const useRegex = ref(false)
const logPaused = ref(false)
const logWrap = ref(false)
const showTimestamps = ref(true)
const renderWindow = ref(500) // Large-data protection: render latest N lines by default
const logContainerRef = ref<HTMLDivElement | null>(null)

// Cross-server Add Container Picker
const showAddPicker = ref(false)
const pickerServerId = ref<number | null>(null)
const pickerContainer = ref('')

const pickerContainers = computed(() => {
  if (!pickerServerId.value) return []
  return props.serverContainers[pickerServerId.value] || []
})

function openAddPicker() {
  showAddPicker.value = !showAddPicker.value
  if (showAddPicker.value && !pickerServerId.value && props.servers.length > 0) {
    pickerServerId.value = props.servers[0].id
    emit('load-server-containers', pickerServerId.value)
  }
}

function onPickerServerChange() {
  pickerContainer.value = ''
  if (pickerServerId.value) {
    emit('load-server-containers', pickerServerId.value)
  }
}

function confirmAddLogStream() {
  if (!pickerServerId.value || !pickerContainer.value) return
  emit('add-log-stream', pickerServerId.value, pickerContainer.value)
  showAddPicker.value = false
  if (props.logTabs.length >= 1 && logViewMode.value === 'single') {
    logViewMode.value = 'split'
  }
}

// --- Matcher & Highlighter ---
const compiledRegex = computed<RegExp | null>(() => {
  const q = logFilter.value.trim()
  if (!q) return null
  try {
    if (useRegex.value) {
      return new RegExp(q, 'gi')
    }
    const escaped = q.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')
    return new RegExp(escaped, 'gi')
  } catch {
    return null
  }
})

const regexError = computed(() => {
  const q = logFilter.value.trim()
  if (!q || !useRegex.value) return false
  try {
    new RegExp(q, 'i')
    return false
  } catch {
    return true
  }
})

function matchesFilter(entry: LogEntry): boolean {
  const q = logFilter.value.trim()
  if (!q) return true
  if (useRegex.value) {
    const re = compiledRegex.value
    if (!re) return true
    re.lastIndex = 0
    return re.test(entry.text)
  }
  return entry.text.toLowerCase().includes(q.toLowerCase())
}

interface HighlightSegment {
  text: string
  hit: boolean
}

function splitHighlight(text: string): HighlightSegment[] {
  const safe = text.length > 4096 ? text.slice(0, 4096) + ' …[行过长已截断]' : text
  const re = compiledRegex.value
  if (!re) return [{ text: safe, hit: false }]
  re.lastIndex = 0
  const out: HighlightSegment[] = []
  let last = 0
  let m: RegExpExecArray | null
  let guard = 0
  while ((m = re.exec(safe)) !== null && guard < 30) {
    guard++
    if (m[0].length === 0) {
      re.lastIndex++
      continue
    }
    if (m.index > last) {
      out.push({ text: safe.slice(last, m.index), hit: false })
    }
    out.push({ text: m[0], hit: true })
    last = m.index + m[0].length
  }
  if (last < safe.length) {
    out.push({ text: safe.slice(last), hit: false })
  }
  return out.length ? out : [{ text: safe, hit: false }]
}

// --- Single Log ---
const currentLog = computed(() => props.logTabs.find((t) => t.id === props.activeLogId) || null)

const singleFilteredAll = computed(() => {
  if (!currentLog.value) return []
  return currentLog.value.entries.filter(matchesFilter)
})

const singleVisible = computed(() => {
  const arr = singleFilteredAll.value
  if (arr.length <= renderWindow.value) return arr
  return arr.slice(arr.length - renderWindow.value)
})

// --- Split Logs (up to 4 columns) ---
function splitFiltered(lt: LogTabItem): LogEntry[] {
  const filtered = lt.entries.filter(matchesFilter)
  const cap = Math.min(renderWindow.value, 400)
  return filtered.length <= cap ? filtered : filtered.slice(filtered.length - cap)
}

// --- Unified Chronological Timeline across all open servers & containers ---
interface TimelineRow {
  key: string
  tsMs: number
  timeStr: string
  serverName: string
  containerName: string
  color: string
  text: string
}

const mergedTimelineAll = computed<TimelineRow[]>(() => {
  if (logViewMode.value !== 'timeline') return []
  const rows: TimelineRow[] = []
  for (const lt of props.logTabs) {
    for (let i = 0; i < lt.entries.length; i++) {
      const e = lt.entries[i]
      if (!matchesFilter(e)) continue
      rows.push({
        key: `${lt.id}:${i}`,
        tsMs: e.tsMs,
        timeStr: e.timeStr,
        serverName: lt.serverName,
        containerName: lt.containerName,
        color: lt.color,
        text: e.text,
      })
    }
  }
  rows.sort((a, b) => a.tsMs - b.tsMs)
  return rows
})

const mergedTimelineVisible = computed(() => {
  const arr = mergedTimelineAll.value
  if (arr.length <= renderWindow.value) return arr
  return arr.slice(arr.length - renderWindow.value)
})

// Auto-scroll when not paused
watch(
  () =>
    logViewMode.value === 'timeline'
      ? mergedTimelineAll.value.length
      : currentLog.value?.entries.length,
  async () => {
    if (logPaused.value) return
    await nextTick()
    if (logContainerRef.value) {
      logContainerRef.value.scrollTop = logContainerRef.value.scrollHeight
    }
  }
)

function exportCurrentLogs() {
  const ts = new Date().toISOString().replace(/[:.]/g, '-').slice(0, 19)
  if (logViewMode.value === 'timeline' || (logViewMode.value === 'split' && props.logTabs.length > 1)) {
    const rows =
      logViewMode.value === 'timeline'
        ? mergedTimelineAll.value
        : props.logTabs
            .flatMap((lt) =>
              lt.entries.filter(matchesFilter).map((e) => ({
                tsMs: e.tsMs,
                timeStr: e.timeStr,
                serverName: lt.serverName,
                containerName: lt.containerName,
                text: e.text,
              }))
            )
            .sort((a, b) => a.tsMs - b.tsMs)
    const content = rows
      .map((r) => `${r.timeStr ? `[${r.timeStr}] ` : ''}[${r.serverName}/${r.containerName}] ${r.text}`)
      .join('\n')
    emit('export-logs', `merged-logs-${ts}.log`, content)
    return
  }
  if (!currentLog.value) return
  const content = singleFilteredAll.value
    .map((e) => `${e.timeStr ? `[${e.timeStr}] ` : ''}${e.text}`)
    .join('\n')
  emit('export-logs', `${currentLog.value.containerName}-${ts}.log`, content)
}

function lineClass(line: string): string {
  if (/error|exception|fatal|panic|traceback|failed/i.test(line)) return 'text-[#f48771]'
  if (/warn|warning/i.test(line)) return 'text-[#dcdcaa]'
  if (/info/i.test(line)) return 'text-[#9cdcfe]'
  return 'text-[#cccccc]'
}

function formatBytes(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

const activeTransferCount = computed(
  () => props.transfers.filter((t) => t.status === 'uploading').length
)
</script>

<template>
  <section class="w-full h-full bg-[#181818] border-t border-[#2b2b2b] flex flex-col overflow-hidden">
    <!-- 30px VS Code Panel Header Bar -->
    <div class="h-[30px] px-2 border-b border-[#2b2b2b] flex items-center justify-between gap-2 shrink-0 select-none">
      <!-- Left Main Tabs -->
      <div class="flex items-center gap-4 h-full shrink-0">
        <button
          class="relative h-full fs-xs uppercase tracking-wider flex items-center gap-1.5 transition-colors"
          :class="activeTab === 'logs' ? 'text-white' : 'text-[#858585] hover:text-[#cccccc]'"
          @click="emit('update:activeTab', 'logs')"
        >
          <span>{{ t('panel.logs') }}</span>
          <span v-if="logTabs.length" class="text-[10px] font-mono text-[#7a7a7a]">({{ logTabs.length }})</span>
          <span v-if="activeTab === 'logs'" class="absolute bottom-0 left-0 right-0 h-[1.5px] bg-[#0078d4]" />
        </button>

        <button
          class="relative h-full fs-xs uppercase tracking-wider flex items-center gap-1.5 transition-colors"
          :class="activeTab === 'terminal' ? 'text-white' : 'text-[#858585] hover:text-[#cccccc]'"
          @click="emit('update:activeTab', 'terminal')"
        >
          <span>{{ t('panel.terminal') }}</span>
          <span v-if="terminalTabs.length" class="text-[10px] font-mono text-[#7a7a7a]">({{ terminalTabs.length }})</span>
          <span v-if="activeTab === 'terminal'" class="absolute bottom-0 left-0 right-0 h-[1.5px] bg-[#0078d4]" />
        </button>

        <button
          class="relative h-full fs-xs uppercase tracking-wider flex items-center gap-1.5 transition-colors"
          :class="activeTab === 'transfers' ? 'text-white' : 'text-[#858585] hover:text-[#cccccc]'"
          @click="emit('update:activeTab', 'transfers')"
        >
          <span>{{ t('panel.transfers') }}</span>
          <span
            v-if="activeTransferCount > 0"
            class="px-1 rounded-full bg-[#0078d4] text-white text-[9px] font-mono"
          >
            {{ activeTransferCount }}
          </span>
          <span v-else-if="transfers.length" class="text-[10px] font-mono text-[#7a7a7a]">({{ transfers.length }})</span>
          <span v-if="activeTab === 'transfers'" class="absolute bottom-0 left-0 right-0 h-[1.5px] bg-[#0078d4]" />
        </button>
      </div>

      <!-- Right Context-Sensitive Controls -->
      <div class="flex items-center gap-1 min-w-0">
        <!-- Logs Controls -->
        <template v-if="activeTab === 'logs'">
          <!-- View Mode Switcher (when multi-logs plugin enabled) -->
          <div
            v-if="isPluginEnabled('multi-logs')"
            class="flex items-center bg-[#252526] border border-[#333] rounded-[2px] p-0.5 mr-1"
          >
            <button
              class="px-1.5 h-[18px] rounded-[2px] text-[10px] flex items-center gap-1"
              :class="logViewMode === 'single' ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
              title="单容器视图"
              @click="logViewMode = 'single'"
            >
              <AlignLeft :size="10" />
              <span>单栏</span>
            </button>
            <button
              class="px-1.5 h-[18px] rounded-[2px] text-[10px] flex items-center gap-1"
              :class="logViewMode === 'split' ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
              title="跨服多容器并列分屏"
              @click="logViewMode = 'split'"
            >
              <Columns2 :size="10" />
              <span>分屏</span>
            </button>
            <button
              class="px-1.5 h-[18px] rounded-[2px] text-[10px] flex items-center gap-1"
              :class="logViewMode === 'timeline' ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
              title="跨服多容器按精确时间戳聚合"
              @click="logViewMode = 'timeline'"
            >
              <ListTree :size="10" />
              <span>时间线</span>
            </button>
          </div>

          <!-- Cross-Server Add Container Button -->
          <button
            v-if="isPluginEnabled('multi-logs')"
            class="px-1.5 h-[20px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] text-[10px] text-[#4fc1ff] flex items-center gap-1 mr-1"
            title="从任意服务器添加容器加入多日志对比"
            @click="openAddPicker"
          >
            <Plus :size="11" />
            <span>添加容器</span>
          </button>

          <!-- Filter + Regex -->
          <div class="relative flex items-center">
            <Search :size="11" class="absolute left-1.5 text-[#7a7a7a] pointer-events-none" />
            <input
              v-model="logFilter"
              type="text"
              class="ide-input h-[20px] w-[150px] pl-5 pr-1 text-[11px]"
              :class="regexError ? 'border-[#f48771]' : ''"
              :placeholder="useRegex ? '正则 (ERROR|500)...' : '过滤高亮关键字...'"
            />
          </div>
          <button
            class="ide-icon-btn sm"
            :class="{ active: useRegex }"
            title="切换正则表达式过滤 (.*)"
            @click="useRegex = !useRegex"
          >
            <Regex :size="12" />
          </button>
          <button
            class="ide-icon-btn sm"
            :class="{ active: logPaused }"
            :title="logPaused ? '恢复自动滚动' : '暂停滚动'"
            @click="logPaused = !logPaused"
          >
            <component :is="logPaused ? Play : Pause" :size="12" />
          </button>
          <button
            class="ide-icon-btn sm"
            :class="{ active: logWrap }"
            title="切换自动换行"
            @click="logWrap = !logWrap"
          >
            <WrapText :size="12" />
          </button>
          <button
            class="ide-icon-btn sm"
            :disabled="logTabs.length === 0"
            title="导出当前过滤/聚合日志为 .log 文件"
            @click="exportCurrentLogs"
          >
            <Download :size="12" />
          </button>
          <button
            class="ide-icon-btn sm"
            :disabled="!currentLog"
            title="清空当前日志屏幕"
            @click="currentLog && emit('clear-log', currentLog.id)"
          >
            <Trash2 :size="12" />
          </button>
          <button
            class="ide-icon-btn sm danger"
            :disabled="!currentLog || !currentLog.active"
            title="停止当前日志流"
            @click="currentLog && emit('stop-log', currentLog.id)"
          >
            <Square :size="11" />
          </button>
        </template>

        <!-- Terminal Controls -->
        <template v-else-if="activeTab === 'terminal'">
          <button
            v-if="isPluginEnabled('linux-manual')"
            class="px-1.5 h-[20px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] text-[10px] text-[#4ec9b0] flex items-center gap-1 mr-1"
            title="打开 Linux 排障命令手册并填入终端"
            @click="emit('open-snippets')"
          >
            <BookOpen :size="11" />
            <span>命令手册</span>
          </button>
          <button
            class="ide-icon-btn sm"
            title="为当前选中容器新建终端"
            @click="emit('new-terminal')"
          >
            <Plus :size="13" />
          </button>
          <button
            class="ide-icon-btn sm danger"
            :disabled="!activeTerminalId"
            title="关闭当前终端会话"
            @click="activeTerminalId && emit('close-terminal', activeTerminalId)"
          >
            <Trash2 :size="12" />
          </button>
        </template>

        <!-- Transfers Controls -->
        <template v-else-if="activeTab === 'transfers'">
          <button
            class="ide-icon-btn sm"
            :disabled="transfers.length === 0"
            title="清空已完成传输记录"
            @click="emit('clear-transfers')"
          >
            <Trash2 :size="12" />
          </button>
        </template>

        <span class="w-[1px] h-[14px] bg-[#333333] mx-0.5" />

        <button
          class="ide-icon-btn sm"
          :title="maximized ? '还原面板高度' : '最大化面板'"
          @click="emit('toggle-maximize')"
        >
          <component :is="maximized ? Minimize2 : Maximize2" :size="12" />
        </button>
        <button
          class="ide-icon-btn sm"
          title="隐藏底部面板"
          @click="emit('close-panel')"
        >
          <X :size="13" />
        </button>
      </div>
    </div>

    <!-- Cross-Server Add Container Log Bar -->
    <div
      v-if="activeTab === 'logs' && showAddPicker"
      class="px-3 py-1.5 bg-[#1d2229] border-b border-[#2f71e3]/40 flex items-center gap-2 flex-wrap shrink-0 text-[12px]"
    >
      <span class="text-[#4fc1ff] font-medium">跨服添加容器日志：</span>
      <select
        v-model.number="pickerServerId"
        class="ide-input h-[24px] w-[180px] text-[12px]"
        @change="onPickerServerChange"
      >
        <option v-for="srv in servers" :key="srv.id" :value="srv.id">
          {{ srv.name }} ({{ srv.host }})
        </option>
      </select>
      <select v-model="pickerContainer" class="ide-input h-[24px] w-[220px] font-mono text-[12px]">
        <option value="" disabled>选择目标容器...</option>
        <option v-for="c in pickerContainers" :key="c.id" :value="c.name">
          {{ c.name }} ({{ c.state }})
        </option>
      </select>
      <button
        class="px-2.5 h-[24px] rounded-[2px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white text-[11px]"
        :disabled="!pickerContainer"
        @click="confirmAddLogStream"
      >
        加入实时日志
      </button>
      <button class="ide-icon-btn sm" @click="showAddPicker = false"><X :size="12" /></button>
    </div>

    <!-- Panel Content Area -->
    <div class="flex-1 flex flex-col overflow-hidden min-h-0">
      <!-- LOGS VIEW -->
      <template v-if="activeTab === 'logs'">
        <!-- Sub-tabs for open log streams -->
        <div
          v-if="logTabs.length > 0"
          class="h-[24px] px-2 bg-[#141414] border-b border-[#252526] flex items-center gap-1 overflow-x-auto shrink-0 select-none"
        >
          <div
            v-for="lt in logTabs"
            :key="lt.id"
            class="group flex items-center gap-1.5 px-2 h-[20px] rounded-[2px] text-[11px] font-mono cursor-pointer shrink-0"
            :class="lt.id === activeLogId ? 'bg-[#2a2d2e] text-white' : 'text-[#858585] hover:text-[#cccccc]'"
            @click="emit('select-log', lt.id)"
          >
            <span class="w-2 h-2 rounded-full shrink-0" :style="{ backgroundColor: lt.color }" />
            <span>{{ lt.serverName }} / {{ lt.containerName }}</span>
            <span class="text-[9px] opacity-60">({{ lt.entries.length }})</span>
            <button
              class="opacity-60 hover:opacity-100 hover:text-white"
              title="关闭此日志标签"
              @click.stop="emit('close-log', lt.id)"
            >
              <X :size="10" />
            </button>
          </div>
        </div>

        <div
          v-if="logTabs.length === 0"
          class="flex-1 bg-[#141414] flex items-center justify-center text-[12px] text-[#6e6e6e]"
        >
          点击容器工具栏中的日志图标，或点击右上角「+ 添加容器」同时追踪多台服务器的容器日志
        </div>

        <!-- MODE A: Single Container Log -->
        <div
          v-else-if="logViewMode === 'single' && currentLog"
          ref="logContainerRef"
          class="flex-1 bg-[#141414] overflow-auto px-2.5 py-1.5 font-mono leading-[1.48] select-text"
          :style="{ fontSize: `${Math.max(11, (fontSize || 13) - 1)}px` }"
          :class="logWrap ? 'whitespace-pre-wrap break-all' : 'whitespace-pre'"
        >
          <div v-if="singleFilteredAll.length > renderWindow" class="pb-1.5">
            <button
              class="px-2 py-0.5 rounded-[2px] bg-[#252526] border border-[#333] text-[11px] text-[#4fc1ff]"
              @click="renderWindow += 500"
            >
              显示更早日志（当前渲染最新 {{ renderWindow }} / 共 {{ singleFilteredAll.length }} 行）
            </button>
          </div>
          <div
            v-for="(entry, i) in singleVisible"
            :key="i"
            :class="lineClass(entry.text)"
          >
            <span v-if="showTimestamps && entry.timeStr" class="text-[#6e7681] mr-2 select-none">{{ entry.timeStr }}</span>
            <template v-for="(seg, si) in splitHighlight(entry.text)" :key="si">
              <mark v-if="seg.hit" class="bg-[#d29922]/40 text-[#fff] rounded-[1px] px-0.5">{{ seg.text }}</mark>
              <template v-else>{{ seg.text }}</template>
            </template>
          </div>
        </div>

        <!-- MODE B: Multi-Server Side-by-Side Split View -->
        <div
          v-else-if="logViewMode === 'split'"
          class="flex-1 bg-[#141414] grid gap-px bg-[#2b2b2b] overflow-hidden min-h-0"
          :style="{ gridTemplateColumns: `repeat(${Math.min(4, Math.max(1, logTabs.length))}, minmax(0, 1fr))` }"
        >
          <div
            v-for="lt in logTabs.slice(0, 4)"
            :key="lt.id"
            class="bg-[#141414] flex flex-col min-w-0 min-h-0 overflow-hidden"
          >
            <div class="px-2 py-1 bg-[#1b1b1b] border-b border-[#2b2b2b] flex items-center justify-between gap-1 shrink-0 font-mono text-[11px]">
              <div class="flex items-center gap-1.5 min-w-0">
                <span class="w-2 h-2 rounded-full shrink-0" :style="{ backgroundColor: lt.color }" />
                <span class="truncate text-[#e5e5e5] font-medium">{{ lt.serverName }} / {{ lt.containerName }}</span>
              </div>
              <div class="flex items-center gap-1 shrink-0">
                <span class="text-[10px] text-[#7a7a7a]">{{ lt.entries.length }}</span>
                <button class="text-[#7a7a7a] hover:text-white" @click="emit('close-log', lt.id)"><X :size="11" /></button>
              </div>
            </div>
            <div
              class="flex-1 overflow-auto px-2 py-1 font-mono leading-[1.45] select-text"
              :style="{ fontSize: `${Math.max(11, (fontSize || 13) - 1.5)}px` }"
              :class="logWrap ? 'whitespace-pre-wrap break-all' : 'whitespace-pre'"
            >
              <div
                v-for="(entry, i) in splitFiltered(lt)"
                :key="i"
                :class="lineClass(entry.text)"
              >
                <span v-if="showTimestamps && entry.timeStr" class="text-[#6e7681] mr-1.5 select-none">{{ entry.timeStr }}</span>
                <template v-for="(seg, si) in splitHighlight(entry.text)" :key="si">
                  <mark v-if="seg.hit" class="bg-[#d29922]/40 text-[#fff] rounded-[1px] px-0.5">{{ seg.text }}</mark>
                  <template v-else>{{ seg.text }}</template>
                </template>
              </div>
            </div>
          </div>
        </div>

        <!-- MODE C: Unified Chronological Timeline across Servers -->
        <div
          v-else-if="logViewMode === 'timeline'"
          ref="logContainerRef"
          class="flex-1 bg-[#141414] overflow-auto px-2.5 py-1.5 font-mono leading-[1.5] select-text"
          :style="{ fontSize: `${Math.max(11, (fontSize || 13) - 1)}px` }"
          :class="logWrap ? 'whitespace-pre-wrap break-all' : 'whitespace-pre'"
        >
          <div v-if="mergedTimelineAll.length > renderWindow" class="pb-1.5">
            <button
              class="px-2 py-0.5 rounded-[2px] bg-[#252526] border border-[#333] text-[11px] text-[#4fc1ff]"
              @click="renderWindow += 500"
            >
              加载更早聚合日志（当前渲染最新 {{ renderWindow }} / 共 {{ mergedTimelineAll.length }} 行）
            </button>
          </div>
          <div
            v-for="row in mergedTimelineVisible"
            :key="row.key"
            :class="lineClass(row.text)"
          >
            <span class="text-[#6e7681] mr-1.5 select-none">{{ row.timeStr || '--:--:--.---' }}</span>
            <span
              class="inline-block px-1.5 mr-1.5 rounded-[2px] text-[10px] font-semibold select-none"
              :style="{ color: row.color, backgroundColor: `${row.color}20` }"
            >
              {{ row.serverName }}/{{ row.containerName }}
            </span>
            <template v-for="(seg, si) in splitHighlight(row.text)" :key="si">
              <mark v-if="seg.hit" class="bg-[#d29922]/40 text-[#fff] rounded-[1px] px-0.5">{{ seg.text }}</mark>
              <template v-else>{{ seg.text }}</template>
            </template>
          </div>
        </div>
      </template>

      <!-- TERMINAL VIEW -->
      <template v-else-if="activeTab === 'terminal'">
        <div
          v-if="terminalTabs.length > 0"
          class="h-[24px] px-2 bg-[#141414] border-b border-[#252526] flex items-center gap-1 overflow-x-auto shrink-0 select-none"
        >
          <div
            v-for="tt in terminalTabs"
            :key="tt.id"
            class="flex items-center gap-1.5 px-2 h-[20px] rounded-[2px] text-[11px] font-mono cursor-pointer shrink-0"
            :class="tt.id === activeTerminalId ? 'bg-[#2a2d2e] text-white' : 'text-[#858585] hover:text-[#cccccc]'"
            @click="emit('select-terminal', tt.id)"
          >
            <span
              class="w-1.5 h-1.5 rounded-full"
              :class="tt.exited ? 'bg-[#666]' : 'bg-[#4ec9b0]'"
            />
            <span>{{ tt.title }}</span>
            <button
              class="opacity-60 hover:opacity-100 hover:text-white"
              title="关闭终端"
              @click.stop="emit('close-terminal', tt.id)"
            >
              <X :size="10" />
            </button>
          </div>
        </div>

        <div
          v-if="terminalTabs.length === 0"
          class="flex-1 bg-[#141414] flex items-center justify-center text-[11px] text-[#6e6e6e]"
        >
          点击容器工具栏中的终端图标，或点击右上角 + 进入容器交互式 Shell
        </div>

        <div v-else class="flex-1 relative overflow-hidden bg-[#141414]">
          <div
            v-for="tt in terminalTabs"
            :key="tt.id"
            v-show="tt.id === activeTerminalId"
            class="w-full h-full"
          >
            <TerminalInstance
              :session-id="tt.id"
              :font-size="fontSize || 13"
              @exited="(id) => emit('terminal-exited', id)"
            />
          </div>
        </div>
      </template>

      <!-- TRANSFERS VIEW -->
      <template v-else-if="activeTab === 'transfers'">
        <div
          v-if="transfers.length === 0"
          class="flex-1 bg-[#141414] flex items-center justify-center text-[11px] text-[#6e6e6e]"
        >
          将本地 .jar / dist 文件夹直接拖入容器挂载目录区域即可触发并发 SFTP 上传
        </div>

        <div v-else class="flex-1 bg-[#141414] overflow-y-auto divide-y divide-[#232323]">
          <div
            v-for="tr in transfers"
            :key="tr.transferId"
            class="px-3 py-1.5 flex items-center justify-between gap-3 text-[11px] hover:bg-[#1e1e1e]"
          >
            <div class="flex items-center gap-2 min-w-0 flex-1">
              <Loader2 v-if="tr.status === 'uploading'" :size="13" class="text-[#4fc1ff] animate-spin shrink-0" />
              <CheckCircle2 v-else-if="tr.status === 'done'" :size="13" class="text-[#4ec9b0] shrink-0" />
              <AlertCircle v-else :size="13" class="text-[#f48771] shrink-0" />

              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-1.5 font-mono">
                  <span class="text-[#e5e5e5] truncate">{{ tr.label }}</span>
                  <span class="text-[#6e6e6e]">→</span>
                  <span class="text-[#858585] truncate">{{ tr.targetDir }}</span>
                  <Archive v-if="tr.backedUp" :size="11" class="text-[#4fc1ff] shrink-0" title="已自动备份旧文件" />
                </div>
                <div v-if="tr.status === 'error'" class="text-[10px] text-[#f48771] truncate">
                  {{ tr.error }}
                </div>
                <div v-else class="mt-1 flex items-center gap-2">
                  <div class="flex-1 h-[3px] bg-[#2c2c2c] overflow-hidden max-w-[260px]">
                    <div
                      class="h-full transition-all"
                      :class="tr.status === 'done' ? 'bg-[#4ec9b0]' : 'bg-[#0078d4]'"
                      :style="{ width: `${tr.percent.toFixed(1)}%` }"
                    />
                  </div>
                  <span class="text-[10px] font-mono text-[#858585]">
                    {{ tr.doneFiles }}/{{ tr.totalFiles }} 文件 · {{ formatBytes(tr.doneBytes) }}/{{ formatBytes(tr.totalBytes) }} ({{ tr.percent.toFixed(0) }}%)
                  </span>
                </div>
              </div>
            </div>

            <div class="flex items-center gap-1 shrink-0">
              <button
                v-if="tr.status === 'done' && tr.containerName"
                class="ide-icon-btn sm warn"
                :title="`立即重启关联容器 ${tr.containerName}`"
                @click="emit('restart-after-transfer', tr.serverId, tr.containerName)"
              >
                <RotateCw :size="12" />
              </button>
            </div>
          </div>
        </div>
      </template>
    </div>
  </section>
</template>
