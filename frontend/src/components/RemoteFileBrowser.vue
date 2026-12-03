<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import {
  Folder,
  File as FileIcon,
  ArrowUp,
  RefreshCw,
  FolderPlus,
  FileUp,
  FolderUp,
  Terminal,
  X,
  FileCode2,
  Download,
  Trash2,
  Pencil,
  Copy,
  Check,
} from 'lucide-vue-next'
import { api } from '../api'
import type { RemoteEntry } from '../types'

const props = defineProps<{
  serverId: number
  initialPath: string
  refreshToken: number
  defaultBackup: boolean
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'open-config', title: string, remotePath: string): void
  (e: 'upload-paths', remoteDir: string, localPaths: string[], backup: boolean): void
  (e: 'open-terminal-at', remotePath: string): void
  (e: 'delete-entry', entry: RemoteEntry): void
  (e: 'notify', msg: string): void
}>()

const currentPath = ref(props.initialPath)
const pathInput = ref(props.initialPath)
const entries = ref<RemoteEntry[]>([])
const loading = ref(false)
const errorMsg = ref('')

// Right-click context menu state
const ctxMenu = ref<{ x: number; y: number; entry: RemoteEntry } | null>(null)

// Inline rename state
const renamingPath = ref<string | null>(null)
const renameDraft = ref('')

async function loadDir(targetPath: string) {
  loading.value = true
  errorMsg.value = ''
  ctxMenu.value = null
  renamingPath.value = null
  try {
    const res = await api.listRemoteDir(props.serverId, targetPath)
    currentPath.value = res.dirPath
    pathInput.value = res.dirPath
    entries.value = res.entries || []
  } catch (err: any) {
    errorMsg.value = String(err)
  } finally {
    loading.value = false
  }
}

function closeContextMenu() {
  ctxMenu.value = null
}

onMounted(() => {
  loadDir(props.initialPath)
  window.addEventListener('click', closeContextMenu)
})

onBeforeUnmount(() => {
  window.removeEventListener('click', closeContextMenu)
})

watch(
  () => `${props.serverId}:${props.initialPath}`,
  () => {
    loadDir(props.initialPath)
  }
)

watch(
  () => props.refreshToken,
  () => {
    if (currentPath.value) loadDir(currentPath.value)
  }
)

function goUp() {
  if (!currentPath.value || currentPath.value === '/') return
  const parts = currentPath.value.split('/').filter(Boolean)
  parts.pop()
  const parent = '/' + parts.join('/')
  loadDir(parent)
}

