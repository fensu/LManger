<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import {
  Play,
  Square,
  RotateCw,
  ScrollText,
  Terminal,
  ExternalLink,
  RefreshCw,
  Unlink,
  Copy,
  Globe,
  FolderSync,
  FileUp,
  FolderUp,
  Archive,
  Bookmark,
  Plus,
  Trash2,
  Eye,
  EyeOff,
  ChevronDown,
  ChevronRight,
  FileCode2,
  Search,
  Layers,
  Cpu,
  Activity,
  Pencil,
  Check,
  X,
  Link2,
  Zap,
  Gauge,
  FolderOpen,
  Database,
} from 'lucide-vue-next'
import type {
  ConfigBookmark,
  ContainerDetail,
  ContainerGPUUsage,
  ContainerNote,
  ContainerStats,
  MountSyncMapping,
  SelectedTarget,
  Server,
} from '../types'
import { getRoleMeta, ROLE_META } from '../types'
import { api } from '../api'
import { useI18n } from '../i18n'
import { isPluginEnabled } from '../plugins/registry'

const { t } = useI18n()

const props = defineProps<{
  selected: SelectedTarget | null
  server: Server | null
  detail: ContainerDetail | null
  stats: ContainerStats | null
  loadingStats: boolean
  note: ContainerNote | null
  mountMappings: MountSyncMapping[]
  loading: boolean
  actionBusy: boolean
  bookmarks: ConfigBookmark[]
  defaultBackup: boolean
  gpuUsages: ContainerGPUUsage[]
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
  (e: 'refresh-stats'): void
  (e: 'control', action: 'start' | 'stop' | 'restart'): void
  (e: 'open-logs'): void
  (e: 'open-terminal'): void
  (e: 'open-host-path-terminal', remotePath: string): void
  (e: 'browse-remote-dir', remotePath: string): void
  (e: 'open-redis'): void
  (e: 'open-es'): void
  (e: 'open-external-terminal'): void
  (e: 'open-radar'): void
  (e: 'unbind'): void
  (e: 'change-role', role: string): void
  (e: 'save-note', remark: string, tags: string): void
  (e: 'save-mount-mapping', remotePath: string, localPath: string, autoBackup: boolean): void
  (e: 'delete-mount-mapping', remotePath: string): void
  (e: 'upload-paths', remoteDir: string, localPaths: string[], backup: boolean): void
  (e: 'open-config', title: string, remotePath: string): void
  (e: 'add-bookmark'): void
  (e: 'delete-bookmark', bookmark: ConfigBookmark): void
  (e: 'copy-notice', msg: string): void
}>()

const backupBeforeUpload = ref(props.defaultBackup)
const envExpanded = ref(false)
const showSensitive = ref(false)
const envFilter = ref('')
const quickPathOpen = ref(false)
const quickPathInput = ref('')
const roleMenuOpen = ref(false)
const editingNote = ref(false)
const noteDraft = ref('')

watch(
  () => `${props.selected?.serverId}:${props.selected?.containerName}`,
  () => {
    editingNote.value = false
  }
)

function startEditNote() {
  noteDraft.value = props.note?.remark || ''
  editingNote.value = true
}

function submitNote() {
  emit('save-note', noteDraft.value.trim(), props.note?.tags || '')
  editingNote.value = false
}

function getMapping(remotePath: string): MountSyncMapping | undefined {
  return props.mountMappings.find((m) => m.remotePath === remotePath)
}

function isLikelyFile(remotePath: string): boolean {
  const base = remotePath.split('/').pop() || ''
  return /\.(jar|war|yaml|yml|json|conf|cfg|ini|env|properties|xml|toml|sh|py|js|ts|txt|crt|key|pem)$/i.test(base)
}

function isEditableConfigFile(remotePath: string): boolean {
  const base = remotePath.split('/').pop() || ''
  return /\.(yaml|yml|json|conf|cfg|ini|env|properties|xml|toml|sh|txt)$/i.test(base)
}

async function bindLocalPathForMount(remotePath: string) {
  try {
    let picked = ''
    if (isLikelyFile(remotePath)) {
      picked = await api.pickSingleLocalFile()
    } else {
      picked = await api.pickLocalDirectory()
    }
    if (picked) {
      emit('save-mount-mapping', remotePath, picked, backupBeforeUpload.value)
    }
  } catch {
    // cancelled
  }
}

function quickSyncMappedMount(mapping: MountSyncMapping) {
  emit('upload-paths', mapping.remotePath, [mapping.localPath], backupBeforeUpload.value)
}

watch(
  () => props.defaultBackup,
  (v) => {
    backupBeforeUpload.value = v
  }
)

