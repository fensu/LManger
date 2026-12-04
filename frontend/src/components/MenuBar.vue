<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import {
  Blocks,
  BookOpen,
  FileCode2,
  FolderPlus,
  HelpCircle,
  Layers,
  Moon,
  Plus,
  RefreshCw,
  ScrollText,
  Server,
  Settings,
  Sun,
  Terminal,
  Upload,
  Download,
  Wifi,
  Power,
  Radar,
  HardDrive,
} from 'lucide-vue-next'

const props = defineProps<{
  themeMode: 'dark' | 'light'
  panelOpen: boolean
  activeView: 'servers' | 'projects' | 'settings'
  appVersion: string
}>()

const emit = defineEmits<{
  (e: 'action', name: string): void
}>()

type MenuKey = 'file' | 'edit' | 'view' | 'plugins' | 'tools' | 'help'
const openMenu = ref<MenuKey | null>(null)
const barRef = ref<HTMLElement | null>(null)

function toggleMenu(k: MenuKey) {
  openMenu.value = openMenu.value === k ? null : k
}

function hoverMenu(k: MenuKey) {
  if (openMenu.value !== null) {
    openMenu.value = k
  }
}

function trigger(name: string) {
  openMenu.value = null
  emit('action', name)
}

function onDocClick(e: MouseEvent) {
  if (barRef.value && !barRef.value.contains(e.target as Node)) {
    openMenu.value = null
  }
}

onMounted(() => document.addEventListener('mousedown', onDocClick))
onBeforeUnmount(() => document.removeEventListener('mousedown', onDocClick))
</script>

