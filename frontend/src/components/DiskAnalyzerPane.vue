<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { NModal } from 'naive-ui'
import {
  HardDrive,
  RefreshCw,
  X,
  Play,
  Folder,
  File as FileIcon,
  FolderOpen,
  Terminal,
  Copy,
  Trash2,
  ShieldAlert,
  CheckCircle2,
  ChevronRight,
  ArrowUp,
  Layers,
} from 'lucide-vue-next'
import { api } from '../api'
import type {
  DiskDirNode,
  DiskFileEntry,
  DiskOverview,
  DiskScanPlan,
  DiskScanReport,
  Server,
} from '../types'

const props = defineProps<{
  server: Server
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'browse-dir', remotePath: string): void
  (e: 'open-terminal-at', remotePath: string): void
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

// --- Zero-upload Partition Overview ---
const loadingOverview = ref(false)
const overview = ref<DiskOverview | null>(null)
const showDockerDF = ref(false)

// --- Scan Parameters & Transparent Plan Modal ---
const targetPath = ref('/')
const remoteBinPath = ref('/tmp/lmanger-du')
const topN = ref(50)
const oneFs = ref(true)
const autoCleanup = ref(true)

const preparingPlan = ref(false)
const planModalOpen = ref(false)
const currentPlan = ref<DiskScanPlan | null>(null)

// --- Scan Result & Drill-Down ---
const scanning = ref(false)
const report = ref<DiskScanReport | null>(null)
const resultTab = ref<'dirs' | 'files'>('dirs')
const drillNode = ref<DiskDirNode | null>(null)

async function loadOverview() {
  loadingOverview.value = true
  try {
    overview.value = await api.diskGetOverview(props.server.id)
  } catch (err: any) {
    emit('notify', `读取服务器磁盘分区失败: ${err}`)
  } finally {
    loadingOverview.value = false
  }
}

async function openTransparentPlan(pathOverride?: string) {
  if (pathOverride) {
    targetPath.value = pathOverride
  }
  preparingPlan.value = true
  try {
    currentPlan.value = await api.diskPreparePlan(
      props.server.id,
      targetPath.value.trim() || '/',
      remoteBinPath.value.trim() || '/tmp/lmanger-du',
      topN.value,
      oneFs.value,
      autoCleanup.value
    )
    planModalOpen.value = true
  } catch (err: any) {
    emit('notify', `准备扫描计划失败: ${err}`)
  } finally {
    preparingPlan.value = false
  }
}

async function refreshPlanInModal() {
  if (!planModalOpen.value) return
  try {
    currentPlan.value = await api.diskPreparePlan(
      props.server.id,
      targetPath.value.trim() || '/',
      remoteBinPath.value.trim() || '/tmp/lmanger-du',
      topN.value,
      oneFs.value,
      autoCleanup.value
    )
  } catch {
    // ignore
  }
}

async function confirmAndRunScan() {
  planModalOpen.value = false
  scanning.value = true
  try {
    const res = await api.diskExecuteScan({
      serverId: props.server.id,
      targetPath: targetPath.value.trim() || '/',
      remoteBinPath: remoteBinPath.value.trim() || '/tmp/lmanger-du',
      topN: topN.value,
      oneFs: oneFs.value,
      autoCleanup: autoCleanup.value,
      forceUpload: false,
    })
    report.value = res
    drillNode.value = null
    emit(
      'notify',
      `扫描完成：${formatBytes(res.totalBytes)}，耗时 ${(res.durationMs / 1000).toFixed(2)}s${res.cleanedUp ? '（临时工具已自动清理）' : ''}`
    )
  } catch (err: any) {
    emit('notify', `磁盘扫描失败: ${err}`)
  } finally {
    scanning.value = false
  }
}

const displayedChildren = computed<DiskDirNode[]>(() => {
  if (drillNode.value) return drillNode.value.children || []
  return report.value?.children || []
})

const currentBaseBytes = computed<number>(() => {
  if (drillNode.value) return Math.max(1, drillNode.value.bytes)
  return Math.max(1, report.value?.totalBytes || 1)
})

function onClickDirNode(node: DiskDirNode) {
  if (!node.isDir) return
  if (node.children && node.children.length > 0) {
    drillNode.value = node
    return
  }
  // Leaf beyond depth 2: offer to scan this exact subdirectory directly
  void openTransparentPlan(node.path)
}

function parentDirOf(p: string): string {
  const clean = p.replace(/\/+$/, '')
  const idx = clean.lastIndexOf('/')
  return idx <= 0 ? '/' : clean.slice(0, idx)
}

