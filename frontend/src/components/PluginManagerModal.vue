<script setup lang="ts">
import { computed, ref } from 'vue'
import { NModal } from 'naive-ui'
import { Blocks, CheckCircle2, Clock, Package, Power } from 'lucide-vue-next'
import {
  PLUGIN_CATALOG,
  isPluginEnabled,
  togglePlugin,
  type PluginManifest,
} from '../plugins/registry'

const props = defineProps<{
  show: boolean
}>()

const emit = defineEmits<{
  (e: 'update:show', v: boolean): void
  (e: 'notify', msg: string): void
}>()

const catFilter = ref<'all' | 'middleware' | 'ops' | 'network'>('all')

const filteredPlugins = computed(() => {
  if (catFilter.value === 'all') return PLUGIN_CATALOG
  return PLUGIN_CATALOG.filter((p) => p.category === catFilter.value)
})

function onToggle(p: PluginManifest) {
  togglePlugin(p.id)
  const enabled = isPluginEnabled(p.id)
  emit('notify', `${p.name} 已${enabled ? '启用' : '停用'}`)
}
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    title="插件管理中心 (Plugin Architecture)"
    style="width: 720px; max-width: 94vw"
    @update:show="emit('update:show', $event)"
  >
    <div class="space-y-3">
      <!-- Architecture Note Banner -->
      <div class="p-2.5 rounded-[4px] bg-[#181818] border border-[#2b2b2b] flex items-start gap-2.5 fs-xs text-[#a0a0a0]">
        <Package :size="16" class="text-[#4fc1ff] shrink-0 mt-0.5" />
        <div class="space-y-0.5">
          <div class="text-[#e5e5e5] font-medium">当前版本：Full 全量离线包（内网同事开箱即用，前端组件按需懒加载）</div>
          <div>
            可随时停用不需要的插件以保持界面清爽；Elasticsearch 浏览器与多容器聚合日志采用零额外依赖设计，不增加主程序体积。后续重型中间件（MySQL/MQ）将支持按需下载外置插件包。
          </div>
        </div>
      </div>

      <!-- Category Filter -->
      <div class="flex items-center gap-1.5">
        <button
          v-for="tab in ([
            { k: 'all', l: '全部插件' },
            { k: 'middleware', l: '中间件浏览器' },
            { k: 'ops', l: '运维与日志' },
            { k: 'network', l: '网络与隧道' },
          ] as const)"
          :key="tab.k"
          class="px-2.5 h-[26px] rounded-[3px] fs-xs border transition-colors"
          :class="
            catFilter === tab.k
              ? 'bg-[#04395e] border-[#2f71e3] text-white'
              : 'bg-[#252526] border-[#333] text-[#999] hover:text-white'
          "
          @click="catFilter = tab.k"
        >
          {{ tab.l }}
        </button>
      </div>

      <!-- Plugin List -->
      <div class="space-y-2 max-h-[420px] overflow-y-auto pr-1">
        <div
          v-for="p in filteredPlugins"
          :key="p.id"
          class="p-3 rounded-[4px] bg-[#1e1e1e] border border-[#2d2d2d] flex items-center justify-between gap-3"
        >
          <div class="min-w-0 flex-1 space-y-1">
            <div class="flex items-center gap-2 flex-wrap">
              <Blocks :size="14" class="text-[#c586c0] shrink-0" />
              <span class="font-medium fs-sm text-[#e5e5e5]">{{ p.name }}</span>
              <span class="font-mono text-[11px] px-1.5 py-0.5 rounded-[2px] bg-[#252526] text-[#858585]">
                v{{ p.version }}
              </span>
              <span class="font-mono text-[11px] px-1.5 py-0.5 rounded-[2px] bg-[#252526] text-[#4fc1ff]">
                {{ p.sizeHint }}
              </span>
            </div>
            <div class="fs-xs text-[#999] leading-relaxed">{{ p.description }}</div>
          </div>

          <div class="shrink-0">
            <button
              v-if="p.status === 'installed'"
              class="px-3 h-[28px] rounded-[3px] fs-xs font-medium flex items-center gap-1.5 border transition-colors"
              :class="
                isPluginEnabled(p.id)
                  ? 'bg-[#1f5c35] border-[#2e854e] text-white hover:bg-[#267041]'
                  : 'bg-[#252526] border-[#3c3c3c] text-[#999] hover:text-white'
              "
              @click="onToggle(p)"
            >
              <component :is="isPluginEnabled(p.id) ? CheckCircle2 : Power" :size="13" />
              <span>{{ isPluginEnabled(p.id) ? '已启用' : '已停用' }}</span>
            </button>
            <span
              v-else
              class="px-2.5 h-[26px] rounded-[3px] bg-[#252526] border border-[#333] text-[#858585] fs-xs inline-flex items-center gap-1"
            >
              <Clock :size="12" />
              <span>规划中</span>
            </span>
          </div>
        </div>
      </div>
    </div>
  </NModal>
</template>
