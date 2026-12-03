<script setup lang="ts">
import { FolderKanban, Server, Settings, PanelBottom } from 'lucide-vue-next'

defineProps<{
  activeView: 'projects' | 'servers' | 'settings'
  panelOpen: boolean
  activeTransfers: number
}>()

const emit = defineEmits<{
  (e: 'select-view', view: 'projects' | 'servers' | 'settings'): void
  (e: 'toggle-panel'): void
}>()
</script>

<template>
  <aside class="w-[44px] h-full bg-[#181818] border-r border-[#2b2b2b] flex flex-col items-center justify-between py-1 shrink-0">
    <div class="flex flex-col items-center w-full gap-0.5">
      <button
        class="relative w-full h-[40px] flex items-center justify-center transition-colors"
        :class="activeView === 'servers' ? 'text-white' : 'text-[#858585] hover:text-[#cccccc]'"
        title="服务器视图 (三栏切换)"
        @click="emit('select-view', 'servers')"
      >
        <span
          v-if="activeView === 'servers'"
          class="absolute left-0 top-1.5 bottom-1.5 w-[2px] bg-[#0078d4]"
        />
        <Server :size="19" :stroke-width="1.6" />
      </button>

      <button
        class="relative w-full h-[40px] flex items-center justify-center transition-colors"
        :class="activeView === 'projects' ? 'text-white' : 'text-[#858585] hover:text-[#cccccc]'"
        title="项目视图 (跨机容器编排)"
        @click="emit('select-view', 'projects')"
      >
        <span
          v-if="activeView === 'projects'"
          class="absolute left-0 top-1.5 bottom-1.5 w-[2px] bg-[#0078d4]"
        />
        <FolderKanban :size="19" :stroke-width="1.6" />
      </button>
    </div>

    <div class="flex flex-col items-center w-full gap-0.5">
      <button
        class="relative w-full h-[38px] flex items-center justify-center transition-colors"
        :class="panelOpen ? 'text-[#cccccc]' : 'text-[#858585] hover:text-[#cccccc]'"
        title="切换底部面板 (日志 / 终端 / 传输)"
        @click="emit('toggle-panel')"
      >
        <PanelBottom :size="18" :stroke-width="1.6" />
        <span
          v-if="activeTransfers > 0"
          class="absolute top-1.5 right-2 w-2 h-2 rounded-full bg-[#0078d4]"
        />
      </button>

      <button
        class="relative w-full h-[38px] flex items-center justify-center transition-colors"
        :class="activeView === 'settings' ? 'text-white' : 'text-[#858585] hover:text-[#cccccc]'"
        title="偏好设置"
        @click="emit('select-view', 'settings')"
      >
        <span
          v-if="activeView === 'settings'"
          class="absolute left-0 top-1.5 bottom-1.5 w-[2px] bg-[#0078d4]"
        />
        <Settings :size="18" :stroke-width="1.6" />
      </button>
    </div>
  </aside>
</template>