// Register Wails native file/folder drop handler (useDropTarget=false avoids Windows HiDPI & child-element filtering bugs)
onMounted(() => {
  api.onFileDrop((x: number, y: number, paths: string[]) => {
    if (!paths || paths.length === 0 || !props.selected || !props.detail) return

    const findMountAt = (px: number, py: number): string | null => {
      const el = document.elementFromPoint(px, py) as HTMLElement | null
      const dropEl = el?.closest('[data-remote-dir]') as HTMLElement | null
      return dropEl?.getAttribute('data-remote-dir') || null
    }

    const dpr = window.devicePixelRatio || 1
    let remoteDir = findMountAt(x, y)
    if (!remoteDir && dpr !== 1) {
      remoteDir = findMountAt(x / dpr, y / dpr)
    }
    // Fallback: if container only has 1 mount, target it directly
    if (!remoteDir && props.detail.mounts.length === 1) {
      remoteDir = props.detail.mounts[0].source
    }

    if (remoteDir) {
      emit('upload-paths', remoteDir, paths, backupBeforeUpload.value)
    } else {
      emit('copy-notice', '请将文件或文件夹直接拖放到具体的某一行挂载目录上（或点击该行右侧 📁 按钮选择文件夹）')
    }
  }, false)
})

onUnmounted(() => {
  api.offFileDrop()
})

const isRedisContainer = computed(() => {
  if (!props.selected) return false
  if (props.selected.roleTag === 'cache') return true
  const nameImg = `${props.selected.containerName} ${props.detail?.image || ''}`.toLowerCase()
  if (/redis|valkey/.test(nameImg)) return true
  return (props.detail?.ports || []).some((p) => p.containerPort === '6379')
})

const isESContainer = computed(() => {
  if (!props.selected) return false
  if (props.selected.roleTag === 'es') return true
  const nameImg = `${props.selected.containerName} ${props.detail?.image || ''}`.toLowerCase()
  if (/elastic|opensearch|\bes\b/.test(nameImg)) return true
  return (props.detail?.ports || []).some((p) => p.containerPort === '9200')
})

const filteredEnv = computed(() => {
  const list = props.detail?.env || []
  const q = envFilter.value.trim().toLowerCase()
  if (!q) return list
  return list.filter(
    (item) => item.key.toLowerCase().includes(q) || (!item.sensitive && item.value.toLowerCase().includes(q))
  )
})

const uptimeText = computed(() => {
  if (!props.detail) return '-'
  if (!props.detail.running) return props.detail.state || 'stopped'
  if (!props.detail.startedAt) return 'running'
  const started = new Date(props.detail.startedAt).getTime()
  if (Number.isNaN(started)) return 'running'
  const diffSec = Math.max(0, Math.floor((Date.now() - started) / 1000))
  const days = Math.floor(diffSec / 86400)
  const hrs = Math.floor((diffSec % 86400) / 3600)
  const mins = Math.floor((diffSec % 3600) / 60)
  if (days > 0) return `Up ${days}d ${hrs}h`
  if (hrs > 0) return `Up ${hrs}h ${mins}m`
  return `Up ${mins}m`
})

async function copyText(text: string, label = '已复制') {
  try {
    await api.copyText(text)
    emit('copy-notice', `${label}: ${text}`)
  } catch {
    navigator.clipboard?.writeText(text)
    emit('copy-notice', `${label}: ${text}`)
  }
}

function openPortInBrowser(hostPort: string) {
  if (!props.server || !hostPort) return
  api.openBrowserURL(`http://${props.server.host}:${hostPort}`)
}

async function pickFilesToMount(remoteDir: string) {
  try {
    const paths = await api.pickLocalFiles()
    if (paths && paths.length > 0) {
      emit('upload-paths', remoteDir, paths, backupBeforeUpload.value)
    }
  } catch {
    // cancelled
  }
}

async function pickDirToMount(remoteDir: string) {
  try {
    const dir = await api.pickLocalDirectory()
    if (dir) {
      emit('upload-paths', remoteDir, [dir], backupBeforeUpload.value)
    }
  } catch {
    // cancelled
  }
}

function openQuickRemoteFile() {
  const p = quickPathInput.value.trim()
  if (!p) return
  const parts = p.split('/')
  const title = parts[parts.length - 1] || p
  emit('open-config', title, p)
  quickPathOpen.value = false
  quickPathInput.value = ''
}

function selectRole(role: string) {
  roleMenuOpen.value = false
  emit('change-role', role)
}
</script>

