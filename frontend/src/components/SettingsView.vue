<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import {
  Search,
  X,
  Download,
  Upload,
  Eye,
  EyeOff,
  Sliders,
  Palette,
  ShieldCheck,
  Keyboard,
  Users,
  RefreshCw,
  GitMerge,
  Copy,
  Sun,
  Moon,
  Info,
  ExternalLink,
  ArrowUpCircle,
  CheckCircle2,
} from 'lucide-vue-next'
import { api } from '../api'
import { LOCALE_OPTIONS, useI18n, type Locale } from '../i18n'
import type {
  ApplySyncRequest,
  DiscoveredPeer,
  LanSyncStatus,
  SyncDiffResult,
  UpdateInfo,
  UpdateProgress,
} from '../types'
import LanSyncModal from './LanSyncModal.vue'

const props = defineProps<{
  defaultBackup: boolean
  defaultLogTail: number
  autoRestartAfterUpload: boolean
  confirmDangerousActions: boolean
  fontSize: number
  fontFamily: string
  themeMode: 'dark' | 'light'
}>()

const emit = defineEmits<{
  (e: 'update:defaultBackup', val: boolean): void
  (e: 'update:defaultLogTail', val: number): void
  (e: 'update:autoRestartAfterUpload', val: boolean): void
  (e: 'update:confirmDangerousActions', val: boolean): void
  (e: 'update:fontSize', val: number): void
  (e: 'update:fontFamily', val: string): void
  (e: 'update:themeMode', val: 'dark' | 'light'): void
  (e: 'config-imported'): void
  (e: 'notify', msg: string): void
  (e: 'close'): void
}>()

const { locale, setLocale, t } = useI18n()

type SectionId = 'appearance' | 'general' | 'lansync' | 'backup' | 'shortcuts' | 'about'

const activeSection = ref<SectionId>('appearance')
const searchText = ref('')

const sections = computed<{ id: SectionId; label: string; desc: string; icon: any; keywords: string }[]>(() => [
  {
    id: 'appearance',
    label: t('settings.sec.appearance'),
    desc: t('settings.sec.appearanceDesc'),
    icon: Palette,
    keywords: '外观 字体 字号 语言 font size language appearance theme 大小 主题 浅色 深色',
  },
  {
    id: 'general',
    label: t('settings.sec.general'),
    desc: t('settings.sec.generalDesc'),
    icon: Sliders,
    keywords: '常规 运维 确认 备份 重启 日志 tail backup confirm general',
  },
  {
    id: 'lansync',
    label: t('settings.sec.lansync'),
    desc: t('settings.sec.lansyncDesc'),
    icon: Users,
    keywords: '局域网 同步 团队 协作 备注 git diff merge lan sync',
  },
  {
    id: 'backup',
    label: t('settings.sec.backup'),
    desc: t('settings.sec.backupDesc'),
    icon: ShieldCheck,
    keywords: '导入 导出 备份 加密 json ssh 密码 迁移 export import',
  },
  {
    id: 'shortcuts',
    label: t('settings.sec.shortcuts'),
    desc: t('settings.sec.shortcutsDesc'),
    icon: Keyboard,
    keywords: '快捷键 安全 aes sqlite shortcuts',
  },
  {
    id: 'about',
    label: t('settings.sec.about'),
    desc: t('settings.sec.aboutDesc'),
    icon: Info,
    keywords: '关于 版本 更新 自动更新 github about update version',
  },
])

const filteredSections = computed(() => {
  const q = searchText.value.trim().toLowerCase()
  if (!q) return sections.value
  return sections.value.filter(
    (s) => s.label.toLowerCase().includes(q) || s.keywords.toLowerCase().includes(q)
  )
})

const currentMeta = computed(
  () => sections.value.find((s) => s.id === activeSection.value) || sections.value[0]
)

const FONT_SIZE_OPTIONS = [14, 16, 18, 20, 22, 24]
const FONT_FAMILY_OPTIONS = [
  { label: 'Segoe UI (默认)', value: '"Segoe UI", "Microsoft YaHei", system-ui, sans-serif' },
  { label: '微软雅黑 (清晰中文)', value: '"Microsoft YaHei", "Segoe UI", sans-serif' },
  { label: '系统无衬线', value: 'system-ui, -apple-system, "PingFang SC", sans-serif' },
  { label: '等宽极客 (Cascadia)', value: '"Cascadia Code", "JetBrains Mono", Consolas, monospace' },
]
const TAIL_OPTIONS = [100, 300, 500, 1000, 2000]

// Backup state
const passphrase = ref('')
const showPass = ref(false)
const replaceExisting = ref(false)
const busy = ref(false)
const feedback = ref<{ ok: boolean; text: string } | null>(null)

// --- LAN Team Sync State ---
const lanEnabled = ref(localStorage.getItem('lmanger.lanSync.enabled') === 'true')
const lanPeerName = ref(localStorage.getItem('lmanger.lanSync.peerName') || '')
const lanPort = ref(Number(localStorage.getItem('lmanger.lanSync.port')) || 19876)
const lanToken = ref(localStorage.getItem('lmanger.lanSync.token') || '')
const lanStatus = ref<LanSyncStatus | null>(null)
const lanPeers = ref<DiscoveredPeer[]>([])
const manualPeerAddr = ref(localStorage.getItem('lmanger.lanSync.lastPeer') || '')
const lanBusy = ref(false)
const lanMsg = ref<{ ok: boolean; text: string } | null>(null)

