<script setup lang="ts">
import {
  Plus,
  RefreshCw,
  Server as ServerIcon,
  Folder,
  Terminal,
  Pencil,
  Trash2,
  RotateCw,
  Activity,
  HardDrive,
} from 'lucide-vue-next'
import type {
  ContainerSummary,
  Project,
  ProjectContainer,
  Server,
  ServerMetrics,
} from '../types'
import { useI18n } from '../i18n'

const { t } = useI18n()

const props = defineProps<{
  activeView: 'servers' | 'projects'
  servers: Server[]
  projects: Project[]
  projectContainers: ProjectContainer[]
  serverContainers: Record<number, ContainerSummary[]>
  serverMetrics: Record<number, ServerMetrics>
  loadingServers: Record<number, boolean>
  activeServerId: number | null
  activeProjectId: number | null
}>()

const emit = defineEmits<{
  (e: 'select-server', serverId: number): void
  (e: 'select-project', projectId: number): void
  (e: 'add-server'): void
  (e: 'edit-server', server: Server): void
  (e: 'delete-server', server: Server): void
  (e: 'refresh-server', serverId: number): void
  (e: 'open-radar', serverId: number): void
  (e: 'open-disk', serverId: number): void
  (e: 'open-host-terminal', serverId: number): void
  (e: 'add-project'): void
  (e: 'edit-project', project: Project): void
  (e: 'delete-project', project: Project): void
  (e: 'bind-container', project: Project): void
  (e: 'batch-restart-backend', project: Project): void
  (e: 'refresh-all'): void
}>()

function projectContainerCount(projectId: number): number {
  return props.projectContainers.filter((pc) => pc.projectId === projectId).length
}

function metricBarColor(val: number): string {
  if (val >= 85) return 'bg-[#f48771]'
  if (val >= 65) return 'bg-[#dcdcaa]'
  return 'bg-[#4ec9b0]'
}
</script>

