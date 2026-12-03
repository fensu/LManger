<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  Search,
  X,
  RefreshCw,
  RotateCw,
  ScrollText,
  Terminal,
  Link2,
  Plus,
  Activity,
  Cpu,
  Layers,
  ChevronDown,
  ChevronRight,
  Trash2,
} from 'lucide-vue-next'
import type {
  ContainerNote,
  ContainerSummary,
  HostRadar,
  Project,
  ProjectContainer,
  SelectedTarget,
  Server,
} from '../types'
import { getRoleMeta } from '../types'

const props = defineProps<{
  activeView: 'servers' | 'projects'
  activeServer: Server | null
  activeProject: Project | null
  servers: Server[]
  projectContainers: ProjectContainer[]
  serverContainers: Record<number, ContainerSummary[]>
  hostRadars: Record<number, HostRadar>
  containerNotes: Record<string, ContainerNote>
  loading: boolean
  selected: SelectedTarget | null
}>()

const emit = defineEmits<{
  (e: 'select-container', target: SelectedTarget): void
  (e: 'refresh-current'): void
  (e: 'open-radar', serverId: number): void
  (e: 'bind-project', project: Project): void
  (e: 'batch-restart-backend', project: Project): void
  (e: 'quick-restart', serverId: number, containerName: string): void
  (e: 'quick-logs', serverId: number, containerName: string): void
  (e: 'quick-terminal', serverId: number, containerName: string): void
  (e: 'bind-from-server', serverId: number, containerName: string): void
  (e: 'remove-from-project', pc: ProjectContainer): void
}>()

const searchQuery = ref('')
const stateFilter = ref<'all' | 'running' | 'stopped'>('all')
const groupByCompose = ref(false)
const collapsedGroups = ref<Record<string, boolean>>({})

const serverMap = computed(() => {
  const m: Record<number, Server> = {}
  for (const s of props.servers) m[s.id] = s
  return m
})

function shortHost(host?: string): string {
  if (!host) return ''
  const parts = host.split('.')
  if (parts.length === 4) return `.${parts[3]}`
  return host.length > 12 ? host.slice(0, 12) : host
}

function stateDotClass(state?: string): string {
  if (!state) return 'bg-[#6b6b6b]'
  if (state === 'running') return 'bg-[#4ec9b0]'
  if (state === 'restarting') return 'bg-[#dcdcaa]'
  return 'bg-[#f48771]'
}

function getSummary(serverId: number, nameOrId: string): ContainerSummary | undefined {
  const list = props.serverContainers[serverId] || []
  return list.find((c) => c.name === nameOrId || c.id === nameOrId || c.id.startsWith(nameOrId))
}

function getNote(serverId: number, containerName: string): ContainerNote | undefined {
  return props.containerNotes[`${serverId}:${containerName}`]
}

function getGPUUsage(serverId: number, containerName: string) {
  return props.hostRadars[serverId]?.containerGpus?.[containerName] || []
}

const serverItems = computed(() => {
  if (!props.activeServer) return []
  const sid = props.activeServer.id
  const list = props.serverContainers[sid] || []
  const q = searchQuery.value.trim().toLowerCase()
  return list.filter((c) => {
    if (stateFilter.value === 'running' && c.state !== 'running') return false
    if (stateFilter.value === 'stopped' && c.state === 'running') return false
    if (!q) return true
    const note = getNote(sid, c.name)
    return (
      c.name.toLowerCase().includes(q) ||
      c.image.toLowerCase().includes(q) ||
      c.ports.toLowerCase().includes(q) ||
      (c.composeProject || '').toLowerCase().includes(q) ||
      (note?.remark || '').toLowerCase().includes(q) ||
      (note?.tags || '').toLowerCase().includes(q)
    )
  })
})

