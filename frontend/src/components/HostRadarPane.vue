<script setup lang="ts">
import { onBeforeUnmount, ref, watch } from 'vue'
import {
  Activity,
  Cpu,
  RefreshCw,
  Timer,
  X,
  Box,
  ScrollText,
  Terminal,
  Thermometer,
} from 'lucide-vue-next'
import type { HostRadar, Server } from '../types'

const props = defineProps<{
  server: Server
  radar: HostRadar | null
  loading: boolean
}>()

const emit = defineEmits<{
  (e: 'refresh'): void
  (e: 'close'): void
  (e: 'jump-container', serverId: number, containerName: string): void
  (e: 'open-logs', serverId: number, containerName: string): void
  (e: 'open-terminal', serverId: number, containerName: string): void
}>()

const autoRefresh = ref(false)
let timer: number | null = null

watch(autoRefresh, (on) => {
  if (timer) {
    window.clearInterval(timer)
    timer = null
  }
  if (on) {
    timer = window.setInterval(() => {
      emit('refresh')
    }, 5000)
  }
})

onBeforeUnmount(() => {
  if (timer) window.clearInterval(timer)
})

function pct(used: number, total: number): number {
  if (!total) return 0
  return Math.min(100, (used / total) * 100)
}

function fmtGB(mb: number): string {
  if (mb >= 1024) return `${(mb / 1024).toFixed(1)} GB`
  return `${mb} MB`
}
</script>