function confirmDeleteFile(file: DiskFileEntry) {
  const escaped = `'${file.path.replace(/'/g, `'\\''`)}'`
  emit('request-confirm', {
    title: '确认永久删除远程大文件',
    message: `确定要删除远端文件「${file.path.split('/').pop()}」（大小 ${formatBytes(file.size)}）吗？此操作不可撤销！`,
    detail: `等效执行命令：\nrm -f ${escaped}`,
    confirmText: '确认删除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      try {
        await api.deleteRemotePath(props.server.id, file.path)
        if (report.value) {
          report.value.topFiles = report.value.topFiles.filter((f) => f.path !== file.path)
        }
        emit('notify', `已删除 ${file.path}`)
      } catch (err: any) {
        emit('notify', `删除失败: ${err}`)
      }
    },
  })
}

function formatBytes(b: number): string {
  if (!b || b <= 0) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let idx = 0
  let v = b
  while (v >= 1024 && idx < units.length - 1) {
    v /= 1024
    idx++
  }
  return `${v.toFixed(idx === 0 ? 0 : idx >= 3 ? 2 : 1)} ${units[idx]}`
}

function pctBarClass(pct: number): string {
  if (pct >= 85) return 'bg-[#f48771]'
  if (pct >= 70) return 'bg-[#dcdcaa]'
  return 'bg-[#2f71e3]'
}

watch(
  () => props.server.id,
  () => {
    report.value = null
    drillNode.value = null
    targetPath.value = '/'
    void loadOverview()
  }
)

onMounted(() => {
  void loadOverview()
})
</script>

<template>
  <section class="w-full h-full bg-[#1e1e1e] flex flex-col overflow-hidden">
    <!-- Top Header -->
    <div class="px-3 py-1.5 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between gap-2 shrink-0 flex-wrap">
      <div class="flex items-center gap-2 min-w-0">
        <HardDrive :size="15" class="text-[#4fc1ff] shrink-0" />
        <span class="font-semibold fs-sm text-[#e5e5e5] truncate">
          磁盘空间分析器 · {{ server.name }} ({{ server.host }})
        </span>
        <span
          v-if="overview?.arch"
          class="px-1.5 py-0.5 rounded-[2px] bg-[#252526] border border-[#333] font-mono text-[11px] text-[#4ec9b0]"
        >
          linux/{{ overview.arch }}
        </span>
      </div>

      <div class="flex items-center gap-1.5">
        <button class="ide-icon-btn sm" title="刷新磁盘分区概览" @click="loadOverview">
          <RefreshCw :size="13" :class="{ 'animate-spin': loadingOverview }" />
        </button>
        <button class="ide-icon-btn sm" title="关闭磁盘分析器" @click="emit('close')">
          <X :size="14" />
        </button>
      </div>
    </div>

    <!-- Zero-Upload Partition Overview Strip -->
    <div class="px-3 py-2.5 bg-[#161616] border-b border-[#2b2b2b] space-y-2 shrink-0">
      <div class="flex items-center justify-between gap-2 flex-wrap">
        <span class="fs-xs text-[#999] font-medium">磁盘分区概览 (df 零上传实时读取，点击任意分区直接准备扫描)：</span>
        <button
          v-if="overview?.dockerDfOutput"
          class="px-2 h-[22px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] fs-xs text-[#4fc1ff] flex items-center gap-1"
          @click="showDockerDF = !showDockerDF"
        >
          <Layers :size="11" />
          <span>{{ showDockerDF ? '收起 Docker 空间概览' : '查看 Docker 空间概览 (docker system df)' }}</span>
        </button>
      </div>

      <div v-if="loadingOverview && !overview" class="fs-xs font-mono text-[#858585]">
        正在获取服务器分区信息...
      </div>
      <div v-else class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-2">
        <button
          v-for="p in overview?.partitions || []"
          :key="p.mountPoint"
          class="p-2 rounded-[4px] bg-[#1e1e1e] hover:bg-[#252526] border text-left transition-colors space-y-1"
          :class="targetPath === p.mountPoint ? 'border-[#2f71e3]' : 'border-[#2c2c2c]'"
          @click="openTransparentPlan(p.mountPoint)"
        >
          <div class="flex items-center justify-between gap-2 font-mono fs-xs">
            <span class="text-[#e5e5e5] font-semibold truncate">{{ p.mountPoint }}</span>
            <span
              class="font-semibold shrink-0"
              :class="p.usePercent >= 85 ? 'text-[#f48771]' : p.usePercent >= 70 ? 'text-[#dcdcaa]' : 'text-[#4fc1ff]'"
            >
              {{ p.usePercent.toFixed(0) }}%
            </span>
          </div>
          <div class="w-full h-[5px] rounded-full bg-[#2a2a2a] overflow-hidden">
            <div class="h-full" :class="pctBarClass(p.usePercent)" :style="{ width: `${Math.min(100, p.usePercent)}%` }" />
          </div>
          <div class="flex items-center justify-between font-mono text-[11px] text-[#858585]">
            <span>已用 {{ formatBytes(p.usedBytes) }} / {{ formatBytes(p.totalBytes) }}</span>
            <span>{{ p.fsType }}</span>
          </div>
        </button>
      </div>

      <pre
        v-if="showDockerDF && overview?.dockerDfOutput"
        class="p-2.5 rounded-[3px] bg-[#121212] border border-[#2b2b2b] font-mono fs-xs text-[#9cdcfe] overflow-x-auto select-text"
      >{{ overview.dockerDfOutput }}</pre>

      <!-- Custom Scan Target Bar -->
      <div class="pt-1 flex items-center gap-2 flex-wrap">
        <span class="fs-xs text-[#999]">扫描路径:</span>
        <input
          v-model="targetPath"
          type="text"
          class="ide-input w-[260px] font-mono fs-xs"
          placeholder="/ 或 /var/lib/docker"
          @keyup.enter="openTransparentPlan()"
        />
        <label class="flex items-center gap-1.5 fs-xs text-[#999] cursor-pointer">
          <input v-model="oneFs" type="checkbox" class="accent-[#2f71e3]" />
          <span>仅限同文件系统 (--one-fs)</span>
        </label>
        <button
          class="px-3.5 h-[28px] rounded-[3px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-xs font-medium flex items-center gap-1.5"
          :disabled="preparingPlan || scanning"
          @click="openTransparentPlan()"
        >
          <Play :size="12" />
          <span>{{ scanning ? '并发扫描中...' : preparingPlan ? '准备中...' : '透明上传并极速扫描' }}</span>
        </button>
      </div>
    </div>

    <!-- Scan Results Body -->
    <div class="flex-1 flex flex-col min-h-0 overflow-hidden">
      <div v-if="scanning" class="flex-1 flex flex-col items-center justify-center gap-2 text-[#858585] fs-sm font-mono">
        <RefreshCw :size="22" class="animate-spin text-[#4fc1ff]" />
        <div>正在通过 lmanger-du 并发扫描 {{ targetPath }} ...</div>
        <div class="fs-xs text-[#6e6e6e]">8 协程并行 lstat + Inode 硬链接去重 + 自动跳过 /proc /sys /dev</div>
      </div>

      <div v-else-if="!report" class="flex-1 flex flex-col items-center justify-center gap-2 text-[#6e6e6e] fs-sm">
        <HardDrive :size="32" class="opacity-40" />
        <div>点击上方任意分区卡片，或输入路径点击「透明上传并极速扫描」</div>
        <div class="fs-xs">上传前会明确弹窗展示工具名称、远端路径、完整执行命令与自动清理选项，绝不隐藏任何操作</div>
      </div>

      <template v-else>
        <!-- Report Summary + Tabs -->
        <div class="px-3 py-1.5 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between gap-2 flex-wrap shrink-0">
          <div class="flex items-center gap-2">
            <button
              class="px-2.5 h-[26px] rounded-[3px] fs-xs font-medium"
              :class="resultTab === 'dirs' ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
              @click="resultTab = 'dirs'"
            >
              目录占用排行
            </button>
            <button
              class="px-2.5 h-[26px] rounded-[3px] fs-xs font-medium"
              :class="resultTab === 'files' ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
              @click="resultTab = 'files'"
            >
              Top {{ report.topFiles.length }} 最大单文件
            </button>
          </div>

          <div class="flex items-center gap-2 font-mono fs-xs text-[#999] flex-wrap">
            <span>路径: <b class="text-[#e5e5e5]">{{ report.rootPath }}</b></span>
            <span>·</span>
            <span>总计: <b class="text-[#4fc1ff]">{{ formatBytes(report.totalBytes) }}</b></span>
            <span>·</span>
            <span>{{ report.totalFiles.toLocaleString() }} 文件 / {{ report.totalDirs.toLocaleString() }} 目录</span>
            <span>·</span>
            <span class="text-[#4ec9b0]">耗时 {{ (report.durationMs / 1000).toFixed(2) }}s</span>
            <span
              v-if="report.cleanedUp"
              class="px-1.5 py-0.5 rounded-[2px] bg-[#1f5c35]/40 text-[#4ec9b0] inline-flex items-center gap-1"
            >
              <CheckCircle2 :size="11" />临时工具已清理
            </span>
          </div>
        </div>

        <!-- TAB 1: Directory Breakdown with Drill-down -->
        <div v-if="resultTab === 'dirs'" class="flex-1 flex flex-col min-h-0 overflow-hidden">
          <div
            v-if="drillNode"
            class="px-3 py-1.5 bg-[#161616] border-b border-[#252526] flex items-center justify-between fs-xs font-mono shrink-0"
          >
            <div class="flex items-center gap-1.5 text-[#4fc1ff]">
              <button class="px-2 h-[22px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] text-[#e5e5e5] flex items-center gap-1" @click="drillNode = null">
                <ArrowUp :size="12" />
                <span>返回上级 ({{ report.rootPath }})</span>
              </button>
              <ChevronRight :size="12" class="text-[#6e6e6e]" />
              <span>{{ drillNode.path }} ({{ formatBytes(drillNode.bytes) }})</span>
            </div>
            <button
              class="px-2 h-[22px] rounded-[2px] bg-[#2f71e3] text-white text-[11px]"
              @click="openTransparentPlan(drillNode.path)"
            >
              以该目录为根深度重扫
            </button>
          </div>

          <div class="flex-1 overflow-y-auto divide-y divide-[#232323] select-text">
            <div
              v-for="node in displayedChildren"
              :key="node.path"
              class="px-3 py-2 hover:bg-[#252526] flex items-center justify-between gap-3 transition-colors"
            >
              <div
                class="flex items-center gap-2 min-w-0 flex-1"
                :class="node.isDir ? 'cursor-pointer' : ''"
                @click="node.isDir && onClickDirNode(node)"
              >
                <component
                  :is="node.isDir ? Folder : FileIcon"
                  :size="15"
                  :class="node.isDir ? 'text-[#dcb67a]' : 'text-[#9cdcfe]'"
                  class="shrink-0"
                />
                <div class="min-w-0 flex-1">
                  <div class="flex items-center justify-between gap-2 font-mono fs-xs">
                    <span class="text-[#e5e5e5] truncate font-medium" :title="node.path">{{ node.path }}</span>
                    <span class="text-[#4fc1ff] font-semibold shrink-0">
                      {{ formatBytes(node.bytes) }}
                      <span class="text-[#858585] font-normal">
                        ({{ ((node.bytes / currentBaseBytes) * 100).toFixed(1) }}%)
                      </span>
                    </span>
                  </div>
                  <div class="mt-1 flex items-center gap-2">
                    <div class="flex-1 h-[5px] rounded-full bg-[#2a2a2a] overflow-hidden">
                      <div
                        class="h-full bg-[#2f71e3]"
                        :style="{ width: `${Math.max(1, (node.bytes / currentBaseBytes) * 100)}%` }"
                      />
                    </div>
                    <span class="font-mono text-[10px] text-[#7a7a7a] shrink-0 w-[90px] text-right">
                      {{ node.fileCount.toLocaleString() }} files
                    </span>
                  </div>
                </div>
              </div>

              <div class="flex items-center gap-1 shrink-0">
                <button
                  class="ide-icon-btn sm"
                  title="在 SFTP 文件浏览器中打开"
                  @click="emit('browse-dir', node.isDir ? node.path : parentDirOf(node.path))"
                >
                  <FolderOpen :size="13" />
                </button>
                <button
                  class="ide-icon-btn sm"
                  title="SSH 终端进入该目录"
                  @click="emit('open-terminal-at', node.isDir ? node.path : parentDirOf(node.path))"
                >
                  <Terminal :size="13" />
                </button>
                <button
                  class="ide-icon-btn sm"
                  title="复制完整路径"
                  @click="api.copyText(node.path); emit('notify', `已复制: ${node.path}`)"
                >
                  <Copy :size="12" />
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- TAB 2: Top N Largest Single Files -->
        <div v-else class="flex-1 overflow-y-auto divide-y divide-[#232323] select-text">
          <div v-if="report.topFiles.length === 0" class="p-6 text-center fs-xs text-[#6e6e6e]">
            未发现大文件
          </div>
          <div
            v-for="(f, idx) in report.topFiles"
            :key="f.path"
            class="px-3 py-2 hover:bg-[#252526] flex items-center justify-between gap-3 font-mono fs-xs"
          >
            <div class="flex items-center gap-2.5 min-w-0 flex-1">
              <span class="w-[26px] text-right text-[#7a7a7a] shrink-0">#{{ idx + 1 }}</span>
              <span class="w-[82px] text-[#f48771] font-semibold shrink-0 text-right">{{ formatBytes(f.size) }}</span>
              <span class="text-[#e5e5e5] truncate flex-1" :title="f.path">{{ f.path }}</span>
              <span class="text-[#7a7a7a] text-[11px] shrink-0 hidden md:inline">{{ f.modTime }}</span>
            </div>
            <div class="flex items-center gap-1 shrink-0">
              <button
                class="ide-icon-btn sm"
                title="在文件浏览器中定位父目录"
                @click="emit('browse-dir', parentDirOf(f.path))"
              >
                <FolderOpen :size="13" />
              </button>
              <button
                class="ide-icon-btn sm"
                title="复制文件路径"
                @click="api.copyText(f.path); emit('notify', `已复制: ${f.path}`)"
              >
                <Copy :size="12" />
              </button>
              <button
                class="ide-icon-btn sm danger"
                title="删除此文件 (强制二次确认)"
                @click="confirmDeleteFile(f)"
              >
                <Trash2 :size="12" />
              </button>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- 100% Transparent Upload & Execution Confirmation Modal -->
    <NModal
      v-model:show="planModalOpen"
      preset="card"
      title="确认透明上传并执行磁盘扫描"
      style="width: 620px; max-width: 94vw"
    >
      <div v-if="currentPlan" class="space-y-3 fs-xs">
        <div class="p-2.5 rounded-[4px] bg-[#cca700]/10 border border-[#cca700]/40 flex items-start gap-2 text-[#dcdcaa]">
          <ShieldAlert :size="16" class="shrink-0 mt-0.5" />
          <div>
            LManger 绝不隐藏任何服务器文件写入操作。为获得比系统 `du` 快 5~10 倍的并发扫描速度，将在你确认后执行以下透明步骤：
          </div>
        </div>

        <div class="space-y-2 p-3 rounded-[4px] bg-[#161616] border border-[#2b2b2b] font-mono">
          <div class="flex justify-between">
            <span class="text-[#858585]">目标服务器与架构:</span>
            <span class="text-[#e5e5e5]">{{ server.name }} ({{ server.host }}) · linux/{{ currentPlan.arch }}</span>
          </div>
          <div class="flex justify-between">
            <span class="text-[#858585]">扫描工具文件:</span>
            <span class="text-[#4fc1ff]">
              {{ currentPlan.binaryName }} ({{ formatBytes(currentPlan.binarySizeBytes) }})
              <span v-if="currentPlan.alreadyUploaded" class="text-[#4ec9b0]">[远端已存在，免上传]</span>
              <span v-else class="text-[#dcdcaa]">[将通过 SFTP 上传]</span>
            </span>
          </div>
          <div class="flex items-center justify-between gap-2 pt-1">
            <span class="text-[#858585] shrink-0">远端存放路径:</span>
            <input
              v-model="remoteBinPath"
              type="text"
              class="ide-input flex-1 max-w-[340px] font-mono fs-xs"
              @blur="refreshPlanInModal"
            />
          </div>
        </div>

        <div class="space-y-1">
          <div class="text-[#999]">将执行的完整命令：</div>
          <pre class="p-2.5 rounded-[3px] bg-[#121212] border border-[#2b2b2b] font-mono text-[#dcdcaa] whitespace-pre-wrap break-all select-text">{{ currentPlan.execCommand }}</pre>
        </div>

        <div class="space-y-1">
          <label class="flex items-center gap-2 cursor-pointer text-[#e5e5e5]">
            <input v-model="autoCleanup" type="checkbox" class="accent-[#2f71e3]" />
            <span>扫描完成后自动清理临时工具：</span>
            <code class="px-1.5 py-0.5 rounded-[2px] bg-[#252526] text-[#4ec9b0]">{{ currentPlan.cleanupCommand }}</code>
          </label>
        </div>

        <div class="flex items-center justify-end gap-2 pt-2 border-t border-[#2b2b2b]">
          <button
            class="px-3.5 h-[30px] rounded-[3px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] text-[#cccccc]"
            @click="planModalOpen = false"
          >
            取消
          </button>
          <button
            class="px-4 h-[30px] rounded-[3px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white font-medium"
            @click="confirmAndRunScan"
          >
            知晓并开始扫描
          </button>
        </div>
      </div>
    </NModal>
  </section>
</template>
