<script setup lang="ts">
import { Radio, PanelBottom, UploadCloud } from 'lucide-vue-next'

defineProps<{
  onlineCount: number
  totalServers: number
  activeTransfers: number
  panelOpen: boolean
  statusMessage: string
}>()

const emit = defineEmits<{
  (e: 'toggle-panel'): void
  (e: 'open-transfers'): void
}>()
</script>

<template>
  <footer class="h-[22px] bg-[#0078d4] text-white px-2.5 flex items-center justify-between text-[11px] shrink-0 select-none">
    <div class="flex items-center gap-3">
      <div class="flex items-center gap-1" title="在线 SSH 服务器节点">
        <Radio :size="12" />
        <span>SSH {{ onlineCount }}/{{ totalServers }}</span>
      </div>
      <span v-if="statusMessage" class="opacity-90 truncate max-w-[420px]">
        {{ statusMessage }}
      </span>
    </div>

    <div class="flex items-center gap-2">
      <button
        v-if="activeTransfers > 0"
        class="flex items-center gap-1 px-1.5 h-[18px] rounded hover:bg-white/15"
        title="查看传输进度"
        @click="emit('open-transfers')"
      >
        <UploadCloud :size="12" class="animate-pulse" />
        <span>传输中 ({{ activeTransfers }})</span>
      </button>
      <button
        class="flex items-center gap-1 px-1.5 h-[18px] rounded hover:bg-white/15"
        title="切换底部面板"
        @click="emit('toggle-panel')"
      >
        <PanelBottom :size="12" />
      </button>
      <span class="opacity-75 font-mono text-[10px]">LManger</span>
    </div>
  </footer>
</template>