<template>
  <section class="flex-1 h-full bg-[#1f1f1f] flex flex-col overflow-hidden min-w-0">
    <!-- Top 36px Radar Header -->
    <header class="h-[36px] px-3 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between shrink-0">
      <div class="flex items-center gap-2 min-w-0">
        <Activity :size="15" class="text-[#4fc1ff] shrink-0" />
        <span class="fs-base font-semibold text-[#e5e5e5] truncate">
          GPU & Top 进程雷达 · {{ server.name }}
        </span>
        <span class="fs-xs font-mono text-[#7a7a7a]">{{ server.host }}</span>
        <span v-if="radar?.updatedAt" class="fs-xs font-mono text-[#6e6e6e]">
          ({{ radar.updatedAt }})
        </span>
      </div>

      <div class="flex items-center gap-0.5 shrink-0">
        <button
          class="ide-icon-btn"
          :class="{ active: autoRefresh }"
          :title="autoRefresh ? '关闭 5 秒自动刷新' : '开启 5 秒自动刷新'"
          @click="autoRefresh = !autoRefresh"
        >
          <Timer :size="14" :class="{ 'text-[#4ec9b0]': autoRefresh }" />
        </button>
        <button
          class="ide-icon-btn"
          :disabled="loading"
          title="立即刷新 GPU 与进程数据"
          @click="emit('refresh')"
        >
          <RefreshCw :size="13" :class="{ 'animate-spin': loading }" />
        </button>
        <button class="ide-icon-btn" title="关闭雷达视图" @click="emit('close')">
          <X :size="14" />
        </button>
      </div>
    </header>

    <div class="flex-1 overflow-y-auto p-3 space-y-3 select-text">
      <div v-if="loading && !radar" class="fs-sm font-mono text-[#858585] py-6 text-center">
        正在采集 nvidia-smi 与 /proc/&lt;pid&gt;/cgroup 容器映射...
      </div>

      <template v-else-if="radar">
        <!-- 1. NVIDIA GPU Section -->
        <div class="border border-[#2b2b2b] rounded-[2px] bg-[#1b1b1b]">
          <div class="h-[28px] px-2.5 border-b border-[#2b2b2b] flex items-center justify-between select-none">
            <div class="flex items-center gap-1.5">
              <Cpu :size="13" class="text-[#c586c0]" />
              <span class="fs-xs font-semibold uppercase tracking-wide text-[#bbbbbb]">
                NVIDIA GPU ({{ radar.gpus.length }})
              </span>
            </div>
            <span v-if="!radar.hasGpu" class="fs-xs text-[#6e6e6e]">未检测到 nvidia-smi</span>
          </div>

          <div v-if="radar.hasGpu" class="p-2.5 space-y-2.5">
            <div
              v-for="g in radar.gpus"
              :key="g.uuid"
              class="border border-[#2d2d2d] rounded-[2px] bg-[#161616] p-2.5 space-y-2"
            >
              <div class="flex items-center justify-between gap-2 flex-wrap">
                <div class="flex items-center gap-2">
                  <span class="px-1.5 py-0.5 rounded-[2px] bg-[#c586c0]/20 text-[#d8a6ff] font-mono fs-xs font-semibold">
                    GPU {{ g.index }}
                  </span>
                  <span class="fs-sm font-medium text-[#e5e5e5]">{{ g.name }}</span>
                </div>
                <div class="flex items-center gap-3 font-mono fs-xs text-[#aaaaaa]">
                  <span>算力 <strong class="text-[#4fc1ff]">{{ g.util.toFixed(0) }}%</strong></span>
                  <span>显存 <strong class="text-[#4ec9b0]">{{ fmtGB(g.memUsedMb) }}</strong> / {{ fmtGB(g.memTotalMb) }}</span>
                  <span class="inline-flex items-center gap-0.5">
                    <Thermometer :size="11" class="text-[#dcdcaa]" />
                    {{ g.tempC }}°C
                  </span>
                </div>
              </div>

              <!-- Dual Micro Progress Bars (Util + VRAM) -->
              <div class="grid grid-cols-2 gap-2">
                <div class="h-[4px] bg-[#2a2a2a] overflow-hidden" :title="`GPU Util ${g.util}%`">
                  <div class="h-full bg-[#4fc1ff] transition-all" :style="{ width: Math.min(100, g.util) + '%' }" />
                </div>
                <div class="h-[4px] bg-[#2a2a2a] overflow-hidden" :title="`VRAM ${g.memUsedMb}/${g.memTotalMb} MB`">
                  <div
                    class="h-full transition-all"
                    :class="pct(g.memUsedMb, g.memTotalMb) > 85 ? 'bg-[#f48771]' : 'bg-[#c586c0]'"
                    :style="{ width: pct(g.memUsedMb, g.memTotalMb) + '%' }"
                  />
                </div>
              </div>

              <!-- GPU Compute Processes linked to Containers -->
              <div v-if="g.processes.length === 0" class="fs-xs text-[#6e6e6e] font-mono">
                当前无活跃显存进程
              </div>
              <div v-else class="divide-y divide-[#242424] border-t border-[#242424] pt-1">
                <div
                  v-for="gp in g.processes"
                  :key="gp.pid"
                  class="py-1 flex items-center justify-between gap-2 fs-xs font-mono"
                >
                  <div class="flex items-center gap-2 min-w-0">
                    <span class="text-[#7a7a7a] w-[58px] shrink-0">PID {{ gp.pid }}</span>
                    <span class="text-[#cccccc] truncate max-w-[180px]" :title="gp.processName">
                      {{ gp.processName }}
                    </span>
                    <span class="text-[#d8a6ff] shrink-0">{{ fmtGB(gp.usedMemMb) }}</span>
                  </div>

                  <div class="flex items-center gap-1 shrink-0">
                    <template v-if="gp.containerName">
                      <button
                        class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] bg-[#04395e] hover:bg-[#0078d4] text-white fs-xs transition-colors"
                        title="点击跳转到该 Docker 容器详情"
                        @click="emit('jump-container', server.id, gp.containerName)"
                      >
                        <Box :size="11" />
                        <span>{{ gp.containerName }}</span>
                      </button>
                      <button
                        class="ide-icon-btn sm accent"
                        title="查看容器实时日志"
                        @click="emit('open-logs', server.id, gp.containerName)"
                      >
                        <ScrollText :size="11" />
                      </button>
                      <button
                        class="ide-icon-btn sm success"
                        title="进入容器终端"
                        @click="emit('open-terminal', server.id, gp.containerName)"
                      >
                        <Terminal :size="11" />
                      </button>
                    </template>
                    <span v-else class="px-1.5 py-0.5 rounded-[2px] bg-[#262626] text-[#858585]">
                      Host
                    </span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 2. Top Processes -> Docker Container Attribution -->
        <div class="border border-[#2b2b2b] rounded-[2px] bg-[#1b1b1b]">
          <div class="h-[28px] px-2.5 border-b border-[#2b2b2b] flex items-center justify-between select-none">
            <span class="fs-xs font-semibold uppercase tracking-wide text-[#bbbbbb]">
              Top 进程 · 容器归属反查 (/proc/pid/cgroup)
            </span>
            <span class="fs-xs text-[#7a7a7a] font-mono">按 CPU 排序 Top {{ radar.topProcs.length }}</span>
          </div>

          <div class="overflow-x-auto">
            <table class="w-full text-left font-mono fs-xs border-collapse">
              <thead>
                <tr class="border-b border-[#2b2b2b] text-[#858585] bg-[#161616]">
                  <th class="py-1.5 px-2.5 font-normal w-[70px]">PID</th>
                  <th class="py-1.5 px-2 font-normal w-[65px]">CPU%</th>
                  <th class="py-1.5 px-2 font-normal w-[65px]">MEM%</th>
                  <th class="py-1.5 px-2 font-normal w-[80px]">RSS</th>
                  <th class="py-1.5 px-2 font-normal">进程命令</th>
                  <th class="py-1.5 px-2.5 font-normal">归属 Docker 容器</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-[#242424]">
                <tr
                  v-for="proc in radar.topProcs"
                  :key="proc.pid"
                  class="hover:bg-[#252526]"
                >
                  <td class="py-1 px-2.5 text-[#858585]">{{ proc.pid }}</td>
                  <td
                    class="py-1 px-2"
                    :class="proc.cpu >= 80 ? 'text-[#f48771] font-semibold' : proc.cpu >= 30 ? 'text-[#dcdcaa]' : 'text-[#cccccc]'"
                  >
                    {{ proc.cpu.toFixed(1) }}%
                  </td>
                  <td class="py-1 px-2 text-[#cccccc]">{{ proc.mem.toFixed(1) }}%</td>
                  <td class="py-1 px-2 text-[#9cdcfe]">{{ fmtGB(Math.round(proc.rssMb)) }}</td>
                  <td class="py-1 px-2 text-[#e5e5e5] max-w-[180px] truncate" :title="proc.command">
                    {{ proc.command }}
                  </td>
                  <td class="py-1 px-2.5">
                    <div v-if="proc.containerName" class="flex items-center gap-1">
                      <button
                        class="inline-flex items-center gap-1 px-1.5 py-0.5 rounded-[2px] bg-[#04395e] hover:bg-[#0078d4] text-white transition-colors"
                        title="跳转到该容器详情"
                        @click="emit('jump-container', server.id, proc.containerName)"
                      >
                        <Box :size="11" />
                        <span>{{ proc.containerName }}</span>
                      </button>
                      <button
                        class="ide-icon-btn sm accent"
                        title="查看日志"
                        @click="emit('open-logs', server.id, proc.containerName)"
                      >
                        <ScrollText :size="11" />
                      </button>
                      <button
                        class="ide-icon-btn sm success"
                        title="进入终端"
                        @click="emit('open-terminal', server.id, proc.containerName)"
                      >
                        <Terminal :size="11" />
                      </button>
                    </div>
                    <span v-else class="text-[#666]">Host</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </template>
    </div>
  </section>
</template>
