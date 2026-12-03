<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { NModal } from 'naive-ui'
import { FolderOpen, Plug, Check, X, RefreshCw, Search } from 'lucide-vue-next'
import type {
  ContainerSummary,
  MountInfo,
  Project,
  Server,
  ServerInput,
} from '../types'
import { ROLE_META } from '../types'
import { api } from '../api'

// --- Server Modal ---
const serverModalOpen = defineModel<boolean>('serverModalOpen', { default: false })
const projectModalOpen = defineModel<boolean>('projectModalOpen', { default: false })
const bindModalOpen = defineModel<boolean>('bindModalOpen', { default: false })
const bookmarkModalOpen = defineModel<boolean>('bookmarkModalOpen', { default: false })

const props = defineProps<{
  editingServer: Server | null
  editingProject: Project | null
  servers: Server[]
  projects: Project[]
  cachedServerContainers: Record<number, ContainerSummary[]>
  bindTargetProject: Project | null
  bindPreselectServerId: number | null
  bindPreselectContainerName: string | null
  bookmarkMounts: MountInfo[]
}>()

const emit = defineEmits<{
  (e: 'save-server', input: ServerInput): void
  (e: 'save-project', project: Project): void
  (e: 'bind-containers', projectId: number, serverId: number, items: { name: string; roleTag: string }[]): void
  (e: 'create-bookmark', title: string, remotePath: string): void
  (e: 'cache-containers', serverId: number, list: ContainerSummary[]): void
}>()

// Server form state
const srvForm = ref<ServerInput>({
  id: 0,
  name: '',
  host: '',
  port: 22,
  username: 'root',
  authType: 'password',
  secret: '',
})
const testingConn = ref(false)
const testResult = ref<{ ok: boolean; msg: string } | null>(null)

watch(serverModalOpen, (open) => {
  if (!open) return
  testResult.value = null
  if (props.editingServer) {
    srvForm.value = {
      id: props.editingServer.id,
      name: props.editingServer.name,
      host: props.editingServer.host,
      port: props.editingServer.port,
      username: props.editingServer.username,
      authType: props.editingServer.authType,
      secret: '',
    }
  } else {
    srvForm.value = {
      id: 0,
      name: '',
      host: '',
      port: 22,
      username: 'root',
      authType: 'password',
      secret: '',
    }
  }
})

async function pickKeyFile() {
  try {
    const p = await api.pickPrivateKeyFile()
    if (p) srvForm.value.secret = p
  } catch {
    // cancelled
  }
}

async function testConnection() {
  testingConn.value = true
  testResult.value = null
  try {
    await api.testServerConnection(srvForm.value)
    testResult.value = { ok: true, msg: 'SSH 连接测试成功' }
  } catch (err: any) {
    testResult.value = { ok: false, msg: String(err) }
  } finally {
    testingConn.value = false
  }
}

function submitServer() {
  if (!srvForm.value.name.trim() || !srvForm.value.host.trim() || !srvForm.value.username.trim()) return
  emit('save-server', { ...srvForm.value })
  serverModalOpen.value = false
}

// Project form state
const projForm = ref<Project>({ id: 0, name: '', description: '', sortOrder: 0 })
watch(projectModalOpen, (open) => {
  if (!open) return
  if (props.editingProject) {
    projForm.value = { ...props.editingProject }
  } else {
    projForm.value = { id: 0, name: '', description: '', sortOrder: 0 }
  }
})

function submitProject() {
  if (!projForm.value.name.trim()) return
  emit('save-project', { ...projForm.value })
  projectModalOpen.value = false
}

// Bind containers form state
const bindProjectId = ref<number>(0)
const bindServerId = ref<number>(0)
const bindLoading = ref(false)
const bindError = ref('')
const bindCandidates = ref<ContainerSummary[]>([])
const bindChecked = ref<Record<string, boolean>>({})
const bindRoles = ref<Record<string, string>>({})
const bindSearch = ref('')
const bindStateFilter = ref<'all' | 'running' | 'stopped' | 'selected'>('all')