<template>
  <aside class="h-full bg-[#181818] border-r border-[#2b2b2b] flex flex-col overflow-hidden">
    <!-- Column 1 Header -->
    <div class="h-[34px] px-2.5 flex items-center justify-between border-b border-[#2b2b2b] shrink-0">
      <span class="fs-xs font-semibold tracking-wider uppercase text-[#bbbbbb]">
        {{ activeView === 'servers' ? t('col.servers') : t('col.projects') }}
      </span>
      <div class="flex items-center gap-0.5">
        <button
          class="ide-icon-btn sm"
          :title="activeView === 'servers' ? t('btn.addServer') : t('btn.addProject')"
          @click="activeView === 'servers' ? emit('add-server') : emit('add-project')"
        >
          <Plus :size="14" />
        </button>
        <button
          class="ide-icon-btn sm"
          :title="t('btn.refreshAll')"
          @click="emit('refresh-all')"
        >
          <RefreshCw :size="13" />
        </button>
      </div>
    </div>

    <!-- Column 1 List Body -->
    <div class="flex-1 overflow-y-auto py-1">
      <!-- SERVERS COLUMN -->
      <template v-if="activeView === 'servers'">
        <div
          v-if="servers.length === 0"
          class="px-3 py-6 text-center text-[#858585] fs-sm flex flex-col items-center gap-2"
        >
          <span>暂无服务器</span>
          <button
            class="px-2.5 py-1 rounded-[2px] bg-[#0078d4] hover:bg-[#1a8ad9] text-white fs-xs"
            @click="emit('add-server')"
          >
            添加服务器
          </button>
        </div>

        <div
          v-for="s in servers"
          :key="s.id"
          class="group px-2 py-1.5 mx-1 mb-0.5 rounded-[2px] cursor-pointer transition-colors"
          :class="
            activeServerId === s.id
              ? 'bg-[#04395e] text-white'
              : 'hover:bg-[#2a2d2e] text-[#cccccc]'
          "
          @click="emit('select-server', s.id)"
        >
          <div class="flex items-center justify-between gap-1">
            <div class="flex items-center gap-1.5 min-w-0">
              <span
                class="w-[7px] h-[7px] rounded-full shrink-0"
                :class="
                  serverMetrics[s.id]?.online
                    ? 'bg-[#4ec9b0]'
                    : serverMetrics[s.id]
                      ? 'bg-[#f48771]'
                      : 'bg-[#666]'
                "
                :title="serverMetrics[s.id]?.error || (serverMetrics[s.id]?.online ? '在线' : '未探测')"
              />
              <ServerIcon :size="13" class="text-[#9cdcfe] shrink-0" />
              <span class="truncate fs-base font-medium">{{ s.name }}</span>
            </div>

            <!-- Cached container count or hover actions -->
            <span
              v-if="serverContainers[s.id]"
              class="group-hover:hidden fs-xs font-mono px-1 rounded-[2px] bg-black/25 text-[#9cdcfe] shrink-0"
              title="已缓存容器数量"
            >
              {{ serverContainers[s.id].length }}
            </span>

            <div class="hidden group-hover:flex items-center gap-0.5 shrink-0" @click.stop>
              <button
                class="ide-icon-btn sm accent"
                title="GPU / Top 进程雷达"
                @click="emit('open-radar', s.id)"
              >
                <Activity :size="12" />
              </button>
              <button
                class="ide-icon-btn sm"
                title="磁盘空间分析器 (透明上传极速扫描)"
                @click="emit('open-disk', s.id)"
              >
                <HardDrive :size="12" />
              </button>
              <button
                class="ide-icon-btn sm success"
                title="宿主机 SSH 终端"
                @click="emit('open-host-terminal', s.id)"
              >
                <Terminal :size="11" />
              </button>
              <button
                class="ide-icon-btn sm"
                title="强制刷新容器列表"
                @click="emit('refresh-server', s.id)"
              >
                <RefreshCw :size="11" :class="{ 'animate-spin': loadingServers[s.id] }" />
              </button>
              <button
                class="ide-icon-btn sm"
                title="编辑服务器"
                @click="emit('edit-server', s)"
              >
                <Pencil :size="11" />
              </button>
              <button
                class="ide-icon-btn sm danger"
                title="删除服务器"
                @click="emit('delete-server', s)"
              >
                <Trash2 :size="11" />
              </button>
            </div>
          </div>

          <div class="pl-4 mt-0.5 flex items-center justify-between gap-1 fs-xs font-mono opacity-80">
            <span class="truncate">{{ s.host }}</span>
            <div class="flex items-center gap-1 shrink-0">
              <span
                v-if="serverMetrics[s.id]?.arch"
                class="px-1 rounded-[2px] text-[10px] font-semibold"
                :class="
                  serverMetrics[s.id].arch === 'arm64'
                    ? 'bg-[#dcdcaa]/20 text-[#dcdcaa]'
                    : 'bg-[#4fc1ff]/15 text-[#4fc1ff]'
                "
                :title="`CPU 架构: ${serverMetrics[s.id].arch}`"
              >
                {{ serverMetrics[s.id].arch }}
              </span>
              <span v-if="loadingServers[s.id]" class="text-[#4fc1ff]">sync...</span>
            </div>
          </div>

          <!-- Compact CPU/MEM/DSK bars -->
          <div
            v-if="serverMetrics[s.id]?.online"
            class="pl-4 mt-1 grid grid-cols-3 gap-1.5 text-[10px] font-mono opacity-85"
          >
            <div class="flex flex-col gap-0.5">
              <span>C {{ serverMetrics[s.id].cpu.toFixed(0) }}%</span>
              <div class="h-[2px] bg-black/35 overflow-hidden">
                <div
                  class="h-full"
                  :class="metricBarColor(serverMetrics[s.id].cpu)"
                  :style="{ width: Math.min(100, serverMetrics[s.id].cpu) + '%' }"
                />
              </div>
            </div>
            <div class="flex flex-col gap-0.5">
              <span>M {{ serverMetrics[s.id].mem.toFixed(0) }}%</span>
              <div class="h-[2px] bg-black/35 overflow-hidden">
                <div
                  class="h-full"
                  :class="metricBarColor(serverMetrics[s.id].mem)"
                  :style="{ width: Math.min(100, serverMetrics[s.id].mem) + '%' }"
                />
              </div>
            </div>
            <div class="flex flex-col gap-0.5">
              <span>D {{ serverMetrics[s.id].disk.toFixed(0) }}%</span>
              <div class="h-[2px] bg-black/35 overflow-hidden">
                <div
                  class="h-full"
                  :class="metricBarColor(serverMetrics[s.id].disk)"
                  :style="{ width: Math.min(100, serverMetrics[s.id].disk) + '%' }"
                />
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- PROJECTS COLUMN -->
      <template v-else>
        <div
          v-if="projects.length === 0"
          class="px-3 py-6 text-center text-[#858585] fs-sm flex flex-col items-center gap-2"
        >
          <span>暂无项目分组</span>
          <button
            class="px-2.5 py-1 rounded-[2px] bg-[#0078d4] hover:bg-[#1a8ad9] text-white fs-xs"
            @click="emit('add-project')"
          >
            新建项目
          </button>
        </div>

        <div
          v-for="p in projects"
          :key="p.id"
          class="group px-2 py-1.5 mx-1 mb-0.5 rounded-[2px] cursor-pointer transition-colors"
          :class="
            activeProjectId === p.id
              ? 'bg-[#04395e] text-white'
              : 'hover:bg-[#2a2d2e] text-[#cccccc]'
          "
          @click="emit('select-project', p.id)"
        >
          <div class="flex items-center justify-between gap-1">
            <div class="flex items-center gap-1.5 min-w-0">
              <Folder :size="14" class="text-[#dcb67a] shrink-0" />
              <span class="truncate fs-base font-medium">{{ p.name }}</span>
            </div>

            <span class="group-hover:hidden fs-xs font-mono px-1 rounded-[2px] bg-black/25 text-[#cccccc] shrink-0">
              {{ projectContainerCount(p.id) }}
            </span>

            <div class="hidden group-hover:flex items-center gap-0.5 shrink-0" @click.stop>
              <button
                class="ide-icon-btn sm"
                title="绑定跨机容器到此项目"
                @click="emit('bind-container', p)"
              >
                <Plus :size="12" />
              </button>
              <button
                class="ide-icon-btn sm warn"
                title="一键重启该项目所有后端容器"
                @click="emit('batch-restart-backend', p)"
              >
                <RotateCw :size="11" />
              </button>
              <button
                class="ide-icon-btn sm"
                title="编辑项目"
                @click="emit('edit-project', p)"
              >
                <Pencil :size="11" />
              </button>
              <button
                class="ide-icon-btn sm danger"
                title="删除项目"
                @click="emit('delete-project', p)"
              >
                <Trash2 :size="11" />
              </button>
            </div>
          </div>
          <div v-if="p.description" class="pl-5 mt-0.5 fs-xs opacity-65 truncate">
            {{ p.description }}
          </div>
        </div>
      </template>
    </div>
  </aside>
</template>