const diffModalOpen = ref(false)
const currentDiff = ref<SyncDiffResult | null>(null)
const applyingMerge = ref(false)
let peerPollTimer: number | null = null

async function refreshLanStatusAndPeers() {
  try {
    lanStatus.value = await api.getLanSyncStatus()
    if (!lanPeerName.value && lanStatus.value.peerName) {
      lanPeerName.value = lanStatus.value.peerName
    }
    lanPeers.value = (await api.listLanSyncPeers()) || []
  } catch {
    // ignore
  }
}

async function applyLanConfig(enabled: boolean) {
  lanEnabled.value = enabled
  localStorage.setItem('lmanger.lanSync.enabled', String(enabled))
  localStorage.setItem('lmanger.lanSync.peerName', lanPeerName.value)
  localStorage.setItem('lmanger.lanSync.port', String(lanPort.value))
  localStorage.setItem('lmanger.lanSync.token', lanToken.value)
  lanMsg.value = null
  try {
    const st = await api.configureLanSync({
      enabled,
      peerName: lanPeerName.value,
      port: lanPort.value,
      token: lanToken.value,
    })
    lanStatus.value = st
    if (st.error) {
      lanMsg.value = { ok: false, text: st.error }
    } else {
      lanMsg.value = {
        ok: true,
        text: st.running ? `局域网共享已开启 (端口 ${st.port})` : '局域网共享已关闭',
      }
    }
    lanPeers.value = (await api.listLanSyncPeers()) || []
  } catch (err: any) {
    lanMsg.value = { ok: false, text: String(err) }
  }
}

async function pullPeerForDiff(addr: string) {
  if (!addr.trim()) {
    lanMsg.value = { ok: false, text: '请输入同事的局域网 IP:端口' }
    return
  }
  localStorage.setItem('lmanger.lanSync.lastPeer', addr.trim())
  lanBusy.value = true
  lanMsg.value = null
  try {
    const diff = await api.fetchLanSyncDiff(addr.trim(), lanToken.value)
    currentDiff.value = diff
    diffModalOpen.value = true
  } catch (err: any) {
    lanMsg.value = { ok: false, text: String(err) }
  } finally {
    lanBusy.value = false
  }
}

async function handleApplyMerge(req: ApplySyncRequest) {
  applyingMerge.value = true
  try {
    const res = await api.applyLanSyncDecisions(req)
    diffModalOpen.value = false
    const text = `合并完成: 更新 ${res.appliedNotes} 条备注 · 合并 ${res.appliedProjects} 个项目 (新增 ${res.addedContainers} 容器, ${res.addedBookmarks} 书签)`
    lanMsg.value = { ok: true, text }
    emit('notify', text)
    emit('config-imported')
  } catch (err: any) {
    lanMsg.value = { ok: false, text: String(err) }
  } finally {
    applyingMerge.value = false
  }
}

function copyLanAddr(ip: string, port: number) {
  const addr = `${ip}:${port}`
  api.copyText(addr)
  emit('notify', `已复制本机同步地址: ${addr}`)
}

// --- About & Auto Update State ---
const appVersion = ref('v1.1.0')
const checkingUpdate = ref(false)
const updateInfo = ref<UpdateInfo | null>(null)
const updateErr = ref('')
const updating = ref(false)
const updateProg = ref<UpdateProgress | null>(null)

async function handleCheckUpdate() {
  checkingUpdate.value = true
  updateErr.value = ''
  try {
    updateInfo.value = await api.checkForUpdate()
  } catch (err: any) {
    updateErr.value = String(err)
  } finally {
    checkingUpdate.value = false
  }
}

async function handleDownloadAndApply() {
  if (!updateInfo.value?.assetUrl) {
    if (updateInfo.value?.releaseUrl) {
      api.openBrowserURL(updateInfo.value.releaseUrl)
    }
    return
  }
  updating.value = true
  updateErr.value = ''
  try {
    await api.downloadAndApplyUpdate(updateInfo.value.assetUrl, updateInfo.value.assetName)
  } catch (err: any) {
    updateErr.value = String(err)
    updating.value = false
  }
}

function formatMB(bytes: number): string {
  if (!bytes) return '0 MB'
  return `${(bytes / (1024 * 1024)).toFixed(2)} MB`
}

onMounted(async () => {
  try {
    appVersion.value = await api.getAppVersion()
  } catch {
    // ignore
  }
  api.onEvent('update:progress', (p: UpdateProgress) => {
    updateProg.value = p
    if (p.status === 'error') {
      updating.value = false
      updateErr.value = p.error
    }
  })
  refreshLanStatusAndPeers()
  peerPollTimer = window.setInterval(refreshLanStatusAndPeers, 4000)
})

onBeforeUnmount(() => {
  api.offEvent('update:progress')
  if (peerPollTimer) window.clearInterval(peerPollTimer)
})