const bindSelectedCount = computed(() => Object.values(bindChecked.value).filter(Boolean).length)

const filteredBindCandidates = computed(() => {
  const q = bindSearch.value.trim().toLowerCase()
  return bindCandidates.value.filter((c) => {
    if (bindStateFilter.value === 'running' && c.state !== 'running') return false
    if (bindStateFilter.value === 'stopped' && c.state === 'running') return false
    if (bindStateFilter.value === 'selected' && !bindChecked.value[c.name]) return false
    if (!q) return true
    return (
      c.name.toLowerCase().includes(q) ||
      c.image.toLowerCase().includes(q) ||
      (c.ports || '').toLowerCase().includes(q) ||
      (c.status || '').toLowerCase().includes(q)
    )
  })
})

function toggleSelectFiltered() {
  const list = filteredBindCandidates.value
  if (list.length === 0) return
  const allChecked = list.every((c) => bindChecked.value[c.name])
  for (const c of list) {
    bindChecked.value[c.name] = !allChecked
  }
}

async function loadBindCandidates(serverId: number, forceRefresh = false) {
  if (!serverId) return
  bindError.value = ''

  // Use frontend cache instantly if available and not forcing refresh
  const cached = props.cachedServerContainers[serverId]
  if (!forceRefresh && cached && cached.length > 0) {
    bindCandidates.value = cached
    for (const c of cached) {
      if (!bindRoles.value[c.name]) {
        bindRoles.value[c.name] = guessRole(c.name, c.image)
      }
    }
    return
  }

  bindLoading.value = true
  try {
    const list = await api.listServerContainersCached(serverId, forceRefresh)
    bindCandidates.value = list || []
    emit('cache-containers', serverId, bindCandidates.value)
    for (const c of bindCandidates.value) {
      if (!bindRoles.value[c.name]) {
        bindRoles.value[c.name] = guessRole(c.name, c.image)
      }
    }
  } catch (err: any) {
    bindError.value = String(err)
  } finally {
    bindLoading.value = false
  }
}

function guessRole(name: string, image: string): string {
  const s = `${name} ${image}`.toLowerCase()
  if (/nginx|web|front|ui|vue|react|caddy/.test(s)) return 'frontend'
  if (/mysql|postgres|pg|mariadb|mongo|oracle/.test(s)) return 'db'
  if (/redis|memcache/.test(s)) return 'cache'
  if (/elastic|es|kibana|milvus|qdrant/.test(s)) return 'es'
  if (/rabbit|kafka|rocketmq|nats|emq/.test(s)) return 'mq'
  return 'backend'
}

watch(bindModalOpen, (open) => {
  if (!open) return
  bindChecked.value = {}
  bindRoles.value = {}
  bindSearch.value = ''
  bindStateFilter.value = 'all'
  bindProjectId.value = props.bindTargetProject?.id || props.projects[0]?.id || 0
  bindServerId.value = props.bindPreselectServerId || props.servers[0]?.id || 0
  if (props.bindPreselectContainerName) {
    bindChecked.value[props.bindPreselectContainerName] = true
  }
  if (bindServerId.value) {
    loadBindCandidates(bindServerId.value)
  }
})

watch(bindServerId, (id) => {
  if (bindModalOpen.value && id) {
    loadBindCandidates(id)
  }
})

function submitBind() {
  const items = Object.entries(bindChecked.value)
    .filter(([, v]) => v)
    .map(([name]) => ({ name, roleTag: bindRoles.value[name] || 'backend' }))
  if (!bindProjectId.value || !bindServerId.value || items.length === 0) return
  emit('bind-containers', bindProjectId.value, bindServerId.value, items)
  bindModalOpen.value = false
}

// Bookmark form state
const bmTitle = ref('')
const bmPath = ref('')
watch(bookmarkModalOpen, (open) => {
  if (!open) return
  bmTitle.value = ''
  bmPath.value = props.bookmarkMounts[0]?.source ? `${props.bookmarkMounts[0].source}/` : ''
})

