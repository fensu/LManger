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
} from 'lucide-vue-next'
import type { LogTabItem, TerminalTabItem, TransferProgress } from '../types'
import TerminalInstance from './TerminalInstance.vue'
import { useI18n } from '../i18n'

const { t } = useI18n()

const props = defineProps<{
  activeTab: 'logs' | 'terminal' | 'transfers'
  maximized: boolean
  logTabs: LogTabItem[]
  activeLogId: string | null
  terminalTabs: TerminalTabItem[]
  activeTerminalId: string | null
  transfers: TransferProgress[]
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
  (e: 'select-terminal', id: string): void
  (e: 'close-terminal', id: string): void
  (e: 'new-terminal'): void
  (e: 'terminal-exited', id: string): void
  (e: 'restart-after-transfer', serverId: number, containerName: string): void
  (e: 'clear-transfers'): void
}>()

const logFilter = ref('')
const logPaused = ref(false)
const logWrap = ref(false)
const logContainerRef = ref<HTMLDivElement | null>(null)

const currentLog = computed(() => props.logTabs.find((t) => t.id === props.activeLogId) || null)

const filteredLogLines = computed(() => {
  if (!currentLog.value) return []
  const q = logFilter.value.trim().toLowerCase()
  if (!q) return currentLog.value.lines
  return currentLog.value.lines.filter((l) => l.toLowerCase().includes(q))
})

watch(
  () => currentLog.value?.lines.length,
  async () => {
    if (logPaused.value) return
    await nextTick()
    if (logContainerRef.value) {
      logContainerRef.value.scrollTop = logContainerRef.value.scrollHeight
    }
  }
)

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
      <div class="flex items-center gap-4 h-full">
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

      <!-- Right Context-Sensitive Icon-Only Controls -->
      <div class="flex items-center gap-0.5">
        <!-- Logs Controls -->
        <template v-if="activeTab === 'logs'">
          <div class="relative flex items-center mr-1">
            <Search :size="11" class="absolute left-1.5 text-[#7a7a7a]" />
            <input
              v-model="logFilter"
              type="text"
              class="ide-input h-[20px] w-[150px] pl-5 text-[11px]"
              placeholder="过滤关键字 (ERROR)..."
            />
          </div>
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
            :disabled="!currentLog"
            title="清空日志屏幕"
            @click="currentLog && emit('clear-log', currentLog.id)"
          >
            <Trash2 :size="12" />
          </button>
          <button
            class="ide-icon-btn sm danger"
            :disabled="!currentLog || !currentLog.active"
            title="停止日志流"
            @click="currentLog && emit('stop-log', currentLog.id)"
          >
            <Square :size="11" />
          </button>
        </template>

        <!-- Terminal Controls -->
        <template v-else-if="activeTab === 'terminal'">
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

        <span class="w-[1px] h-[14px] bg-[#333333] mx-1" />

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

    <!-- Panel Content Area -->
    <div class="flex-1 flex flex-col overflow-hidden min-h-0">
      <!-- LOGS VIEW -->
      <template v-if="activeTab === 'logs'">
        <!-- Sub-tabs for multiple log streams -->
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
            <span
              class="w-1.5 h-1.5 rounded-full"
              :class="lt.active ? 'bg-[#4ec9b0]' : 'bg-[#666]'"
            />
            <span>{{ lt.title }}</span>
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
          v-if="!currentLog"
          class="flex-1 bg-[#141414] flex items-center justify-center text-[11px] text-[#6e6e6e]"
        >
          点击容器工具栏中的日志图标即可实时拉取 docker logs -f
        </div>

        <div
          v-else
          ref="logContainerRef"
          class="flex-1 bg-[#141414] overflow-auto px-2.5 py-1.5 font-mono leading-[1.48] select-text"
          :style="{ fontSize: `${Math.max(11, (fontSize || 13) - 0.5)}px` }"
          :class="logWrap ? 'whitespace-pre-wrap break-all' : 'whitespace-pre'"
        >
          <div
            v-for="(line, i) in filteredLogLines"
            :key="i"
            :class="lineClass(line)"
          >
            {{ line }}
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