async function handleExport() {
  if (!passphrase.value.trim()) {
    feedback.value = { ok: false, text: '请先输入加密口令' }
    return
  }
  busy.value = true
  feedback.value = null
  try {
    const savedPath = await api.exportConfig(passphrase.value)
    if (savedPath) {
      feedback.value = { ok: true, text: `已加密导出至: ${savedPath}` }
      emit('notify', `配置已加密导出: ${savedPath}`)
    }
  } catch (err: any) {
    feedback.value = { ok: false, text: String(err) }
  } finally {
    busy.value = false
  }
}

async function handleImport() {
  if (!passphrase.value.trim()) {
    feedback.value = { ok: false, text: '请先输入解密口令' }
    return
  }
  if (replaceExisting.value && !window.confirm('覆盖导入将清空本地现有服务器、项目与书签，确认继续？')) {
    return
  }
  busy.value = true
  feedback.value = null
  try {
    const res = await api.importConfig(passphrase.value, replaceExisting.value)
    if (res) {
      const msg = `导入成功: ${res.servers} 台服务器 · ${res.projects} 个项目 · ${res.containers} 个容器 · ${res.bookmarks} 个书签`
      feedback.value = { ok: true, text: msg }
      emit('notify', msg)
      emit('config-imported')
    }
  } catch (err: any) {
    feedback.value = { ok: false, text: String(err) }
  } finally {
    busy.value = false
  }
}
</script>