function submitBookmark() {
  if (!bmPath.value.trim()) return
  const p = bmPath.value.trim()
  const title = bmTitle.value.trim() || p.split('/').pop() || p
  emit('create-bookmark', title, p)
  bookmarkModalOpen.value = false
}
</script>

<template>
  <!-- 1. Server Modal -->
  <NModal v-model:show="serverModalOpen" :mask-closable="true">
    <div class="w-[500px] max-w-[90vw] bg-[#1e1e1e] border border-[#3c3c3c] rounded-[4px] shadow-2xl fs-sm text-[#cccccc]">
      <div class="h-[34px] px-3 border-b border-[#2b2b2b] flex items-center justify-between">
        <span class="font-semibold text-[#e5e5e5]">{{ editingServer ? '编辑服务器' : '添加 SSH 服务器' }}</span>
        <button class="ide-icon-btn sm" @click="serverModalOpen = false"><X :size="14" /></button>
      </div>

      <div class="p-3 space-y-2.5">
        <div class="grid grid-cols-3 gap-2">
          <div class="col-span-2">
            <label class="block text-[11px] text-[#858585] mb-1">服务器名称</label>
            <input v-model="srvForm.name" class="ide-input w-full" placeholder="如：生产主节点" />
          </div>
          <div>
            <label class="block text-[11px] text-[#858585] mb-1">端口</label>
            <input v-model.number="srvForm.port" type="number" class="ide-input w-full font-mono" />
          </div>
        </div>

        <div class="grid grid-cols-3 gap-2">
          <div class="col-span-2">
            <label class="block text-[11px] text-[#858585] mb-1">主机 IP / 域名</label>
            <input v-model="srvForm.host" class="ide-input w-full font-mono" placeholder="192.168.1.100" />
          </div>
          <div>
            <label class="block text-[11px] text-[#858585] mb-1">用户名</label>
            <input v-model="srvForm.username" class="ide-input w-full font-mono" placeholder="root" />
          </div>
        </div>

        <div>
          <label class="block text-[11px] text-[#858585] mb-1">认证方式</label>
          <div class="flex gap-2">
            <button
              class="px-2.5 h-[24px] rounded-[2px] border text-[11px]"
              :class="srvForm.authType === 'password' ? 'border-[#0078d4] bg-[#0078d4]/20 text-white' : 'border-[#3c3c3c] text-[#858585]'"
              @click="srvForm.authType = 'password'"
            >
              密码
            </button>
            <button
              class="px-2.5 h-[24px] rounded-[2px] border text-[11px]"
              :class="srvForm.authType === 'key' ? 'border-[#0078d4] bg-[#0078d4]/20 text-white' : 'border-[#3c3c3c] text-[#858585]'"
              @click="srvForm.authType = 'key'"
            >
              私钥文件 / 内容
            </button>
          </div>
        </div>

        <div v-if="srvForm.authType === 'password'">
          <label class="block text-[11px] text-[#858585] mb-1">
            SSH 密码 {{ editingServer ? '(留空保持原密码)' : '' }}
          </label>
          <input v-model="srvForm.secret" type="password" class="ide-input w-full font-mono" placeholder="••••••••" />
        </div>

        <div v-else>
          <label class="block text-[11px] text-[#858585] mb-1">
            私钥文件路径或 PEM 内容 {{ editingServer ? '(留空保持原私钥)' : '' }}
          </label>
          <div class="flex gap-1.5">
            <input v-model="srvForm.secret" class="ide-input flex-1 font-mono" placeholder="C:\Users\...\.ssh\id_rsa" />
            <button class="ide-icon-btn border border-[#3c3c3c]" title="选择本地私钥文件" @click="pickKeyFile">
              <FolderOpen :size="13" />
            </button>
          </div>
        </div>

        <div
          v-if="testResult"
          class="px-2 py-1 rounded-[2px] text-[11px] font-mono"
          :class="testResult.ok ? 'bg-[#4ec9b0]/15 text-[#4ec9b0]' : 'bg-[#f48771]/15 text-[#f48771]'"
        >
          {{ testResult.msg }}
        </div>
      </div>

      <div class="h-[38px] px-3 border-t border-[#2b2b2b] flex items-center justify-between">
        <button
          class="flex items-center gap-1 px-2.5 h-[24px] rounded-[2px] border border-[#3c3c3c] hover:bg-[#2a2d2e] text-[11px]"
          :disabled="testingConn"
          @click="testConnection"
        >
          <Plug :size="12" />
          <span>{{ testingConn ? '测试中...' : '测试连接' }}</span>
        </button>
        <div class="flex items-center gap-1.5">
          <button
            class="px-2.5 h-[24px] rounded-[2px] border border-[#3c3c3c] hover:bg-[#2a2d2e] text-[11px]"
            @click="serverModalOpen = false"
          >
            取消
          </button>
          <button
            class="px-3 h-[24px] rounded-[2px] bg-[#0078d4] hover:bg-[#1a8ad9] text-white text-[11px]"
            @click="submitServer"
          >
            保存
          </button>
        </div>
      </div>
    </div>
  </NModal>

  <!-- 2. Project Modal -->
  <NModal v-model:show="projectModalOpen" :mask-closable="true">
    <div class="w-[440px] max-w-[90vw] bg-[#1e1e1e] border border-[#3c3c3c] rounded-[4px] shadow-2xl fs-sm text-[#cccccc]">
      <div class="h-[34px] px-3 border-b border-[#2b2b2b] flex items-center justify-between">
        <span class="font-semibold text-[#e5e5e5]">{{ editingProject ? '编辑项目' : '新建项目分组' }}</span>
        <button class="ide-icon-btn sm" @click="projectModalOpen = false"><X :size="14" /></button>
      </div>
      <div class="p-3 space-y-2.5">
        <div>
          <label class="block text-[11px] text-[#858585] mb-1">项目名称</label>
          <input
            v-model="projForm.name"
            class="ide-input w-full"
            placeholder="如：电商系统 / AI 知识库"
            @keyup.enter="submitProject"
          />
        </div>
        <div>
          <label class="block text-[11px] text-[#858585] mb-1">描述 (可选)</label>
          <input v-model="projForm.description" class="ide-input w-full" placeholder="跨机容器编排备注" />
        </div>
      </div>
      <div class="h-[38px] px-3 border-t border-[#2b2b2b] flex items-center justify-end gap-1.5">
        <button
          class="px-2.5 h-[24px] rounded-[2px] border border-[#3c3c3c] hover:bg-[#2a2d2e] text-[11px]"
          @click="projectModalOpen = false"
        >
          取消
        </button>
        <button
          class="px-3 h-[24px] rounded-[2px] bg-[#0078d4] hover:bg-[#1a8ad9] text-white text-[11px]"
          @click="submitProject"
        >
          保存
        </button>
      </div>
    </div>
  </NModal>

  <!-- 3. Bind Container to Project Modal -->
  <NModal v-model:show="bindModalOpen" :mask-closable="true">
    <div class="w-[780px] max-w-[92vw] bg-[#1e1e1e] border border-[#3c3c3c] rounded-[4px] shadow-2xl fs-sm text-[#cccccc]">
      <div class="h-[38px] px-4 border-b border-[#2b2b2b] flex items-center justify-between">
        <span class="font-semibold fs-base text-[#e5e5e5]">绑定跨机容器到项目</span>
        <button class="ide-icon-btn sm" @click="bindModalOpen = false"><X :size="15" /></button>
      </div>

      <div class="p-4 space-y-3">
        <!-- Project & Server selectors -->
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block fs-xs text-[#858585] mb-1">目标项目</label>
            <select v-model.number="bindProjectId" class="ide-input w-full h-[28px]">
              <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
            </select>
          </div>
          <div>
            <label class="block fs-xs text-[#858585] mb-1">选择服务器 (优先读取缓存)</label>
            <div class="flex items-center gap-1.5">
              <select v-model.number="bindServerId" class="ide-input flex-1 h-[28px]">
                <option v-for="s in servers" :key="s.id" :value="s.id">{{ s.name }} ({{ s.host }})</option>
              </select>
              <button
                class="ide-icon-btn h-[28px] w-[28px] border border-[#3c3c3c]"
                :disabled="bindLoading"
                title="强制从远程服务器重新拉取容器"
                @click="loadBindCandidates(bindServerId, true)"
              >
                <RefreshCw :size="13" :class="{ 'animate-spin': bindLoading }" />
              </button>
            </div>
          </div>
        </div>

        <!-- Search + Filter Bar -->
        <div class="flex items-center justify-between gap-2 flex-wrap">
          <div class="relative flex items-center flex-1 min-w-[240px]">
            <Search :size="13" class="absolute left-2.5 text-[#858585] pointer-events-none" />
            <input
              v-model="bindSearch"
              type="text"
              class="ide-input w-full h-[28px] pl-8 pr-7"
              placeholder="搜索容器名 / 镜像 / 端口..."
            />
            <button
              v-if="bindSearch"
              class="absolute right-1.5 text-[#858585] hover:text-white p-0.5"
              title="清除搜索"
              @click="bindSearch = ''"
            >
              <X :size="12" />
            </button>
          </div>

          <div class="flex items-center gap-1 bg-[#161616] border border-[#2b2b2b] p-0.5 rounded-[2px]">
            <button
              v-for="tab in ([
                { k: 'all', l: '全部' },
                { k: 'running', l: '运行中' },
                { k: 'stopped', l: '已停止' },
                { k: 'selected', l: `已选 (${bindSelectedCount})` },
              ] as const)"
              :key="tab.k"
              class="px-2 h-[22px] rounded-[2px] fs-xs transition-colors"
              :class="
                bindStateFilter === tab.k
                  ? 'bg-[#04395e] text-white font-medium'
                  : 'text-[#858585] hover:text-[#cccccc]'
              "
              @click="bindStateFilter = tab.k"
            >
              {{ tab.l }}
            </button>
          </div>

          <button
            class="px-2 h-[26px] rounded-[2px] border border-[#3c3c3c] hover:bg-[#2a2d2e] fs-xs text-[#cccccc]"
            :disabled="filteredBindCandidates.length === 0"
            @click="toggleSelectFiltered"
          >
            全选/取消当前
          </button>
        </div>

        <!-- Spacious Scrollable Container List -->
        <div class="border border-[#2b2b2b] rounded-[2px] bg-[#161616] h-[420px] max-h-[58vh] overflow-y-auto">
          <div v-if="bindLoading" class="p-6 text-center fs-sm text-[#858585] font-mono">
            正在拉取该服务器容器列表...
          </div>
          <div v-else-if="bindError" class="p-4 fs-sm text-[#f48771] font-mono">{{ bindError }}</div>
          <div v-else-if="filteredBindCandidates.length === 0" class="p-6 text-center fs-sm text-[#6e6e6e]">
            {{ bindCandidates.length === 0 ? '未检测到容器' : '没有匹配搜索条件的容器' }}
          </div>
          <div
            v-for="c in filteredBindCandidates"
            :key="c.id"
            class="px-3 py-2 border-b border-[#232323] last:border-b-0 flex items-center justify-between gap-3 hover:bg-[#252526]"
            :class="{ 'bg-[#04395e]/35': bindChecked[c.name] }"
          >
            <label class="flex items-center gap-2.5 min-w-0 flex-1 cursor-pointer">
              <input v-model="bindChecked[c.name]" type="checkbox" class="accent-[#0078d4] w-3.5 h-3.5 shrink-0" />
              <span
                class="w-2 h-2 rounded-full shrink-0"
                :class="c.state === 'running' ? 'bg-[#4ec9b0]' : 'bg-[#f48771]'"
                :title="c.status"
              />
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-2">
                  <span class="truncate font-mono fs-sm font-medium text-[#e5e5e5]" :title="c.name">{{ c.name }}</span>
                  <span class="fs-xs font-mono text-[#7a7a7a] shrink-0">{{ c.state }}</span>
                </div>
                <div class="flex items-center gap-2 fs-xs font-mono text-[#7a7a7a] truncate">
                  <span class="truncate" :title="c.image">{{ c.image }}</span>
                  <span v-if="c.ports" class="text-[#4fc1ff]/75 truncate">{{ c.ports }}</span>
                </div>
              </div>
            </label>
            <select
              v-model="bindRoles[c.name]"
              class="ide-input h-[24px] fs-xs w-[130px] shrink-0"
            >
              <option v-for="(meta, key) in ROLE_META" :key="key" :value="key">{{ meta.label }}</option>
            </select>
          </div>
        </div>
      </div>

      <div class="h-[44px] px-4 border-t border-[#2b2b2b] flex items-center justify-between">
        <span class="fs-xs font-mono text-[#858585]">
          显示 {{ filteredBindCandidates.length }} / 共 {{ bindCandidates.length }} 个容器 · 已勾选
          <strong class="text-[#4fc1ff]">{{ bindSelectedCount }}</strong> 个
        </span>
        <div class="flex items-center gap-2">
          <button
            class="px-3 h-[28px] rounded-[2px] border border-[#3c3c3c] hover:bg-[#2a2d2e] fs-sm"
            @click="bindModalOpen = false"
          >
            取消
          </button>
          <button
            class="flex items-center gap-1.5 px-3.5 h-[28px] rounded-[2px] bg-[#0078d4] hover:bg-[#1a8ad9] text-white fs-sm disabled:opacity-40"
            :disabled="bindSelectedCount === 0"
            @click="submitBind"
          >
            <Check :size="13" />
            <span>确认绑定 ({{ bindSelectedCount }})</span>
          </button>
        </div>
      </div>
    </div>
  </NModal>

  <!-- 4. Add Config Bookmark Modal -->
  <NModal v-model:show="bookmarkModalOpen" :mask-closable="true">
    <div class="w-[500px] max-w-[90vw] bg-[#1e1e1e] border border-[#3c3c3c] rounded-[4px] shadow-2xl fs-sm text-[#cccccc]">
      <div class="h-[34px] px-3 border-b border-[#2b2b2b] flex items-center justify-between">
        <span class="font-semibold text-[#e5e5e5]">添加快捷配置书签</span>
        <button class="ide-icon-btn sm" @click="bookmarkModalOpen = false"><X :size="14" /></button>
      </div>
      <div class="p-3 space-y-2.5">
        <div>
          <label class="block text-[11px] text-[#858585] mb-1">显示名称</label>
          <input v-model="bmTitle" class="ide-input w-full" placeholder="如：nginx.conf / application-prod.yml" />
        </div>
        <div>
          <label class="block text-[11px] text-[#858585] mb-1">宿主机绝对路径</label>
          <input
            v-model="bmPath"
            class="ide-input w-full font-mono"
            placeholder="/data/app/conf/application-prod.yml"
            @keyup.enter="submitBookmark"
          />
        </div>
        <div v-if="bookmarkMounts.length > 0" class="flex flex-wrap gap-1 pt-1">
          <button
            v-for="(m, idx) in bookmarkMounts"
            :key="idx"
            class="px-1.5 py-0.5 rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] font-mono text-[10px] text-[#9cdcfe]"
            @click="bmPath = m.source + '/'"
          >
            {{ m.source }}
          </button>
        </div>
      </div>
      <div class="h-[38px] px-3 border-t border-[#2b2b2b] flex items-center justify-end gap-1.5">
        <button
          class="px-2.5 h-[24px] rounded-[2px] border border-[#3c3c3c] hover:bg-[#2a2d2e] text-[11px]"
          @click="bookmarkModalOpen = false"
        >
          取消
        </button>
        <button
          class="px-3 h-[24px] rounded-[2px] bg-[#0078d4] hover:bg-[#1a8ad9] text-white text-[11px]"
          @click="submitBookmark"
        >
          添加
        </button>
      </div>
    </div>
  </NModal>
</template>