function isEditable(name: string): boolean {
  return /\.(yaml|yml|json|conf|cfg|ini|env|properties|xml|toml|sh|txt|log|py|js|ts|md)$/i.test(name)
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

function openContextMenu(e: MouseEvent, entry: RemoteEntry) {
  const menuW = 175
  const menuH = 230
  const x = Math.min(e.clientX, window.innerWidth - menuW - 8)
  const y = Math.min(e.clientY, window.innerHeight - menuH - 8)
  ctxMenu.value = { x, y, entry }
}

function startRename(entry: RemoteEntry) {
  ctxMenu.value = null
  renamingPath.value = entry.path
  renameDraft.value = entry.name
}

async function submitRename(entry: RemoteEntry) {
  const nextName = renameDraft.value.trim()
  if (!nextName || nextName === entry.name) {
    renamingPath.value = null
    return
  }
  if (nextName.includes('/') || nextName.includes('\\')) {
    emit('notify', '文件名不能包含路径分隔符 / 或 \\')
    return
  }
  const parent = currentPath.value === '/' ? '' : currentPath.value
  const newPath = `${parent}/${nextName}`
  try {
    await api.renameRemotePath(props.serverId, entry.path, newPath)
    emit('notify', `已重命名: ${entry.name} → ${nextName}`)
    renamingPath.value = null
    await loadDir(currentPath.value)
  } catch (err: any) {
    emit('notify', `重命名失败: ${err}`)
  }
}

async function handleMkdir() {
  const name = window.prompt('请输入要新建的远程文件夹名称：')
  if (!name || !name.trim()) return
  const clean = name.trim().replace(/^\/+|\/+$/g, '')
  const full = currentPath.value === '/' ? `/${clean}` : `${currentPath.value}/${clean}`
  try {
    await api.makeRemoteDir(props.serverId, full)
    emit('notify', `已创建目录 ${full}`)
    await loadDir(currentPath.value)
  } catch (err: any) {
    emit('notify', `创建目录失败: ${err}`)
  }
}

async function handlePickFiles() {
  try {
    const paths = await api.pickLocalFiles()
    if (paths && paths.length > 0) {
      emit('upload-paths', currentPath.value, paths, props.defaultBackup)
    }
  } catch {
    // cancelled
  }
}

async function handlePickDir() {
  try {
    const dir = await api.pickLocalDirectory()
    if (dir) {
      emit('upload-paths', currentPath.value, [dir], props.defaultBackup)
    }
  } catch {
    // cancelled
  }
}

async function handleDownload(entry: RemoteEntry) {
  ctxMenu.value = null
  try {
    const saved = await api.downloadRemoteFile(props.serverId, entry.path)
    if (saved) {
      emit('notify', `已下载至 ${saved}`)
    }
  } catch (err: any) {
    emit('notify', `下载失败: ${err}`)
  }
}

function handleCopyPath(entry: RemoteEntry) {
  ctxMenu.value = null
  api.copyText(entry.path)
  emit('notify', `已复制路径: ${entry.path}`)
}

function onRowClick(entry: RemoteEntry) {
  if (renamingPath.value === entry.path) return
  if (entry.isDir) {
    loadDir(entry.path)
  }
}
</script>

<template>
  <section
    class="wails-drop-zone h-full bg-[#1b1b1b] border-l border-[#2b2b2b] flex flex-col overflow-hidden"
    :data-remote-dir="currentPath"
  >
    <!-- Top Compact 36px Header -->
    <header class="h-[36px] px-2.5 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between gap-1.5 shrink-0">
      <div class="flex items-center gap-1 min-w-0 flex-1">
        <button class="ide-icon-btn sm" title="返回上级目录" @click="goUp">
          <ArrowUp :size="13" />
        </button>
        <input
          v-model="pathInput"
          type="text"
          class="ide-input flex-1 min-w-0 font-mono fs-xs"
          title="输入远程绝对路径按回车跳转"
          @keyup.enter="loadDir(pathInput)"
        />
      </div>

      <div class="flex items-center gap-0.5 shrink-0">
        <button class="ide-icon-btn sm" :disabled="loading" title="刷新远程目录" @click="loadDir(currentPath)">
          <RefreshCw :size="12" :class="{ 'animate-spin': loading }" />
        </button>
        <button class="ide-icon-btn sm" title="新建远程文件夹" @click="handleMkdir">
          <FolderPlus :size="13" />
        </button>
        <button class="ide-icon-btn sm accent" title="上传本地文件到当前目录" @click="handlePickFiles">
          <FileUp :size="13" />
        </button>
        <button class="ide-icon-btn sm success" title="上传本地文件夹到当前目录" @click="handlePickDir">
          <FolderUp :size="13" />
        </button>
        <button class="ide-icon-btn sm success" title="SSH 进入当前目录" @click="emit('open-terminal-at', currentPath)">
          <Terminal :size="12" />
        </button>
        <button class="ide-icon-btn sm" title="关闭远程文件浏览" @click="emit('close')">
          <X :size="14" />
        </button>
      </div>
    </header>

    <!-- Drop & right-click hint strip -->
    <div class="px-2.5 py-1 bg-[#141414] border-b border-[#252526] flex items-center justify-between fs-xs text-[#7a7a7a] shrink-0 select-none">
      <span>可拖入文件/文件夹上传 · 右键条目可重命名或删除</span>
      <span class="font-mono">{{ entries.length }} 项</span>
    </div>

    <!-- File Table -->
    <div class="flex-1 overflow-y-auto select-text">
      <div v-if="loading && entries.length === 0" class="p-4 text-center fs-sm font-mono text-[#858585]">
        正在加载远程目录...
      </div>
      <div v-else-if="errorMsg" class="p-3 fs-xs font-mono text-[#f48771]">
        {{ errorMsg }}
      </div>
      <div v-else-if="entries.length === 0" class="p-6 text-center fs-sm text-[#6e6e6e]">
        当前目录为空，可拖入文件或文件夹上传
      </div>
      <div v-else class="divide-y divide-[#232323]">
        <div
          v-for="item in entries"
          :key="item.path"
          class="group px-2.5 py-1.5 flex items-center justify-between gap-2 hover:bg-[#252526] transition-colors"
          :class="item.isDir ? 'cursor-pointer' : ''"
          @click="onRowClick(item)"
          @contextmenu.prevent="openContextMenu($event, item)"
        >
          <div class="flex items-center gap-2 min-w-0 flex-1">
            <Folder v-if="item.isDir" :size="14" class="text-[#dcb67a] shrink-0" />
            <FileIcon v-else :size="13" class="text-[#9cdcfe] shrink-0" />

            <!-- Inline Rename Input -->
            <div v-if="renamingPath === item.path" class="flex items-center gap-1 flex-1" @click.stop>
              <input
                v-model="renameDraft"
                type="text"
                class="ide-input flex-1 font-mono fs-xs"
                @keyup.enter="submitRename(item)"
                @keyup.esc="renamingPath = null"
              />
              <button class="ide-icon-btn sm success" title="确认重命名" @click="submitRename(item)">
                <Check :size="12" />
              </button>
              <button class="ide-icon-btn sm" title="取消" @click="renamingPath = null">
                <X :size="12" />
              </button>
            </div>

            <!-- Normal File/Dir Row -->
            <div v-else class="min-w-0 flex-1">
              <div
                class="truncate font-mono fs-sm"
                :class="item.name.includes('.bak.') ? 'text-[#858585]' : 'text-[#e5e5e5]'"
                :title="`${item.name} (右键可重命名/删除)`"
              >
                {{ item.name }}
              </div>
              <div class="flex items-center gap-3 font-mono text-[11px] text-[#7a7a7a]">
                <span>{{ item.isDir ? '目录' : formatSize(item.size) }}</span>
                <span>{{ item.modTime }}</span>
              </div>
            </div>
          </div>

          <!-- Only safe non-destructive quick icons inline; delete/rename in right-click menu -->
          <div
            v-if="renamingPath !== item.path"
            class="flex items-center gap-0.5 shrink-0 opacity-75 group-hover:opacity-100"
            @click.stop
          >
            <button
              v-if="!item.isDir && isEditable(item.name)"
              class="ide-icon-btn sm warn"
              title="在线编辑"
              @click="emit('open-config', item.name, item.path)"
            >
              <FileCode2 :size="12" />
            </button>
            <button
              v-if="!item.isDir"
              class="ide-icon-btn sm accent"
              title="下载到本地"
              @click="handleDownload(item)"
            >
              <Download :size="12" />
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Native Desktop Right-Click Context Menu -->
    <div
      v-if="ctxMenu"
      class="fixed z-50 w-[175px] bg-[#222227] border border-[#3a3a44] rounded-[5px] shadow-2xl py-1 fs-xs text-[#e5e5e5] select-none"
      :style="{ left: ctxMenu.x + 'px', top: ctxMenu.y + 'px' }"
      @click.stop
    >
      <button
        v-if="!ctxMenu.entry.isDir && isEditable(ctxMenu.entry.name)"
        class="w-full px-3 py-1.5 hover:bg-[#2f71e3] hover:text-white flex items-center gap-2 text-left"
        @click="emit('open-config', ctxMenu.entry.name, ctxMenu.entry.path); closeContextMenu()"
      >
        <FileCode2 :size="13" />
        <span>在线编辑</span>
      </button>
      <button
        v-if="!ctxMenu.entry.isDir"
        class="w-full px-3 py-1.5 hover:bg-[#2f71e3] hover:text-white flex items-center gap-2 text-left"
        @click="handleDownload(ctxMenu.entry)"
      >
        <Download :size="13" />
        <span>下载到本地</span>
      </button>
      <button
        class="w-full px-3 py-1.5 hover:bg-[#2f71e3] hover:text-white flex items-center gap-2 text-left"
        @click="startRename(ctxMenu.entry)"
      >
        <Pencil :size="13" />
        <span>重命名</span>
      </button>
      <button
        class="w-full px-3 py-1.5 hover:bg-[#2f71e3] hover:text-white flex items-center gap-2 text-left"
        @click="handleCopyPath(ctxMenu.entry)"
      >
        <Copy :size="13" />
        <span>复制绝对路径</span>
      </button>
      <button
        class="w-full px-3 py-1.5 hover:bg-[#2f71e3] hover:text-white flex items-center gap-2 text-left"
        @click="emit('open-terminal-at', ctxMenu.entry.path); closeContextMenu()"
      >
        <Terminal :size="13" />
        <span>SSH 进入此目录</span>
      </button>

      <div class="my-1 border-t border-[#34343e]" />

      <button
        class="w-full px-3 py-1.5 hover:bg-[#c93c37] hover:text-white text-[#f48771] flex items-center gap-2 text-left"
        @click="emit('delete-entry', ctxMenu.entry); closeContextMenu()"
      >
        <Trash2 :size="13" />
        <span>删除...</span>
      </button>
    </div>
  </section>
</template>