<template>
  <div class="flex-1 h-full flex bg-[#0d0d0f] text-[#d4d4d4] overflow-hidden">
    <!-- Left Settings Navigation Column -->
    <aside class="w-[225px] h-full bg-[#121215] border-r border-[#222227] flex flex-col p-3 shrink-0">
      <!-- Pill Search Box -->
      <div class="relative flex items-center mb-4">
        <Search :size="14" class="absolute left-3 text-[#7a7a85] pointer-events-none" />
        <input
          v-model="searchText"
          type="text"
          class="w-full h-[32px] pl-8 pr-3 rounded-full bg-[#1a1a1f] border border-[#2b2b32] focus:border-[#2f71e3] text-[#e5e5e5] fs-sm outline-none placeholder-[#6e6e78]"
          :placeholder="t('settings.search')"
        />
      </div>

      <div class="px-2.5 mb-1.5 fs-xs font-medium text-[#757580]">{{ t('settings.title') }}</div>

      <nav class="space-y-1 flex-1 overflow-y-auto">
        <button
          v-for="sec in filteredSections"
          :key="sec.id"
          class="w-full px-3 h-[34px] rounded-[6px] flex items-center gap-2.5 fs-sm transition-colors text-left"
          :class="
            activeSection === sec.id
              ? 'bg-[#24242a] text-white font-medium'
              : 'text-[#a0a0aa] hover:bg-[#1a1a1f] hover:text-[#e5e5e5]'
          "
          @click="activeSection = sec.id"
        >
          <component :is="sec.icon" :size="15" class="shrink-0 opacity-85" />
          <span class="truncate">{{ sec.label }}</span>
        </button>
      </nav>

      <div class="pt-3 border-t border-[#222227] px-2 fs-xs text-[#686872] font-mono">
        LManger Desktop
      </div>
    </aside>

    <!-- Right Main Settings Content -->
    <main class="flex-1 h-full overflow-y-auto relative">
      <!-- Top-Right Close Button -->
      <button
        class="fixed top-3 right-4 z-20 w-[30px] h-[30px] rounded-[6px] flex items-center justify-center text-[#85858f] hover:text-white hover:bg-[#222228] transition-colors"
        title="关闭设置并返回工作区"
        @click="emit('close')"
      >
        <X :size="16" />
      </button>

      <div class="max-w-[700px] mx-auto px-8 py-8 space-y-6">
        <!-- Section Title -->
        <div>
          <h1 class="text-[22px] font-semibold text-white tracking-tight">
            {{ currentMeta.label }}
          </h1>
          <p class="mt-1 fs-sm text-[#85858f]">
            {{ currentMeta.desc }}
          </p>
        </div>

        <!-- SECTION: APPEARANCE -->
        <template v-if="activeSection === 'appearance'">
          <div class="space-y-2.5">
            <div class="fs-sm font-semibold text-[#e5e5e5]">{{ t('settings.displayGroup') }}</div>
            <div class="rounded-[10px] border border-[#24242a] bg-[#121215] divide-y divide-[#1f1f24]">
              <!-- Language Selector (zh / en / ja / ko) -->
              <div class="px-4 py-3.5 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-base font-medium text-white">{{ t('settings.language') }}</div>
                  <div class="fs-xs text-[#80808a] mt-0.5">{{ t('settings.languageDesc') }}</div>
                </div>
                <select
                  :value="locale"
                  class="h-[32px] min-w-[130px] px-3 rounded-full bg-[#1c1c22] border border-[#303038] text-[#e5e5e5] fs-sm outline-none focus:border-[#2f71e3] cursor-pointer"
                  @change="setLocale(($event.target as HTMLSelectElement).value as Locale)"
                >
                  <option v-for="opt in LOCALE_OPTIONS" :key="opt.value" :value="opt.value">
                    {{ opt.label }}
                  </option>
                </select>
              </div>

              <!-- Theme Mode -->
              <div class="px-4 py-3.5 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-base font-medium text-white">{{ t('settings.theme') }}</div>
                  <div class="fs-xs text-[#80808a] mt-0.5">{{ t('settings.themeDesc') }}</div>
                </div>
                <div class="inline-flex p-0.5 rounded-full bg-[#1a1a1f] border border-[#2e2e36] shrink-0">
                  <button
                    class="px-3 h-[28px] rounded-full fs-xs flex items-center gap-1.5 transition-colors"
                    :class="themeMode === 'dark' ? 'bg-[#2f71e3] text-white font-medium' : 'text-[#80808a]'"
                    @click="emit('update:themeMode', 'dark')"
                  >
                    <Moon :size="13" />
                    <span>{{ t('settings.themeDark') }}</span>
                  </button>
                  <button
                    class="px-3 h-[28px] rounded-full fs-xs flex items-center gap-1.5 transition-colors"
                    :class="themeMode === 'light' ? 'bg-[#2f71e3] text-white font-medium' : 'text-[#80808a]'"
                    @click="emit('update:themeMode', 'light')"
                  >
                    <Sun :size="13" />
                    <span>{{ t('settings.themeLight') }}</span>
                  </button>
                </div>
              </div>

              <!-- Font Family -->
              <div class="px-4 py-3.5 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-base font-medium text-white">{{ t('settings.fontFamily') }}</div>
                  <div class="fs-xs text-[#80808a] mt-0.5">{{ t('settings.fontFamilyDesc') }}</div>
                </div>
                <select
                  :value="fontFamily"
                  class="h-[32px] px-3 rounded-full bg-[#1c1c22] border border-[#303038] text-[#e5e5e5] fs-sm outline-none focus:border-[#2f71e3] cursor-pointer"
                  @change="emit('update:fontFamily', ($event.target as HTMLSelectElement).value)"
                >
                  <option v-for="f in FONT_FAMILY_OPTIONS" :key="f.label" :value="f.value">
                    {{ f.label }}
                  </option>
                </select>
              </div>

              <!-- Font Size -->
              <div class="px-4 py-3.5 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-base font-medium text-white">{{ t('settings.fontSize') }}</div>
                  <div class="fs-xs text-[#80808a] mt-0.5">{{ t('settings.fontSizeDesc') }}</div>
                </div>
                <select
                  :value="fontSize"
                  class="h-[32px] min-w-[96px] px-3 rounded-full bg-[#1c1c22] border border-[#303038] text-[#e5e5e5] fs-sm font-mono outline-none focus:border-[#2f71e3] cursor-pointer"
                  @change="emit('update:fontSize', Number(($event.target as HTMLSelectElement).value))"
                >
                  <option v-for="sz in FONT_SIZE_OPTIONS" :key="sz" :value="sz">
                    {{ sz }}px
                  </option>
                </select>
              </div>
            </div>
          </div>

          <!-- Live Preview Card -->
          <div class="space-y-2.5">
            <div class="fs-sm font-semibold text-[#e5e5e5]">字号预览</div>
            <div class="rounded-[10px] border border-[#24242a] bg-[#121215] p-4 space-y-2">
              <div class="flex items-center gap-2">
                <span class="w-2 h-2 rounded-full bg-[#4ec9b0]" />
                <span class="px-1.5 py-0.5 rounded-[2px] bg-[#4ec9b0]/15 text-[#4ec9b0] fs-xs font-medium">后端</span>
                <span class="fs-base font-medium text-white">order-service-prod</span>
                <span class="fs-xs font-mono text-[#7a7a85]">192.168.10.21 · Up 14d</span>
              </div>
              <div class="font-mono fs-sm text-[#9cdcfe] bg-[#0c0c0e] border border-[#222228] rounded-[6px] px-3 py-2">
                /data/app/order-service/app.jar → /app/app.jar (RW)
              </div>
            </div>
          </div>
        </template>

        <!-- SECTION: GENERAL & OPS -->
        <template v-else-if="activeSection === 'general'">
          <div class="space-y-2.5">
            <div class="fs-sm font-semibold text-[#e5e5e5]">安全防护</div>
            <div class="rounded-[10px] border border-[#24242a] bg-[#121215] divide-y divide-[#1f1f24]">
              <div class="px-4 py-3.5 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-base font-medium text-white">危险操作二次确认</div>
                  <div class="fs-xs text-[#80808a] mt-0.5">执行重启、停止、解绑或删除服务器/项目前弹出确认框，防止误点</div>
                </div>
                <div class="inline-flex p-0.5 rounded-full bg-[#1a1a1f] border border-[#2e2e36] shrink-0">
                  <button
                    class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                    :class="confirmDangerousActions ? 'bg-[#2d2d36] text-white font-medium' : 'text-[#80808a]'"
                    @click="emit('update:confirmDangerousActions', true)"
                  >
                    开启
                  </button>
                  <button
                    class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                    :class="!confirmDangerousActions ? 'bg-[#2d2d36] text-white font-medium' : 'text-[#80808a]'"
                    @click="emit('update:confirmDangerousActions', false)"
                  >
                    关闭
                  </button>
                </div>
              </div>
            </div>
          </div>

          <div class="space-y-2.5">
            <div class="fs-sm font-semibold text-[#e5e5e5]">发版与日志</div>
            <div class="rounded-[10px] border border-[#24242a] bg-[#121215] divide-y divide-[#1f1f24]">
              <div class="px-4 py-3.5 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-base font-medium text-white">上传前自动备份旧文件</div>
                  <div class="fs-xs text-[#80808a] mt-0.5">拖拽上传同名文件或目录时自动重命名为 .bak.时间戳</div>
                </div>
                <div class="inline-flex p-0.5 rounded-full bg-[#1a1a1f] border border-[#2e2e36] shrink-0">
                  <button
                    class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                    :class="defaultBackup ? 'bg-[#2d2d36] text-white font-medium' : 'text-[#80808a]'"
                    @click="emit('update:defaultBackup', true)"
                  >
                    开启
                  </button>
                  <button
                    class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                    :class="!defaultBackup ? 'bg-[#2d2d36] text-white font-medium' : 'text-[#80808a]'"
                    @click="emit('update:defaultBackup', false)"
                  >
                    关闭
                  </button>
                </div>
              </div>

              <div class="px-4 py-3.5 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-base font-medium text-white">上传完成后自动重启容器</div>
                  <div class="fs-xs text-[#80808a] mt-0.5">关闭时仅在底部传输栏提供手动一键重启按钮</div>
                </div>
                <div class="inline-flex p-0.5 rounded-full bg-[#1a1a1f] border border-[#2e2e36] shrink-0">
                  <button
                    class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                    :class="autoRestartAfterUpload ? 'bg-[#2d2d36] text-white font-medium' : 'text-[#80808a]'"
                    @click="emit('update:autoRestartAfterUpload', true)"
                  >
                    开启
                  </button>
                  <button
                    class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                    :class="!autoRestartAfterUpload ? 'bg-[#2d2d36] text-white font-medium' : 'text-[#80808a]'"
                    @click="emit('update:autoRestartAfterUpload', false)"
                  >
                    关闭
                  </button>
                </div>
              </div>

              <div class="px-4 py-3.5 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-base font-medium text-white">实时日志初始行数 (--tail)</div>
                  <div class="fs-xs text-[#80808a] mt-0.5">打开容器实时日志时首次拉取的历史行数</div>
                </div>
                <select
                  :value="defaultLogTail"
                  class="h-[32px] min-w-[100px] px-3 rounded-full bg-[#1c1c22] border border-[#303038] text-[#e5e5e5] fs-sm font-mono outline-none focus:border-[#2f71e3] cursor-pointer"
                  @change="emit('update:defaultLogTail', Number(($event.target as HTMLSelectElement).value))"
                >
                  <option v-for="n in TAIL_OPTIONS" :key="n" :value="n">{{ n }} 行</option>
                </select>
              </div>
            </div>
          </div>
        </template>

        <!-- SECTION: LAN TEAM SYNC -->
        <template v-else-if="activeSection === 'lansync'">
          <!-- Zero-Credential Privacy Notice -->
          <div class="px-4 py-3 rounded-[10px] border border-[#4ec9b0]/30 bg-[#4ec9b0]/10 flex items-start gap-2.5">
            <ShieldCheck :size="16" class="text-[#4ec9b0] shrink-0 mt-0.5" />
            <div class="fs-xs text-[#c7f2e8] leading-relaxed">
              <strong>隐私安全保证：</strong>局域网协作同步<strong>绝不传输</strong>任何 SSH 密码、私钥、用户名或本地文件路径，仅共享「主机 IP + 容器备注 + 项目分组结构 + 配置书签路径」，且拉取后必须经过 Git 式对比确认才会写入本地。
            </div>
          </div>

          <!-- Local Sharing Service Card -->
          <div class="space-y-2.5">
            <div class="fs-sm font-semibold text-[#e5e5e5]">本机共享服务</div>
            <div class="rounded-[10px] border border-[#24242a] bg-[#121215] divide-y divide-[#1f1f24]">
              <div class="px-4 py-3.5 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-base font-medium text-white">开启局域网共享与自动发现</div>
                  <div class="fs-xs text-[#80808a] mt-0.5">开启后局域网同事可自动发现你并拉取你的备注与项目分组</div>
                </div>
                <div class="inline-flex p-0.5 rounded-full bg-[#1a1a1f] border border-[#2e2e36] shrink-0">
                  <button
                    class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                    :class="lanStatus?.running ? 'bg-[#2f71e3] text-white font-medium' : 'text-[#80808a]'"
                    @click="applyLanConfig(true)"
                  >
                    开启
                  </button>
                  <button
                    class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                    :class="!lanStatus?.running ? 'bg-[#2d2d36] text-white font-medium' : 'text-[#80808a]'"
                    @click="applyLanConfig(false)"
                  >
                    关闭
                  </button>
                </div>
              </div>

              <div class="px-4 py-3 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-sm font-medium text-white">我的显示昵称 / 端口</div>
                  <div class="fs-xs text-[#80808a]">方便同事识别备注来源（如：张三）</div>
                </div>
                <div class="flex items-center gap-2 shrink-0">
                  <input
                    v-model="lanPeerName"
                    class="h-[30px] w-[140px] px-3 rounded-full bg-[#1c1c22] border border-[#303038] text-white fs-sm outline-none focus:border-[#2f71e3]"
                    placeholder="你的名字"
                  />
                  <input
                    v-model.number="lanPort"
                    type="number"
                    class="h-[30px] w-[82px] px-2.5 rounded-full bg-[#1c1c22] border border-[#303038] text-white fs-sm font-mono outline-none focus:border-[#2f71e3]"
                  />
                </div>
              </div>

              <div class="px-4 py-3 flex items-center justify-between gap-4">
                <div>
                  <div class="fs-sm font-medium text-white">团队访问口令 (可选)</div>
                  <div class="fs-xs text-[#80808a]">设置后只有填相同口令的同事才能互相拉取</div>
                </div>
                <div class="flex items-center gap-2 shrink-0">
                  <input
                    v-model="lanToken"
                    type="password"
                    class="h-[30px] w-[160px] px-3 rounded-full bg-[#1c1c22] border border-[#303038] text-white fs-sm font-mono outline-none focus:border-[#2f71e3]"
                    placeholder="留空则不校验"
                  />
                  <button
                    v-if="lanStatus?.running"
                    class="h-[30px] px-3 rounded-full bg-[#24242d] hover:bg-[#30303c] border border-[#363642] text-white fs-xs"
                    @click="applyLanConfig(true)"
                  >
                    应用
                  </button>
                </div>
              </div>

              <div
                v-if="lanStatus?.running && lanStatus.localIps?.length"
                class="px-4 py-2.5 flex items-center justify-between gap-2 flex-wrap bg-[#0f1318]"
              >
                <span class="fs-xs text-[#80808a]">本机局域网同步地址：</span>
                <div class="flex items-center gap-1.5 flex-wrap">
                  <button
                    v-for="ip in lanStatus.localIps"
                    :key="ip"
                    class="inline-flex items-center gap-1 px-2.5 py-0.5 rounded-full bg-[#1a2433] hover:bg-[#233349] border border-[#2c425f] text-[#93c5fd] font-mono fs-xs"
                    title="点击复制发给同事"
                    @click="copyLanAddr(ip, lanStatus.port)"
                  >
                    <span>{{ ip }}:{{ lanStatus.port }}</span>
                    <Copy :size="10" />
                  </button>
                </div>
              </div>
            </div>
          </div>

          <!-- Pull from Colleague Card -->
          <div class="space-y-2.5">
            <div class="flex items-center justify-between">
              <span class="fs-sm font-semibold text-[#e5e5e5]">从局域网同事拉取并对比</span>
              <button
                class="ide-icon-btn sm"
                title="刷新局域网在线同事"
                @click="refreshLanStatusAndPeers"
              >
                <RefreshCw :size="13" />
              </button>
            </div>

            <div class="rounded-[10px] border border-[#24242a] bg-[#121215] divide-y divide-[#1f1f24]">
              <!-- Manual IP input -->
              <div class="px-4 py-3 flex items-center justify-between gap-2">
                <input
                  v-model="manualPeerAddr"
                  class="flex-1 h-[32px] px-3.5 rounded-full bg-[#1c1c22] border border-[#303038] focus:border-[#2f71e3] text-white fs-sm font-mono outline-none"
                  placeholder="输入同事地址，如 192.168.1.55:19876"
                  @keyup.enter="pullPeerForDiff(manualPeerAddr)"
                />
                <button
                  class="h-[32px] px-4 rounded-full bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-sm font-medium flex items-center gap-1.5 disabled:opacity-40 shrink-0"
                  :disabled="lanBusy"
                  @click="pullPeerForDiff(manualPeerAddr)"
                >
                  <GitMerge :size="14" />
                  <span>{{ lanBusy ? '拉取中...' : '拉取并对比' }}</span>
                </button>
              </div>

              <!-- Auto-discovered peers -->
              <div v-if="lanPeers.length === 0" class="px-4 py-4 text-center fs-xs text-[#70707a]">
                暂未自动发现局域网内其他开启共享的同事（也可直接在上方输入同事 IP:端口）
              </div>
              <div
                v-for="peer in lanPeers"
                :key="`${peer.ip}:${peer.port}`"
                class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-[#17171c]"
              >
                <div class="flex items-center gap-2.5 min-w-0">
                  <span class="w-2 h-2 rounded-full bg-[#4ec9b0] shrink-0" />
                  <span class="fs-base font-medium text-white truncate">{{ peer.peerName }}</span>
                  <span class="font-mono fs-xs text-[#80808a]">{{ peer.ip }}:{{ peer.port }}</span>
                </div>
                <button
                  class="h-[28px] px-3 rounded-full bg-[#1e2a3a] hover:bg-[#2f71e3] border border-[#2f4563] text-white fs-xs flex items-center gap-1.5 transition-colors shrink-0"
                  :disabled="lanBusy"
                  @click="pullPeerForDiff(`${peer.ip}:${peer.port}`)"
                >
                  <GitMerge :size="12" />
                  <span>拉取对比</span>
                </button>
              </div>
            </div>
          </div>

          <div
            v-if="lanMsg"
            class="px-4 py-2.5 rounded-[8px] fs-sm font-mono break-all border"
            :class="
              lanMsg.ok
                ? 'bg-[#4ec9b0]/10 border-[#4ec9b0]/30 text-[#4ec9b0]'
                : 'bg-[#f48771]/10 border-[#f48771]/30 text-[#f48771]'
            "
          >
            {{ lanMsg.text }}
          </div>
        </template>

        <!-- SECTION: ENCRYPTED BACKUP -->
        <template v-else-if="activeSection === 'backup'">
          <div class="rounded-[10px] border border-[#24242a] bg-[#121215] divide-y divide-[#1f1f24]">
            <div class="px-4 py-3.5 flex items-center justify-between gap-4">
              <div>
                <div class="fs-base font-medium text-white">加密 / 解密口令</div>
                <div class="fs-xs text-[#80808a] mt-0.5">采用 scrypt + AES-256-GCM 加密 SSH 密码与全部配置，支持跨机导入</div>
              </div>
              <div class="relative flex items-center w-[240px] shrink-0">
                <input
                  v-model="passphrase"
                  :type="showPass ? 'text' : 'password'"
                  class="w-full h-[32px] pl-3 pr-8 rounded-full bg-[#1c1c22] border border-[#303038] focus:border-[#2f71e3] text-white fs-sm font-mono outline-none"
                  placeholder="输入备份口令..."
                />
                <button
                  class="absolute right-2 ide-icon-btn sm"
                  :title="showPass ? '隐藏口令' : '显示口令'"
                  @click="showPass = !showPass"
                >
                  <component :is="showPass ? EyeOff : Eye" :size="13" />
                </button>
              </div>
            </div>

            <div class="px-4 py-3.5 flex items-center justify-between gap-4">
              <div>
                <div class="fs-base font-medium text-white">导入策略</div>
                <div class="fs-xs text-[#80808a] mt-0.5">合并模式按主机自动去重保留现有数据；覆盖模式先清空再还原</div>
              </div>
              <div class="inline-flex p-0.5 rounded-full bg-[#1a1a1f] border border-[#2e2e36] shrink-0">
                <button
                  class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                  :class="!replaceExisting ? 'bg-[#2d2d36] text-white font-medium' : 'text-[#80808a]'"
                  @click="replaceExisting = false"
                >
                  合并导入
                </button>
                <button
                  class="px-3 h-[26px] rounded-full fs-xs transition-colors"
                  :class="replaceExisting ? 'bg-[#c93c37]/80 text-white font-medium' : 'text-[#80808a]'"
                  @click="replaceExisting = true"
                >
                  覆盖导入
                </button>
              </div>
            </div>

            <div class="px-4 py-4 flex items-center justify-between gap-3">
              <div class="fs-xs text-[#80808a]">生成或导入标准 <code class="font-mono text-[#9cdcfe]">.json</code> 加密备份文件</div>
              <div class="flex items-center gap-2 shrink-0">
                <button
                  class="h-[32px] px-4 rounded-full bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-sm font-medium flex items-center gap-1.5 disabled:opacity-40 transition-colors"
                  :disabled="busy"
                  @click="handleExport"
                >
                  <Download :size="14" />
                  <span>导出加密 JSON</span>
                </button>
                <button
                  class="h-[32px] px-4 rounded-full bg-[#1f1f26] hover:bg-[#2a2a33] border border-[#34343f] text-white fs-sm font-medium flex items-center gap-1.5 disabled:opacity-40 transition-colors"
                  :disabled="busy"
                  @click="handleImport"
                >
                  <Upload :size="14" />
                  <span>导入加密 JSON</span>
                </button>
              </div>
            </div>
          </div>

          <div
            v-if="feedback"
            class="px-4 py-2.5 rounded-[8px] fs-sm font-mono break-all border"
            :class="
              feedback.ok
                ? 'bg-[#4ec9b0]/10 border-[#4ec9b0]/30 text-[#4ec9b0]'
                : 'bg-[#f48771]/10 border-[#f48771]/30 text-[#f48771]'
            "
          >
            {{ feedback.text }}
          </div>
        </template>

        <!-- SECTION: SHORTCUTS & SECURITY -->
        <template v-else-if="activeSection === 'shortcuts'">
          <div class="rounded-[10px] border border-[#24242a] bg-[#121215] divide-y divide-[#1f1f24]">
            <div class="px-4 py-3 flex items-center justify-between">
              <span class="fs-sm text-[#e5e5e5]">切换底部面板（日志 / 终端 / 传输）</span>
              <kbd class="px-2 py-0.5 rounded bg-[#1d1d24] border border-[#30303a] font-mono fs-xs text-[#cccccc]">Ctrl + `</kbd>
            </div>
            <div class="px-4 py-3 flex items-center justify-between">
              <span class="fs-sm text-[#e5e5e5]">保存远程配置文件（CodeMirror 编辑器内）</span>
              <kbd class="px-2 py-0.5 rounded bg-[#1d1d24] border border-[#30303a] font-mono fs-xs text-[#cccccc]">Ctrl + S</kbd>
            </div>
            <div class="px-4 py-3.5">
              <div class="fs-sm font-medium text-white">本地数据安全</div>
              <div class="fs-xs text-[#80808a] mt-1 leading-relaxed">
                所有 SSH 密码与私钥均采用本地独立主密钥 + AES-256-GCM 加密后存储于本地 SQLite 数据库；远程容器通信完全基于直连 SSH/SFTP，无任何第三方中转服务或 Agent。
              </div>
            </div>
          </div>
        </template>

        <!-- SECTION: ABOUT & AUTO UPDATE -->
        <template v-else>
          <div class="rounded-[10px] border border-[#24242a] bg-[#121215] divide-y divide-[#1f1f24]">
            <!-- Brand & Version -->
            <div class="px-5 py-4 flex items-center justify-between gap-4 flex-wrap">
              <div>
                <div class="flex items-center gap-2.5">
                  <span class="text-[20px] font-bold text-white tracking-tight">LManger</span>
                  <span class="px-2 py-0.5 rounded-full bg-[#2f71e3]/20 text-[#4fc1ff] font-mono fs-xs font-semibold">
                    {{ appVersion }}
                  </span>
                </div>
                <div class="fs-xs text-[#80808a] mt-1">
                  无 Agent、以项目为中心的多机 Docker 桌面运维客户端 · Wails v2 + Go + Vue 3
                </div>
              </div>

              <button
                class="h-[34px] px-4 rounded-full bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-sm font-medium flex items-center gap-1.5 disabled:opacity-40 shrink-0"
                :disabled="checkingUpdate || updating"
                @click="handleCheckUpdate"
              >
                <RefreshCw :size="14" :class="{ 'animate-spin': checkingUpdate }" />
                <span>{{ checkingUpdate ? t('settings.checking') : t('settings.checkUpdate') }}</span>
              </button>
            </div>

            <!-- Update Check Result -->
            <div v-if="updateErr" class="px-5 py-3 fs-xs font-mono text-[#f48771]">
              {{ updateErr }}
            </div>

            <div v-if="updateInfo" class="px-5 py-4 space-y-3">
              <div v-if="!updateInfo.hasUpdate" class="flex items-center gap-2 text-[#4ec9b0] fs-sm font-medium">
                <CheckCircle2 :size="16" />
                <span>{{ t('settings.upToDate') }} ({{ updateInfo.currentVersion }})</span>
              </div>

              <template v-else>
                <div class="flex items-center justify-between gap-3 flex-wrap">
                  <div class="flex items-center gap-2">
                    <ArrowUpCircle :size="17" class="text-[#4fc1ff]" />
                    <span class="fs-base font-semibold text-white">
                      {{ t('settings.newVersion') }} {{ updateInfo.latestVersion }}
                    </span>
                    <span v-if="updateInfo.assetSize" class="fs-xs font-mono text-[#80808a]">
                      ({{ formatMB(updateInfo.assetSize) }})
                    </span>
                  </div>

                  <div class="flex items-center gap-2">
                    <button
                      class="h-[32px] px-4 rounded-full bg-[#2a7b5f] hover:bg-[#339372] text-white fs-xs font-medium flex items-center gap-1.5 disabled:opacity-40"
                      :disabled="updating"
                      @click="handleDownloadAndApply"
                    >
                      <Download :size="13" />
                      <span>{{ updating ? t('settings.updating') : t('settings.updateNow') }}</span>
                    </button>
                    <button
                      class="h-[32px] px-3 rounded-full bg-[#1f1f26] hover:bg-[#2a2a33] border border-[#34343f] fs-xs flex items-center gap-1"
                      @click="api.openBrowserURL(updateInfo.releaseUrl)"
                    >
                      <ExternalLink :size="12" />
                      <span>Releases</span>
                    </button>
                  </div>
                </div>

                <!-- Download Progress Bar -->
                <div v-if="updating && updateProg" class="space-y-1">
                  <div class="h-[6px] rounded-full bg-[#26262e] overflow-hidden">
                    <div
                      class="h-full bg-[#2f71e3] transition-all"
                      :style="{ width: `${Math.min(100, updateProg.percent).toFixed(1)}%` }"
                    />
                  </div>
                  <div class="flex items-center justify-between fs-xs font-mono text-[#80808a]">
                    <span>
                      {{ updateProg.status === 'applying' ? '下载完成，正在自动替换并重启 LManger...' : '正在下载新版本...' }}
                    </span>
                    <span>
                      {{ formatMB(updateProg.downloaded) }} / {{ formatMB(updateProg.total) }} ({{ updateProg.percent.toFixed(0) }}%)
                    </span>
                  </div>
                </div>

                <!-- Release Notes -->
                <pre
                  v-if="updateInfo.releaseNotes"
                  class="m-0 p-3 rounded-[6px] bg-[#0c0c0e] border border-[#24242a] font-mono fs-xs text-[#cccccc] whitespace-pre-wrap max-h-[220px] overflow-y-auto"
                >{{ updateInfo.releaseNotes }}</pre>
              </template>
            </div>

            <!-- Open Source Links (GitHub only; Linux.do kept in README.md) -->
            <div class="px-5 py-3.5 flex items-center justify-between gap-3 flex-wrap">
              <span class="fs-xs text-[#80808a]">MIT License · Open Source</span>
              <div class="flex items-center gap-2">
                <button
                  class="h-[30px] px-3 rounded-full bg-[#1f1f26] hover:bg-[#2a2a33] border border-[#34343f] fs-xs flex items-center gap-1.5"
                  @click="api.openBrowserURL('https://github.com/fensu/LManger')"
                >
                  <ExternalLink :size="12" />
                  <span>{{ t('settings.githubRepo') }}</span>
                </button>
              </div>
            </div>
          </div>
        </template>
      </div>
    </main>

    <!-- Git-Style LAN Sync Diff & Merge Modal -->
    <LanSyncModal
      v-model:show="diffModalOpen"
      :diff="currentDiff"
      :applying="applyingMerge"
      @apply="handleApplyMerge"
    />
  </div>
</template>