const groupedServerItems = computed(() => {
  const groups: Record<string, ContainerSummary[]> = {}
  for (const c of serverItems.value) {
    const key = c.composeProject || '__standalone__'
    if (!groups[key]) groups[key] = []
    groups[key].push(c)
  }
  const keys = Object.keys(groups).sort((a, b) => {
    if (a === '__standalone__') return 1
    if (b === '__standalone__') return -1
    return a.localeCompare(b)
  })
  return keys.map((k) => ({
    key: k,
    label: k === '__standalone__' ? '独立容器' : k,
    isCompose: k !== '__standalone__',
    items: groups[k],
  }))
})

const projectItems = computed(() => {
  if (!props.activeProject) return []
  const q = searchQuery.value.trim().toLowerCase()
  return props.projectContainers
    .filter((pc) => pc.projectId === props.activeProject!.id)
    .filter((pc) => {
      const summary = getSummary(pc.serverId, pc.containerNameOrId)
      if (stateFilter.value === 'running' && summary?.state !== 'running') return false
      if (stateFilter.value === 'stopped' && summary?.state === 'running') return false
      if (!q) return true
      const srv = serverMap.value[pc.serverId]
      const note = getNote(pc.serverId, pc.containerNameOrId)
      return (
        pc.containerNameOrId.toLowerCase().includes(q) ||
        pc.roleTag.toLowerCase().includes(q) ||
        (srv?.host || '').toLowerCase().includes(q) ||
        (srv?.name || '').toLowerCase().includes(q) ||
        (summary?.ports || '').toLowerCase().includes(q) ||
        (note?.remark || '').toLowerCase().includes(q)
      )
    })
})

function isSelected(serverId: number, containerName: string, pcId?: number): boolean {
  if (!props.selected) return false
  if (pcId !== undefined && props.selected.projectContainerId !== undefined) {
    return props.selected.projectContainerId === pcId
  }
  return props.selected.serverId === serverId && props.selected.containerName === containerName
}

function toggleGroup(key: string) {
  collapsedGroups.value[key] = !collapsedGroups.value[key]
}
</script>