<template>
  <header
    ref="barRef"
    class="h-[28px] bg-[#181818] border-b border-[#2b2b2b] px-2 flex items-center justify-between select-none shrink-0 z-40"
  >
    <!-- Left Native-Style Desktop Menu Items -->
    <div class="flex items-center gap-0.5 h-full">
      <div class="flex items-center gap-1.5 pr-2 mr-1 border-r border-[#2b2b2b]">
        <span class="w-2 h-2 rounded-full bg-[#2f71e3]" />
        <span class="font-semibold text-[12px] tracking-tight text-[#e5e5e5]">LManger</span>
      </div>

      <!-- 文件 File -->
      <div class="relative h-full flex items-center">
        <button
          class="px-2 h-[22px] rounded-[3px] text-[12px] transition-colors"
          :class="openMenu === 'file' ? 'bg-[#2a2d2e] text-white' : 'text-[#cccccc] hover:bg-[#2a2d2e]'"
          @click="toggleMenu('file')"
          @mouseenter="hoverMenu('file')"
        >
          文件(F)
        </button>
        <div
          v-if="openMenu === 'file'"
          class="absolute left-0 top-[27px] w-[220px] py-1 rounded-[4px] bg-[#252526] border border-[#3c3c3c] shadow-2xl z-50 text-[12px]"
        >
          <button class="menu-item" @click="trigger('new-server')">
            <span class="flex items-center gap-2"><Server :size="13" class="text-[#4fc1ff]" />添加服务器...</span>
          </button>
          <button class="menu-item" @click="trigger('new-project')">
            <span class="flex items-center gap-2"><FolderPlus :size="13" class="text-[#4ec9b0]" />新建项目...</span>
          </button>
          <div class="my-1 border-t border-[#333]" />
          <button class="menu-item" @click="trigger('lan-sync')">
            <span class="flex items-center gap-2"><Wifi :size="13" class="text-[#4ec9b0]" />局域网团队同步...</span>
          </button>
          <button class="menu-item" @click="trigger('open-settings')">
            <span class="flex items-center gap-2"><Upload :size="13" class="text-[#dcdcaa]" />导入 / 导出加密配置...</span>
          </button>
          <div class="my-1 border-t border-[#333]" />
          <button class="menu-item text-[#f48771]" @click="trigger('quit')">
            <span class="flex items-center gap-2"><Power :size="13" />退出 LManger</span>
          </button>
        </div>
      </div>

      <!-- 编辑 Edit -->
      <div class="relative h-full flex items-center">
        <button
          class="px-2 h-[22px] rounded-[3px] text-[12px] transition-colors"
          :class="openMenu === 'edit' ? 'bg-[#2a2d2e] text-white' : 'text-[#cccccc] hover:bg-[#2a2d2e]'"
          @click="toggleMenu('edit')"
          @mouseenter="hoverMenu('edit')"
        >
          编辑(E)
        </button>
        <div
          v-if="openMenu === 'edit'"
          class="absolute left-0 top-[27px] w-[210px] py-1 rounded-[4px] bg-[#252526] border border-[#3c3c3c] shadow-2xl z-50 text-[12px]"
        >
          <button class="menu-item" @click="trigger('refresh-all')">
            <span class="flex items-center gap-2"><RefreshCw :size="13" />刷新当前服务器容器</span>
          </button>
          <button class="menu-item" @click="trigger('copy-selected-container')">
            <span class="flex items-center gap-2"><FileCode2 :size="13" />复制当前容器名称</span>
          </button>
          <div class="my-1 border-t border-[#333]" />
          <button class="menu-item" @click="trigger('open-settings')">
            <span class="flex items-center gap-2"><Settings :size="13" />首选项与安全设置</span>
          </button>
        </div>
      </div>

      <!-- 视图 View -->
      <div class="relative h-full flex items-center">
        <button
          class="px-2 h-[22px] rounded-[3px] text-[12px] transition-colors"
          :class="openMenu === 'view' ? 'bg-[#2a2d2e] text-white' : 'text-[#cccccc] hover:bg-[#2a2d2e]'"
          @click="toggleMenu('view')"
          @mouseenter="hoverMenu('view')"
        >
          视图(V)
        </button>
        <div
          v-if="openMenu === 'view'"
          class="absolute left-0 top-[27px] w-[220px] py-1 rounded-[4px] bg-[#252526] border border-[#3c3c3c] shadow-2xl z-50 text-[12px]"
        >
          <button class="menu-item" @click="trigger('view-servers')">
            <span class="flex items-center gap-2"><Server :size="13" />服务器视图</span>
            <span v-if="activeView === 'servers'" class="text-[#4fc1ff]">✓</span>
          </button>
          <button class="menu-item" @click="trigger('view-projects')">
            <span class="flex items-center gap-2"><Layers :size="13" />项目视图</span>
            <span v-if="activeView === 'projects'" class="text-[#4fc1ff]">✓</span>
          </button>
          <div class="my-1 border-t border-[#333]" />
          <button class="menu-item" @click="trigger('toggle-panel')">
            <span class="flex items-center gap-2"><Terminal :size="13" />{{ panelOpen ? '隐藏底部面板' : '显示底部面板' }}</span>
          </button>
          <button class="menu-item" @click="trigger('toggle-theme')">
            <span class="flex items-center gap-2">
              <component :is="themeMode === 'dark' ? Sun : Moon" :size="13" class="text-[#dcdcaa]" />
              切换为{{ themeMode === 'dark' ? '浅色主题' : '深色主题' }}
            </span>
          </button>
          <div class="my-1 border-t border-[#333]" />
          <button class="menu-item" @click="trigger('font-inc')">
            <span>放大界面字体 (A+)</span>
          </button>
          <button class="menu-item" @click="trigger('font-dec')">
            <span>缩小界面字体 (A-)</span>
          </button>
        </div>
      </div>

      <!-- 插件 Plugins -->
      <div class="relative h-full flex items-center">
        <button
          class="px-2 h-[22px] rounded-[3px] text-[12px] transition-colors flex items-center gap-1"
          :class="openMenu === 'plugins' ? 'bg-[#2a2d2e] text-white' : 'text-[#cccccc] hover:bg-[#2a2d2e]'"
          @click="toggleMenu('plugins')"
          @mouseenter="hoverMenu('plugins')"
        >
          <span>插件(P)</span>
        </button>
        <div
          v-if="openMenu === 'plugins'"
          class="absolute left-0 top-[27px] w-[235px] py-1 rounded-[4px] bg-[#252526] border border-[#3c3c3c] shadow-2xl z-50 text-[12px]"
        >
          <button class="menu-item" @click="trigger('open-plugins')">
            <span class="flex items-center gap-2"><Blocks :size="13" class="text-[#c586c0]" />插件管理中心 (启停/扩展)...</span>
          </button>
          <div class="my-1 border-t border-[#333]" />
          <button class="menu-item" @click="trigger('open-snippets')">
            <span class="flex items-center gap-2"><BookOpen :size="13" class="text-[#4ec9b0]" />Linux 排障命令手册</span>
          </button>
          <button class="menu-item" @click="trigger('open-multi-logs')">
            <span class="flex items-center gap-2"><ScrollText :size="13" class="text-[#4fc1ff]" />跨服多容器聚合日志</span>
          </button>
        </div>
      </div>

      <!-- 工具 Tools -->
      <div class="relative h-full flex items-center">
        <button
          class="px-2 h-[22px] rounded-[3px] text-[12px] transition-colors"
          :class="openMenu === 'tools' ? 'bg-[#2a2d2e] text-white' : 'text-[#cccccc] hover:bg-[#2a2d2e]'"
          @click="toggleMenu('tools')"
          @mouseenter="hoverMenu('tools')"
        >
          工具(T)
        </button>
        <div
          v-if="openMenu === 'tools'"
          class="absolute left-0 top-[27px] w-[225px] py-1 rounded-[4px] bg-[#252526] border border-[#3c3c3c] shadow-2xl z-50 text-[12px]"
        >
          <button class="menu-item" @click="trigger('open-multi-logs')">
            <span class="flex items-center gap-2"><ScrollText :size="13" class="text-[#4fc1ff]" />多容器聚合日志 & 导出</span>
          </button>
          <button class="menu-item" @click="trigger('open-snippets')">
            <span class="flex items-center gap-2"><BookOpen :size="13" class="text-[#4ec9b0]" />常用快捷命令库 (Linux手册)</span>
          </button>
          <button class="menu-item" @click="trigger('open-radar')">
            <span class="flex items-center gap-2"><Radar :size="13" class="text-[#dcdcaa]" />当前服务器 GPU / 进程雷达</span>
          </button>
          <button class="menu-item" @click="trigger('open-disk')">
            <span class="flex items-center gap-2"><HardDrive :size="13" class="text-[#4fc1ff]" />磁盘空间分析器 (极速扫描大文件)</span>
          </button>
        </div>
      </div>

      <!-- 帮助 Help -->
      <div class="relative h-full flex items-center">
        <button
          class="px-2 h-[22px] rounded-[3px] text-[12px] transition-colors"
          :class="openMenu === 'help' ? 'bg-[#2a2d2e] text-white' : 'text-[#cccccc] hover:bg-[#2a2d2e]'"
          @click="toggleMenu('help')"
          @mouseenter="hoverMenu('help')"
        >
          帮助(H)
        </button>
        <div
          v-if="openMenu === 'help'"
          class="absolute left-0 top-[27px] w-[210px] py-1 rounded-[4px] bg-[#252526] border border-[#3c3c3c] shadow-2xl z-50 text-[12px]"
        >
          <button class="menu-item" @click="trigger('open-about')">
            <span class="flex items-center gap-2"><Download :size="13" class="text-[#4fc1ff]" />检查自动更新...</span>
          </button>
          <button class="menu-item" @click="trigger('open-about')">
            <span class="flex items-center gap-2"><HelpCircle :size="13" />关于 LManger ({{ appVersion }})</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Right Quick Pills -->
    <div class="flex items-center gap-1.5">
      <button
        class="px-2 h-[20px] rounded-[3px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] text-[11px] text-[#4ec9b0] flex items-center gap-1"
        title="打开 Linux 排障命令手册"
        @click="trigger('open-snippets')"
      >
        <BookOpen :size="11" />
        <span>命令手册</span>
      </button>
      <button
        class="px-2 h-[20px] rounded-[3px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] text-[11px] text-[#c586c0] flex items-center gap-1"
        title="打开插件管理中心"
        @click="trigger('open-plugins')"
      >
        <Blocks :size="11" />
        <span>插件</span>
      </button>
    </div>
  </header>
</template>

<style scoped>
.menu-item {
  width: 100%;
  padding: 5px 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  text-align: left;
  color: #cccccc;
  transition: background-color 0.1s;
}
.menu-item:hover {
  background-color: #04395e;
  color: #ffffff;
}
</style>