<template>
  <section class="flex-1 h-full bg-[#1f1f1f] flex flex-col overflow-hidden min-w-0">
    <!-- Empty State -->
    <div
      v-if="!selected"
      class="flex-1 flex flex-col items-center justify-center text-[#6e6e6e] gap-2 select-none"
    >
      <Layers :size="36" :stroke-width="1.2" class="opacity-40" />
      <div class="fs-base text-[#858585]">{{ t('ws.emptyTitle') }}</div>
      <div class="fs-xs font-mono text-[#5c5c5c]">
        {{ t('ws.emptySub') }}
      </div>
    </div>

    <!-- Container Active Workspace -->
    <template v-else>
      <!-- Top Compact 36px Toolbar (VS Code Editor Header Style) -->
      <header class="h-[36px] px-3 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between gap-2 shrink-0">
        <!-- Left Breadcrumb / Identity -->
        <div class="flex items-center gap-2 min-w-0">
          <span
            class="w-[8px] h-[8px] rounded-full shrink-0"
            :class="detail?.running ? 'bg-[#4ec9b0]' : detail ? 'bg-[#f48771]' : 'bg-[#666]'"
            :title="detail?.state || 'loading'"
          />
          <span class="fs-lg font-semibold text-[#e5e5e5] truncate">
            {{ selected.containerName }}
          </span>
          <span
            v-if="server"
            class="fs-xs font-mono text-[#858585] bg-[#252526] border border-[#333] px-1.5 py-0 rounded-[2px] shrink-0"
            :title="`${server.username}@${server.host}:${server.port}`"
          >
            {{ server.name }} · {{ server.host }}
          </span>

          <!-- Role Tag Switcher (only if bound to project) -->
          <div v-if="selected.projectContainerId" class="relative shrink-0">
            <button
              class="role-badge fs-xs cursor-pointer"
              :class="`role-${selected.roleTag || 'other'}`"
              title="点击切换容器角色标签"
              @click="roleMenuOpen = !roleMenuOpen"
            >
              {{ getRoleMeta(selected.roleTag).short }}
            </button>
            <div
              v-if="roleMenuOpen"
              class="absolute left-0 top-7 z-40 bg-[#252526] border border-[#3c3c3c] rounded-[4px] py-1 w-[190px] shadow-lg"
            >
              <button
                v-for="(meta, key) in ROLE_META"
                :key="key"
                class="w-full px-2.5 py-1.5 text-left fs-xs hover:bg-[#04395e] hover:text-white flex items-center gap-2"
                @click="selectRole(key)"
              >
                <span class="role-badge fs-xs" :class="`role-${key}`">
                  {{ meta.short }}
                </span>
                <span class="text-[#cccccc] truncate">{{ meta.label }}</span>
              </button>
            </div>
          </div>
        </div>

        <!-- Right Quick Refresh & Unbind only (main actions moved below Remark bar for visibility) -->
        <div class="flex items-center gap-1 shrink-0">
          <button
            class="ide-icon-btn"
            :disabled="loading"
            title="刷新容器元数据 (docker inspect)"
            @click="emit('refresh')"
          >
            <RefreshCw :size="14" :class="{ 'animate-spin': loading }" />
          </button>
          <button
            v-if="selected.projectContainerId"
            class="ide-icon-btn danger"
            title="从当前项目移除此容器"
            @click="emit('unbind')"
          >
            <Unlink :size="14" />
          </button>
        </div>
      </header>

      <!-- Workspace Body -->
      <div class="flex-1 overflow-y-auto px-3 py-2.5 space-y-3 select-text">
        <!-- Container Remark / Note Bar -->
        <div class="px-2.5 py-1.5 rounded-[2px] border border-[#2b2b2b] bg-[#181818] flex items-center justify-between gap-2">
          <div v-if="!editingNote" class="flex items-center gap-2 min-w-0 flex-1">
            <span class="fs-xs text-[#7a7a7a] shrink-0">备注:</span>
            <span
              v-if="note?.remark"
              class="fs-sm text-[#dcdcaa] truncate"
              :title="note.remark"
            >
              {{ note.remark }}
            </span>
            <span v-else class="fs-xs text-[#5c5c5c] italic">
              点击右侧铅笔添加容器用途备注（如：订单核心服务 - 负责人）
            </span>
          </div>
          <div v-else class="flex items-center gap-1.5 flex-1">
            <input
              v-model="noteDraft"
              type="text"
              class="ide-input flex-1 fs-sm"
              placeholder="输入容器用途备注，回车保存..."
              @keyup.enter="submitNote"
              @keyup.esc="editingNote = false"
            />
            <button class="ide-icon-btn sm success" title="保存备注" @click="submitNote">
              <Check :size="13" />
            </button>
            <button class="ide-icon-btn sm" title="取消" @click="editingNote = false">
              <X :size="13" />
            </button>
          </div>
          <button
            v-if="!editingNote"
            class="ide-icon-btn sm"
            title="编辑容器备注"
            @click="startEditNote"
          >
            <Pencil :size="12" />
          </button>
        </div>

        <!-- Dedicated Action Toolbar (below Remark bar, color-coded for instant clarity) -->
        <div class="px-2.5 py-2 rounded-[3px] border border-[#2b2b2b] bg-[#181818] flex items-center justify-between gap-2 flex-wrap select-none">
          <div class="flex items-center gap-1.5 flex-wrap">
            <!-- Start (Green) -->
            <button
              class="inline-flex items-center gap-1 px-2.5 h-[28px] rounded-[3px] fs-xs font-medium text-white bg-[#16a34a] hover:bg-[#15803d] disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
              :disabled="actionBusy || detail?.running"
              title="docker start"
              @click="emit('control', 'start')"
            >
              <Play :size="13" />
              <span>{{ t('ws.start') }}</span>
            </button>

            <!-- Stop (Red) -->
            <button
              class="inline-flex items-center gap-1 px-2.5 h-[28px] rounded-[3px] fs-xs font-medium text-white bg-[#dc2626] hover:bg-[#b91c1c] disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
              :disabled="actionBusy || !detail?.running"
              title="docker stop"
              @click="emit('control', 'stop')"
            >
              <Square :size="12" />
              <span>{{ t('ws.stop') }}</span>
            </button>

            <!-- Restart (Yellow / Amber) -->
            <button
              class="inline-flex items-center gap-1 px-2.5 h-[28px] rounded-[3px] fs-xs font-medium text-white bg-[#d97706] hover:bg-[#b45309] disabled:opacity-35 disabled:cursor-not-allowed transition-colors"
              :disabled="actionBusy"
              title="docker restart"
              @click="emit('control', 'restart')"
            >
              <RotateCw :size="13" :class="{ 'animate-spin': actionBusy }" />
              <span>{{ t('ws.restart') }}</span>
            </button>

            <span class="w-[1px] h-[18px] bg-[#333333] mx-1" />

            <!-- Logs -->
            <button
              class="inline-flex items-center gap-1 px-2.5 h-[28px] rounded-[3px] fs-xs font-medium bg-[#252526] hover:bg-[#2a2d2e] border border-[#3a3a3a] text-[#4fc1ff] transition-colors"
              title="docker logs -f"
              @click="emit('open-logs')"
            >
              <ScrollText :size="13" />
              <span>{{ t('ws.logs') }}</span>
            </button>

            <!-- Built-in Terminal -->
            <button
              class="inline-flex items-center gap-1 px-2.5 h-[28px] rounded-[3px] fs-xs font-medium bg-[#252526] hover:bg-[#2a2d2e] border border-[#3a3a3a] text-[#4ec9b0] transition-colors"
              title="docker exec -it"
              @click="emit('open-terminal')"
            >
              <Terminal :size="13" />
              <span>{{ t('ws.terminal') }}</span>
            </button>

            <!-- External Terminal -->
            <button
              class="ide-icon-btn border border-[#3a3a3a] bg-[#252526] h-[28px] w-[28px]"
              title="External Terminal"
              @click="emit('open-external-terminal')"
            >
              <ExternalLink :size="13" />
            </button>

            <!-- Redis Browser (prominent when Redis container detected & plugin enabled) -->
            <button
              v-if="isRedisContainer && isPluginEnabled('redis-browser')"
              class="inline-flex items-center gap-1.5 px-3 h-[28px] rounded-[3px] fs-xs font-semibold text-white bg-[#e11d48] hover:bg-[#be123c] transition-colors ml-1"
              title="Redis Browser (Tiny RDM)"
              @click="emit('open-redis')"
            >
              <Database :size="13" />
              <span>{{ t('ws.redisData') }}</span>
            </button>

            <!-- Elasticsearch Browser (prominent when ES container detected & plugin enabled) -->
            <button
              v-if="isESContainer && isPluginEnabled('es-browser')"
              class="inline-flex items-center gap-1.5 px-3 h-[28px] rounded-[3px] fs-xs font-semibold text-white bg-[#7c3aed] hover:bg-[#6d28d9] transition-colors ml-1"
              title="Elasticsearch Browser (SSH Tunnel)"
              @click="emit('open-es')"
            >
              <Database :size="13" />
              <span>ES 浏览器</span>
            </button>
          </div>
        </div>

        <!-- Loading Skeleton Strip -->
        <div v-if="loading && !detail" class="text-[11px] font-mono text-[#858585] py-4">
          正在执行 docker inspect 获取容器元数据...
        </div>

        <template v-else-if="detail">
          <!-- 0. Active GPU Attribution Strip (when container uses NVIDIA GPU) -->
          <div
            v-if="gpuUsages.length > 0"
            class="px-2.5 py-1.5 rounded-[2px] border border-[#c586c0]/40 bg-[#c586c0]/10 flex items-center justify-between gap-2 flex-wrap"
          >
            <div class="flex items-center gap-2 flex-wrap font-mono fs-xs">
              <span class="inline-flex items-center gap-1 text-[#d8a6ff] font-semibold">
                <Cpu :size="13" />
                GPU 任务关联
              </span>
              <span
                v-for="gu in gpuUsages"
                :key="`${gu.gpuIndex}-${gu.pid}`"
                class="px-1.5 py-0.5 rounded-[2px] bg-[#1b1b1b] border border-[#c586c0]/35 text-[#e5e5e5]"
              >
                GPU {{ gu.gpuIndex }} ({{ gu.gpuName }}) · {{ (gu.usedMemMb / 1024).toFixed(1) }}/{{ (gu.memTotalMb / 1024).toFixed(1) }} GB · PID {{ gu.pid }}
              </span>
            </div>
            <button
              class="ide-icon-btn sm accent"
              title="打开宿主机 GPU / Top 进程雷达"
              @click="emit('open-radar')"
            >
              <Activity :size="13" />
            </button>
          </div>

          <!-- 1. Compact Metadata Bar -->
          <div class="grid grid-cols-2 lg:grid-cols-4 gap-px bg-[#2b2b2b] border border-[#2b2b2b] rounded-[2px] overflow-hidden fs-sm">
            <div class="bg-[#1b1b1b] px-2.5 py-2">
              <div class="fs-xs text-[#7a7a7a] uppercase">状态 / 运行时间</div>
              <div class="font-mono mt-0.5 flex items-center gap-1.5">
                <span :class="detail.running ? 'text-[#4ec9b0]' : 'text-[#f48771]'">
                  {{ uptimeText }}
                </span>
                <span v-if="detail.pid > 0" class="text-[#6e6e6e]">PID:{{ detail.pid }}</span>
              </div>
            </div>
            <div class="bg-[#1b1b1b] px-2.5 py-2 min-w-0">
              <div class="fs-xs text-[#7a7a7a] uppercase">镜像</div>
              <div class="font-mono text-[#d4d4d4] mt-0.5 truncate" :title="detail.image">
                {{ detail.image }}
              </div>
            </div>
            <div class="bg-[#1b1b1b] px-2.5 py-2">
              <div class="fs-xs text-[#7a7a7a] uppercase">容器 ID / 重启策略</div>
              <div class="font-mono text-[#d4d4d4] mt-0.5 flex items-center gap-1.5">
                <span>{{ detail.shortId }}</span>
                <span class="text-[#7a7a7a]">· {{ detail.restartPolicy || 'no' }} ({{ detail.restartCount }})</span>
              </div>
            </div>
            <div class="bg-[#1b1b1b] px-2.5 py-2 min-w-0">
              <div class="fs-xs text-[#7a7a7a] uppercase">网络</div>
              <div class="font-mono text-[#9cdcfe] mt-0.5 truncate" :title="detail.networks.join(', ')">
                {{ detail.networks.join(', ') || '-' }}
              </div>
            </div>
          </div>

          <!-- 1.5 Live docker stats Bar -->
          <div
            v-if="detail.running"
            class="border border-[#2b2b2b] rounded-[2px] bg-[#1b1b1b] px-2.5 py-1.5 flex items-center justify-between gap-3 flex-wrap"
          >
            <div class="flex items-center gap-4 flex-wrap font-mono fs-xs">
              <span class="inline-flex items-center gap-1 text-[#bbbbbb] font-sans font-semibold">
                <Gauge :size="13" class="text-[#4fc1ff]" />
                实时资源
              </span>
              <template v-if="stats">
                <span>CPU <strong class="text-[#4fc1ff]">{{ stats.cpuPerc }}</strong></span>
                <span>内存 <strong class="text-[#4ec9b0]">{{ stats.memUsage }}</strong> ({{ stats.memPerc }})</span>
                <span>网络 <strong class="text-[#d4d4d4]">{{ stats.netIo }}</strong></span>
                <span>磁盘 <strong class="text-[#d4d4d4]">{{ stats.blockIo }}</strong></span>
                <span>PIDs <strong class="text-[#dcdcaa]">{{ stats.pids }}</strong></span>
              </template>
              <span v-else class="text-[#7a7a7a]">
                {{ loadingStats ? '正在采集 docker stats...' : '点击右侧刷新获取实时占用' }}
              </span>
            </div>
            <button
              class="ide-icon-btn sm"
              :disabled="loadingStats"
              title="刷新 docker stats 实时资源占用"
              @click="emit('refresh-stats')"
            >
              <RefreshCw :size="12" :class="{ 'animate-spin': loadingStats }" />
            </button>
          </div>

          <!-- 2. Port Mappings -->
          <div class="border border-[#2b2b2b] rounded-[2px] bg-[#1b1b1b]">
            <div class="h-[30px] px-2.5 border-b border-[#2b2b2b] flex items-center justify-between select-none">
              <span class="fs-xs font-semibold text-[#bbbbbb] uppercase tracking-wide">
                端口映射 ({{ detail.ports.length }})
              </span>
            </div>
            <div class="p-2 flex flex-wrap gap-1.5">
              <span v-if="detail.ports.length === 0" class="fs-sm text-[#6e6e6e]">无暴露端口</span>
              <div
                v-for="(p, idx) in detail.ports"
                :key="idx"
                class="group inline-flex items-center gap-1.5 px-2 py-0.5 bg-[#252526] border border-[#333] rounded-[2px] font-mono fs-sm"
              >
                <span v-if="p.hostPort" class="text-[#4fc1ff]">{{ p.hostPort }}</span>
                <span v-else class="text-[#6e6e6e]">-</span>
                <span class="text-[#6e6e6e]">→</span>
                <span class="text-[#cccccc]">{{ p.containerPort }}/{{ p.protocol }}</span>
                <template v-if="p.hostPort && server">
                  <button
                    class="ide-icon-btn sm"
                    :title="`复制 ${server.host}:${p.hostPort}`"
                    @click="copyText(`${server.host}:${p.hostPort}`, '已复制端口地址')"
                  >
                    <Copy :size="11" />
                  </button>
                  <button
                    class="ide-icon-btn sm accent"
                    :title="`在浏览器打开 http://${server.host}:${p.hostPort}`"
                    @click="openPortInBrowser(p.hostPort)"
                  >
                    <Globe :size="11" />
                  </button>
                </template>
              </div>
            </div>
          </div>

          <!-- 3. Mounts & Drag-Drop SFTP Deployment -->
          <div class="border border-[#2b2b2b] rounded-[2px] bg-[#1b1b1b]">
            <div class="h-[30px] px-2.5 border-b border-[#2b2b2b] flex items-center justify-between select-none">
              <div class="flex items-center gap-2">
                <FolderSync :size="14" class="text-[#4ec9b0]" />
                <span class="fs-xs font-semibold text-[#bbbbbb] uppercase tracking-wide">
                  挂载目录 · 拖拽发版 ({{ detail.mounts.length }})
                </span>
              </div>
              <div class="flex items-center gap-1.5">
                <button
                  class="flex items-center gap-1 px-2 h-[22px] rounded-[2px] fs-xs border transition-colors"
                  :class="
                    backupBeforeUpload
                      ? 'border-[#0078d4] bg-[#0078d4]/20 text-[#4fc1ff]'
                      : 'border-[#333] bg-transparent text-[#858585] hover:text-[#cccccc]'
                  "
                  title="上传前自动将宿主机同名旧文件重命名为 .bak.时间戳"
                  @click="backupBeforeUpload = !backupBeforeUpload"
                >
                  <Archive :size="11" />
                  <span>自动备份</span>
                </button>
              </div>
            </div>

            <div class="divide-y divide-[#252526]">
              <div v-if="detail.mounts.length === 0" class="px-2.5 py-2 fs-sm text-[#6e6e6e]">
                该容器未配置宿主机挂载目录
              </div>
              <div
                v-for="(m, idx) in detail.mounts"
                :key="idx"
                class="wails-drop-zone group px-2.5 py-2 border border-transparent hover:bg-[#252526] transition-colors space-y-1"
                :data-remote-dir="m.source"
                :title="`将本地文件或文件夹直接拖入此处，确认后自动备份并覆盖 ${m.source}`"
              >
                <div class="flex items-center justify-between gap-2">
                  <div class="min-w-0 flex-1 font-mono fs-sm">
                    <div class="flex items-center gap-1.5 min-w-0">
                      <span
                        class="text-[10px] px-1 rounded-[2px] shrink-0"
                        :class="m.rw ? 'bg-[#4ec9b0]/15 text-[#4ec9b0]' : 'bg-[#858585]/20 text-[#858585]'"
                      >
                        {{ m.rw ? 'RW' : 'RO' }}
                      </span>
                      <span class="text-[#e5e5e5] truncate">{{ m.source }}</span>
                      <span class="text-[#6e6e6e] shrink-0">→</span>
                      <span class="text-[#858585] truncate">{{ m.destination }}</span>
                    </div>
                  </div>

                  <!-- Micro Icon Actions -->
                  <div class="flex items-center gap-0.5 shrink-0">
                    <button
                      class="ide-icon-btn sm accent"
                      title="浏览远程实时文件列表 (SFTP 目录树，支持拖拽上传/下载/删除)"
                      @click="emit('browse-remote-dir', m.source)"
                    >
                      <FolderOpen :size="13" />
                    </button>
                    <button
                      v-if="getMapping(m.source)"
                      class="ide-icon-btn sm success"
                      :title="`一键同步本地路径 → 远程 (${getMapping(m.source)!.localPath})`"
                      @click="quickSyncMappedMount(getMapping(m.source)!)"
                    >
                      <Zap :size="13" />
                    </button>
                    <button
                      class="ide-icon-btn sm"
                      :class="{ 'text-[#4fc1ff]': Boolean(getMapping(m.source)) }"
                      :title="isLikelyFile(m.source) ? '绑定本地文件路径 (记住路径以便一键同步)' : '绑定本地文件夹路径 (记住路径以便一键同步)'"
                      @click="bindLocalPathForMount(m.source)"
                    >
                      <Link2 :size="12" />
                    </button>
                    <button
                      v-if="isEditableConfigFile(m.source)"
                      class="ide-icon-btn sm warn"
                      title="在 CodeMirror 中直接在线编辑此文件"
                      @click="emit('open-config', m.source.split('/').pop() || m.source, m.source)"
                    >
                      <FileCode2 :size="12" />
                    </button>
                    <button
                      class="ide-icon-btn sm accent"
                      title="选择本地文件覆盖上传"
                      @click="pickFilesToMount(m.source)"
                    >
                      <FileUp :size="12" />
                    </button>
                    <button
                      v-if="!isLikelyFile(m.source)"
                      class="ide-icon-btn sm success"
                      title="选择本地文件夹递归覆盖上传"
                      @click="pickDirToMount(m.source)"
                    >
                      <FolderUp :size="12" />
                    </button>
                    <button
                      class="ide-icon-btn sm success"
                      title="SSH 直接进入该宿主机目录 (文件则自动进入其所在目录)"
                      @click="emit('open-host-path-terminal', m.source)"
                    >
                      <Terminal :size="12" />
                    </button>
                    <button
                      class="ide-icon-btn sm"
                      title="复制宿主机路径"
                      @click="copyText(m.source, '已复制路径')"
                    >
                      <Copy :size="11" />
                    </button>
                  </div>
                </div>

                <!-- Bound Local Path Memory Strip -->
                <div
                  v-if="getMapping(m.source)"
                  class="pl-7 flex items-center justify-between gap-2 fs-xs font-mono text-[#4fc1ff]/90 bg-[#151518] px-2 py-0.5 rounded-[2px]"
                >
                  <span class="truncate" :title="getMapping(m.source)!.localPath">
                    本地记忆: {{ getMapping(m.source)!.localPath }}
                  </span>
                  <div class="flex items-center gap-1 shrink-0">
                    <button
                      class="px-1.5 h-[18px] rounded-[2px] bg-[#04395e] hover:bg-[#0078d4] text-white font-sans text-[11px] flex items-center gap-0.5"
                      title="备份并同步覆盖远程文件"
                      @click="quickSyncMappedMount(getMapping(m.source)!)"
                    >
                      <Zap :size="10" />
                      <span>同步</span>
                    </button>
                    <button
                      class="ide-icon-btn sm danger"
                      title="解除本地路径绑定"
                      @click="emit('delete-mount-mapping', m.source)"
                    >
                      <X :size="10" />
                    </button>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- 4. Config File Bookmarks & Quick Remote Edit -->
          <div class="border border-[#2b2b2b] rounded-[2px] bg-[#1b1b1b]">
            <div class="h-[28px] px-2.5 border-b border-[#2b2b2b] flex items-center justify-between select-none">
              <div class="flex items-center gap-1.5">
                <Bookmark :size="13" class="text-[#dcdcaa]" />
                <span class="text-[11px] font-semibold text-[#bbbbbb] uppercase tracking-wide">
                  快捷配置书签 ({{ bookmarks.length }})
                </span>
              </div>
              <div class="flex items-center gap-0.5">
                <button
                  class="ide-icon-btn sm accent"
                  title="临时打开任意远程配置文件路径"
                  @click="quickPathOpen = !quickPathOpen"
                >
                  <FileCode2 :size="13" />
                </button>
                <button
                  v-if="selected.projectContainerId"
                  class="ide-icon-btn sm"
                  title="收藏常用配置文件路径 (如 nginx.conf / application-prod.yml)"
                  @click="emit('add-bookmark')"
                >
                  <Plus :size="13" />
                </button>
              </div>
            </div>

            <!-- Inline quick open path input -->
            <div v-if="quickPathOpen" class="px-2.5 py-1.5 border-b border-[#2b2b2b] flex items-center gap-1.5 bg-[#181818]">
              <input
                v-model="quickPathInput"
                type="text"
                class="ide-input flex-1 font-mono text-[11px]"
                placeholder="输入宿主机配置文件绝对路径，如 /etc/nginx/nginx.conf，回车打开"
                @keyup.enter="openQuickRemoteFile"
              />
              <button
                class="px-2 h-[24px] rounded-[2px] bg-[#0078d4] hover:bg-[#1a8ad9] text-white text-[11px]"
                @click="openQuickRemoteFile"
              >
                打开
              </button>
            </div>

            <div class="p-2 flex flex-wrap gap-1.5">
              <span v-if="bookmarks.length === 0" class="text-[11px] text-[#6e6e6e]">
                {{
                  selected.projectContainerId
                    ? '暂无书签，点击右上角 + 收藏高频配置文件'
                    : '将容器绑定到项目后可持久化收藏配置书签，或点击右侧图标直接打开远程文件'
                }}
              </span>
              <div
                v-for="bm in bookmarks"
                :key="bm.id"
                class="group inline-flex items-center gap-1.5 pl-2 pr-1 py-0.5 bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] rounded-[2px] cursor-pointer"
                :title="bm.remotePath"
                @click="emit('open-config', bm.title, bm.remotePath)"
              >
                <FileCode2 :size="12" class="text-[#dcdcaa] shrink-0" />
                <span class="text-[11px] text-[#e5e5e5]">{{ bm.title }}</span>
                <span class="text-[10px] font-mono text-[#7a7a7a] max-w-[180px] truncate">{{ bm.remotePath }}</span>
                <button
                  class="ide-icon-btn sm danger opacity-0 group-hover:opacity-100"
                  title="删除书签"
                  @click.stop="emit('delete-bookmark', bm)"
                >
                  <Trash2 :size="10" />
                </button>
              </div>
            </div>
          </div>

          <!-- 5. Environment Variables (Collapsible) -->
          <div class="border border-[#2b2b2b] rounded-[2px] bg-[#1b1b1b]">
            <div
              class="h-[28px] px-2.5 flex items-center justify-between cursor-pointer hover:bg-[#252526] select-none"
              :class="{ 'border-b border-[#2b2b2b]': envExpanded }"
              @click="envExpanded = !envExpanded"
            >
              <div class="flex items-center gap-1.5">
                <component :is="envExpanded ? ChevronDown : ChevronRight" :size="13" class="text-[#858585]" />
                <span class="text-[11px] font-semibold text-[#bbbbbb] uppercase tracking-wide">
                  环境变量 ({{ detail.env.length }})
                </span>
              </div>
              <div v-if="envExpanded" class="flex items-center gap-1" @click.stop>
                <div class="relative flex items-center">
                  <Search :size="11" class="absolute left-1.5 text-[#7a7a7a]" />
                  <input
                    v-model="envFilter"
                    type="text"
                    class="ide-input h-[20px] w-[140px] pl-5 text-[11px]"
                    placeholder="过滤 Key..."
                  />
                </div>
                <button
                  class="ide-icon-btn sm"
                  :class="{ active: showSensitive }"
                  :title="showSensitive ? '隐藏敏感值 (密码/密钥)' : '显示敏感值 (密码/密钥)'"
                  @click="showSensitive = !showSensitive"
                >
                  <component :is="showSensitive ? EyeOff : Eye" :size="12" />
                </button>
              </div>
            </div>

            <div v-if="envExpanded" class="max-h-[260px] overflow-y-auto divide-y divide-[#252526] font-mono text-[11px]">
              <div
                v-for="ev in filteredEnv"
                :key="ev.key"
                class="group px-2.5 py-1 flex items-center justify-between gap-2 hover:bg-[#252526]"
              >
                <div class="flex items-center gap-2 min-w-0 flex-1">
                  <span class="text-[#9cdcfe] shrink-0">{{ ev.key }}</span>
                  <span class="text-[#555]">=</span>
                  <span
                    class="truncate"
                    :class="ev.sensitive && !showSensitive ? 'text-[#6e6e6e] tracking-widest' : 'text-[#ce9178]'"
                  >
                    {{ ev.sensitive && !showSensitive ? '••••••••' : ev.value }}
                  </span>
                </div>
                <button
                  class="ide-icon-btn sm opacity-0 group-hover:opacity-100"
                  title="复制值"
                  @click="copyText(ev.value, `已复制 ${ev.key}`)"
                >
                  <Copy :size="11" />
                </button>
              </div>
            </div>
          </div>
        </template>
      </div>
    </template>
  </section>
</template>