<template>
  <aside class="h-full bg-[#1b1b1b] border-r border-[#2b2b2b] flex flex-col overflow-hidden">
    <!-- Column 2 Header -->
    <div class="h-[34px] px-2.5 flex items-center justify-between border-b border-[#2b2b2b] shrink-0 gap-1">
      <div class="min-w-0 flex items-center gap-1.5">
        <span class="fs-sm font-semibold text-[#e0e0e0] truncate">
          {{
            activeView === 'servers'
              ? activeServer?.name || '未选择服务器'
              : activeProject?.name || '未选择项目'
          }}
        </span>
      </div>

      <div class="flex items-center gap-0.5 shrink-0">
        <template v-if="activeView === 'servers' && activeServer">
          <button
            class="ide-icon-btn sm"
            :class="{ active: groupByCompose }"
            :title="groupByCompose ? '取消 Compose 自动分组' : '按 Docker Compose 项目自动分组'"
            @click="groupByCompose = !groupByCompose"
          >
            <Layers :size="13" :class="{ 'text-[#4fc1ff]': groupByCompose }" />
          </button>
          <button
            class="ide-icon-btn sm accent"
            title="查看该服务器 GPU (nvidia-smi) 与 Top 进程雷达"
            @click="emit('open-radar', activeServer.id)"
          >
            <Activity :size="13" />
          </button>
          <button
            class="ide-icon-btn sm"
            :disabled="loading"
            title="强制刷新该服务器容器列表"
            @click="emit('refresh-current')"
          >
            <RefreshCw :size="13" :class="{ 'animate-spin': loading }" />
          </button>
        </template>

        <template v-else-if="activeView === 'projects' && activeProject">
          <button
            class="ide-icon-btn sm"
            title="绑定跨机容器到此项目"
            @click="emit('bind-project', activeProject)"
          >
            <Plus :size="14" />
          </button>
          <button
            class="ide-icon-btn sm warn"
            title="一键重启该项目所有后端容器"
            @click="emit('batch-restart-backend', activeProject)"
          >
            <RotateCw :size="12" />
          </button>
          <button
            class="ide-icon-btn sm"
            title="刷新关联容器状态"
            @click="emit('refresh-current')"
          >
            <RefreshCw :size="13" :class="{ 'animate-spin': loading }" />
          </button>
        </template>
      </div>
    </div>

    <!-- Search & Status Filter Strip -->
    <div class="px-2 py-1.5 border-b border-[#2b2b2b] space-y-1.5 shrink-0">
      <div class="relative flex items-center">
        <Search :size="12" class="absolute left-2 text-[#858585] pointer-events-none" />
        <input
          v-model="searchQuery"
          type="text"
          class="ide-input w-full pl-6 pr-6 fs-xs"
          placeholder="筛选容器名 / 备注 / 镜像..."
        />
        <button
          v-if="searchQuery"
          class="absolute right-1 text-[#858585] hover:text-white p-0.5"
          @click="searchQuery = ''"
        >
          <X :size="11" />
        </button>
      </div>

      <div class="grid grid-cols-3 gap-1">
        <button
          v-for="tab in ([
            { k: 'all', l: '全部' },
            { k: 'running', l: '运行中' },
            { k: 'stopped', l: '已停止' },
          ] as const)"
          :key="tab.k"
          class="h-[22px] rounded-[2px] fs-xs transition-colors"
          :class="
            stateFilter === tab.k
              ? 'bg-[#2a2d2e] text-white font-medium'
              : 'text-[#858585] hover:text-[#cccccc]'
          "
          @click="stateFilter = tab.k"
        >
          {{ tab.l }}
        </button>
      </div>
    </div>

    <!-- Container List Body -->
    <div class="flex-1 overflow-y-auto py-1">
      <!-- SERVER CONTAINERS -->
      <template v-if="activeView === 'servers'">
        <div v-if="!activeServer" class="px-3 py-8 text-center text-[#6e6e6e] fs-sm">
          请在第一列选择服务器
        </div>
        <div v-else-if="loading && serverItems.length === 0" class="px-3 py-6 text-center text-[#858585] fs-sm font-mono">
          正在拉取容器列表...
        </div>
        <div v-else-if="serverItems.length === 0" class="px-3 py-6 text-center text-[#6e6e6e] fs-sm">
          无匹配容器
        </div>

        <!-- Grouped by Docker Compose -->
        <template v-else-if="groupByCompose">
          <div v-for="grp in groupedServerItems" :key="grp.key" class="mb-1">
            <div
              class="h-[26px] px-2 flex items-center justify-between hover:bg-[#252526] cursor-pointer select-none"
              @click="toggleGroup(grp.key)"
            >
              <div class="flex items-center gap-1 min-w-0">
                <component
                  :is="collapsedGroups[grp.key] ? ChevronRight : ChevronDown"
                  :size="13"
                  class="text-[#858585] shrink-0"
                />
                <Layers :size="12" :class="grp.isCompose ? 'text-[#4fc1ff]' : 'text-[#7a7a7a]'" class="shrink-0" />
                <span class="truncate fs-xs font-semibold text-[#d4d4d4]">{{ grp.label }}</span>
              </div>
              <span class="fs-xs font-mono text-[#7a7a7a] shrink-0">{{ grp.items.length }}</span>
            </div>

            <div v-if="!collapsedGroups[grp.key]">
              <div
                v-for="c in grp.items"
                :key="c.id"
                class="group pl-4 pr-2 py-1.5 mx-1 mb-0.5 rounded-[2px] cursor-pointer transition-colors"
                :class="
                  isSelected(activeServer!.id, c.name)
                    ? 'bg-[#04395e] text-white'
                    : 'hover:bg-[#2a2d2e] text-[#cccccc]'
                "
                @click="emit('select-container', { serverId: activeServer!.id, containerName: c.name })"
              >
                <div class="flex items-center justify-between gap-1">
                  <div class="flex items-center gap-1.5 min-w-0 flex-1">
                    <span class="w-[7px] h-[7px] rounded-full shrink-0" :class="stateDotClass(c.state)" :title="c.status" />
                    <span class="truncate fs-base font-medium" :title="c.name">{{ c.name }}</span>
                  </div>
                  <div class="hidden group-hover:flex items-center gap-0.5 shrink-0" @click.stop>
                    <button class="ide-icon-btn sm accent" title="绑定到项目" @click="emit('bind-from-server', activeServer!.id, c.name)"><Link2 :size="11" /></button>
                    <button class="ide-icon-btn sm warn" title="重启容器" @click="emit('quick-restart', activeServer!.id, c.name)"><RotateCw :size="11" /></button>
                    <button class="ide-icon-btn sm accent" title="实时日志" @click="emit('quick-logs', activeServer!.id, c.name)"><ScrollText :size="11" /></button>
                    <button class="ide-icon-btn sm success" title="内置终端" @click="emit('quick-terminal', activeServer!.id, c.name)"><Terminal :size="11" /></button>
                  </div>
                </div>
                <div v-if="getNote(activeServer!.id, c.name)?.remark" class="pl-3.5 mt-0.5 fs-xs text-[#dcdcaa]/85 truncate">
                  {{ getNote(activeServer!.id, c.name)?.remark }}
                </div>
              </div>
            </div>
          </div>
        </template>

        <!-- Flat Container List -->
        <template v-else>
          <div
            v-for="c in serverItems"
            :key="c.id"
            class="group px-2 py-1.5 mx-1 mb-0.5 rounded-[2px] cursor-pointer transition-colors"
            :class="
              isSelected(activeServer!.id, c.name)
                ? 'bg-[#04395e] text-white'
                : 'hover:bg-[#2a2d2e] text-[#cccccc]'
            "
            @click="
              emit('select-container', {
                serverId: activeServer!.id,
                containerName: c.name,
              })
            "
          >
            <div class="flex items-center justify-between gap-1">
              <div class="flex items-center gap-1.5 min-w-0 flex-1">
                <span
                  class="w-[7px] h-[7px] rounded-full shrink-0"
                  :class="stateDotClass(c.state)"
                  :title="c.status"
                />
                <span class="truncate fs-base font-medium" :title="c.name">{{ c.name }}</span>
              </div>

              <span
                v-if="getGPUUsage(activeServer!.id, c.name).length > 0"
                class="group-hover:hidden inline-flex items-center gap-0.5 px-1 rounded-[2px] bg-[#c586c0]/20 text-[#d8a6ff] font-mono text-[10px] shrink-0"
                title="正在使用 GPU"
              >
                <Cpu :size="10" />
                <span>GPU</span>
              </span>

              <div class="hidden group-hover:flex items-center gap-0.5 shrink-0" @click.stop>
                <button class="ide-icon-btn sm accent" title="绑定到项目" @click="emit('bind-from-server', activeServer!.id, c.name)"><Link2 :size="11" /></button>
                <button class="ide-icon-btn sm warn" title="重启容器" @click="emit('quick-restart', activeServer!.id, c.name)"><RotateCw :size="11" /></button>
                <button class="ide-icon-btn sm accent" title="实时日志" @click="emit('quick-logs', activeServer!.id, c.name)"><ScrollText :size="11" /></button>
                <button class="ide-icon-btn sm success" title="内置终端" @click="emit('quick-terminal', activeServer!.id, c.name)"><Terminal :size="11" /></button>
              </div>
            </div>

            <div v-if="getNote(activeServer!.id, c.name)?.remark" class="pl-3.5 mt-0.5 fs-xs text-[#dcdcaa]/90 truncate">
              {{ getNote(activeServer!.id, c.name)?.remark }}
            </div>
            <div v-else class="pl-3.5 mt-0.5 flex items-center justify-between gap-2 fs-xs font-mono opacity-65">
              <span class="truncate" :title="c.image">{{ c.image }}</span>
              <span v-if="c.composeProject" class="text-[#4fc1ff]/80 shrink-0">{{ c.composeProject }}</span>
            </div>
          </div>
        </template>
      </template>

      <!-- PROJECT CONTAINERS -->
      <template v-else>
        <div v-if="!activeProject" class="px-3 py-8 text-center text-[#6e6e6e] fs-sm">
          请在第一列选择项目
        </div>
        <div v-else-if="projectItems.length === 0" class="px-3 py-6 text-center text-[#6e6e6e] fs-sm flex flex-col items-center gap-2">
          <span>该项目暂无绑定容器</span>
          <button
            class="px-2.5 py-1 rounded-[2px] bg-[#0078d4] hover:bg-[#1a8ad9] text-white fs-xs"
            @click="emit('bind-project', activeProject!)"
          >
            + 绑定容器
          </button>
        </div>

        <div
          v-for="pc in projectItems"
          :key="pc.id"
          class="group px-2 py-1.5 mx-1 mb-0.5 rounded-[2px] cursor-pointer transition-colors"
          :class="
            isSelected(pc.serverId, pc.containerNameOrId, pc.id)
              ? 'bg-[#04395e] text-white'
              : 'hover:bg-[#2a2d2e] text-[#cccccc]'
          "
          @click="
            emit('select-container', {
              serverId: pc.serverId,
              containerName: pc.containerNameOrId,
              projectContainerId: pc.id,
              projectId: pc.projectId,
              roleTag: pc.roleTag,
              remark: pc.remark,
            })
          "
        >
          <div class="flex items-center justify-between gap-1">
            <div class="flex items-center gap-1.5 min-w-0 flex-1">
              <span
                class="w-[7px] h-[7px] rounded-full shrink-0"
                :class="stateDotClass(getSummary(pc.serverId, pc.containerNameOrId)?.state)"
              />
              <span
                class="text-[11px] font-medium px-1 rounded-[2px] leading-[16px] shrink-0"
                :style="{
                  color: getRoleMeta(pc.roleTag).color,
                  backgroundColor: getRoleMeta(pc.roleTag).bg,
                }"
              >
                {{ getRoleMeta(pc.roleTag).short }}
              </span>
              <span class="truncate fs-base font-medium">{{ pc.containerNameOrId }}</span>
            </div>

            <div class="hidden group-hover:flex items-center gap-0.5 shrink-0" @click.stop>
              <button class="ide-icon-btn sm warn" title="重启容器" @click="emit('quick-restart', pc.serverId, pc.containerNameOrId)"><RotateCw :size="11" /></button>
              <button class="ide-icon-btn sm accent" title="实时日志" @click="emit('quick-logs', pc.serverId, pc.containerNameOrId)"><ScrollText :size="11" /></button>
              <button class="ide-icon-btn sm success" title="内置终端" @click="emit('quick-terminal', pc.serverId, pc.containerNameOrId)"><Terminal :size="11" /></button>
              <button class="ide-icon-btn sm danger" title="从当前项目移除此容器" @click="emit('remove-from-project', pc)"><Trash2 :size="11" /></button>
            </div>
          </div>

          <div v-if="getNote(pc.serverId, pc.containerNameOrId)?.remark" class="pl-3.5 mt-0.5 fs-xs text-[#dcdcaa]/90 truncate">
            {{ getNote(pc.serverId, pc.containerNameOrId)?.remark }}
          </div>
          <div class="pl-3.5 mt-0.5 flex items-center justify-between fs-xs font-mono opacity-70">
            <span class="truncate">
              {{ serverMap[pc.serverId]?.name }} ({{ shortHost(serverMap[pc.serverId]?.host) }})
            </span>
            <span
              v-if="getGPUUsage(pc.serverId, pc.containerNameOrId).length > 0"
              class="text-[#d8a6ff] shrink-0"
            >
              GPU
            </span>
          </div>
        </div>
      </template>
    </div>
  </aside>
</template>
