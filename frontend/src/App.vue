<script setup lang="ts">
import { computed, defineAsyncComponent, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { NConfigProvider, darkTheme } from 'naive-ui'
import MenuBar from './components/MenuBar.vue'
import ActivityBar from './components/ActivityBar.vue'
import PrimaryList from './components/PrimaryList.vue'
import ContainerList from './components/ContainerList.vue'
import SettingsView from './components/SettingsView.vue'
import ConfirmDialog from './components/ConfirmDialog.vue'
import ContainerWorkspace from './components/ContainerWorkspace.vue'
import HostRadarPane from './components/HostRadarPane.vue'
import ConfigEditorPane from './components/ConfigEditorPane.vue'
import RemoteFileBrowser from './components/RemoteFileBrowser.vue'
import BottomPanel from './components/BottomPanel.vue'
import StatusBar from './components/StatusBar.vue'
import Modals from './components/Modals.vue'

// Lazy-loaded plugin components (code-split by Vite to minimize initial memory & load time)
const RedisBrowserPane = defineAsyncComponent(() => import('./components/RedisBrowserPane.vue'))
const ESBrowserPane = defineAsyncComponent(() => import('./components/ESBrowserPane.vue'))
const PluginManagerModal = defineAsyncComponent(() => import('./components/PluginManagerModal.vue'))
const SnippetsDrawer = defineAsyncComponent(() => import('./components/SnippetsDrawer.vue'))
const DiskAnalyzerPane = defineAsyncComponent(() => import('./components/DiskAnalyzerPane.vue'))
import { api } from './api'
import type {
  ConfigBookmark,
  ContainerDetail,
  ContainerNote,
  ContainerStats,
  ContainerSummary,
  EditorFileState,
  HostRadar,
  LogTabItem,
  MountSyncMapping,
  Project,
  ProjectContainer,
  RemoteEntry,
  SelectedTarget,
  Server,
  ServerInput,
  ServerMetrics,
  TerminalTabItem,
  TransferProgress,
} from './types'

// --- Layout & Preferences ---
const activeView = ref<'servers' | 'projects' | 'settings'>('servers')
const lastNonSettingsView = ref<'servers' | 'projects'>('servers')
const col1Width = ref(235)
const col2Width = ref(290)
const editorWidth = ref(460)
const panelOpen = ref(false)
const panelHeight = ref(260)
const panelMaximized = ref(false)
const panelTab = ref<'logs' | 'terminal' | 'transfers'>('logs')

const defaultBackup = ref(true)
const defaultLogTail = ref(300)
const autoRestartAfterUpload = ref(false)
const confirmDangerousActions = ref(localStorage.getItem('lmanger.confirmDangerous') !== 'false')
const themeMode = ref<'dark' | 'light'>(
  localStorage.getItem('lmanger.themeMode') === 'light' ? 'light' : 'dark'
)
const fontSize = ref<number>(Number(localStorage.getItem('lmanger.fontSizeV2')) || 18)
const fontFamily = ref<string>(
  localStorage.getItem('lmanger.fontFamily') || '"Segoe UI", "Microsoft YaHei", system-ui, sans-serif'
)

function applyTheme(mode: 'dark' | 'light') {
  document.documentElement.dataset.theme = mode
  if (mode === 'dark') {
    document.documentElement.classList.add('dark')
  } else {
    document.documentElement.classList.remove('dark')
  }
  localStorage.setItem('lmanger.themeMode', mode)
}

function applyFontSize(sz: number) {
  const clamped = Math.min(24, Math.max(12, sz))
  document.documentElement.style.setProperty('--fs-base', `${clamped}px`)
  document.documentElement.style.setProperty('--fs-sm', `${Math.max(12, clamped - 2)}px`)
  document.documentElement.style.setProperty('--fs-xs', `${Math.max(12, clamped - 3)}px`)
  document.documentElement.style.setProperty('--fs-lg', `${clamped + 2}px`)
  localStorage.setItem('lmanger.fontSizeV2', String(clamped))
}

function applyFontFamily(ff: string) {
  document.documentElement.style.setProperty('--ide-font-family', ff)
  localStorage.setItem('lmanger.fontFamily', ff)
}

watch(themeMode, (m) => applyTheme(m), { immediate: true })
watch(fontSize, (sz) => applyFontSize(sz), { immediate: true })
watch(fontFamily, (ff) => applyFontFamily(ff), { immediate: true })
watch(confirmDangerousActions, (v) => localStorage.setItem('lmanger.confirmDangerous', String(v)))

function switchView(v: 'servers' | 'projects' | 'settings') {
  if (v !== 'settings') {
    lastNonSettingsView.value = v
  }
  activeView.value = v
}

// --- Confirm Dialog State ---
const confirmOpen = ref(false)
const confirmTitle = ref('')
const confirmMessage = ref('')
const confirmDetail = ref('')
const confirmBtnText = ref('确认执行')
const confirmDanger = ref(false)
let confirmAction: (() => void) | null = null

function requestConfirm(opts: {
  title: string
  message: string
  detail?: string
  confirmText?: string
  danger?: boolean
  forceConfirm?: boolean
  onConfirm: () => void
}) {
  if (!opts.forceConfirm && !confirmDangerousActions.value) {
    opts.onConfirm()
    return
  }
  confirmTitle.value = opts.title
  confirmMessage.value = opts.message
  confirmDetail.value = opts.detail || ''
  confirmBtnText.value = opts.confirmText || '确认执行'
  confirmDanger.value = Boolean(opts.danger)
  confirmAction = opts.onConfirm
  confirmOpen.value = true
}

function runConfirmedAction() {
  const fn = confirmAction
  confirmAction = null
  if (fn) fn()
}

// --- Core Data ---
const servers = ref<Server[]>([])
const projects = ref<Project[]>([])
const projectContainers = ref<ProjectContainer[]>([])
const serverContainers = ref<Record<number, ContainerSummary[]>>({})
const serverMetrics = ref<Record<number, ServerMetrics>>({})
const loadingServers = ref<Record<number, boolean>>({})

const activeServerId = ref<number | null>(null)
const activeProjectId = ref<number | null>(null)

// --- Host Radar (GPU + Top PID -> Docker), Redis & ES Browsers, Plugin & Snippets Modals ---
const hostRadars = ref<Record<number, HostRadar>>({})
const radarServerId = ref<number | null>(null)
const diskServerId = ref<number | null>(null)
const loadingRadar = ref(false)
const redisSession = ref<{
  serverId: number
  containerName: string
  hostPort: string
  containerIp: string
  initialPassword: string
} | null>(null)
const esSession = ref<{
  serverId: number
  containerName: string
  hostPort: string
  containerIp: string
} | null>(null)
const pluginModalOpen = ref(false)
const snippetsModalOpen = ref(false)
const appVersion = ref('v1.2.0')

// --- Selected Container ---
const selected = ref<SelectedTarget | null>(null)
const containerDetail = ref<ContainerDetail | null>(null)
const containerStats = ref<ContainerStats | null>(null)
const loadingStats = ref(false)
const containerNotes = ref<Record<string, ContainerNote>>({})
const mountMappings = ref<MountSyncMapping[]>([])
const loadingDetail = ref(false)
const actionBusy = ref(false)
const bookmarks = ref<ConfigBookmark[]>([])

// --- Editor & Remote File Browser ---
const editorFile = ref<EditorFileState | null>(null)
const savingEditor = ref(false)
const fileBrowser = ref<{ serverId: number; initialPath: string } | null>(null)
const fileBrowserRefreshToken = ref(0)

// --- Bottom Panel State ---
const logTabs = ref<LogTabItem[]>([])
const activeLogId = ref<string | null>(null)
const terminalTabs = ref<TerminalTabItem[]>([])
const activeTerminalId = ref<string | null>(null)
const transfers = ref<TransferProgress[]>([])
const transferContainerMap = new Map<string, string>()

// --- Modals ---
const serverModalOpen = ref(false)
const editingServer = ref<Server | null>(null)
const projectModalOpen = ref(false)
const editingProject = ref<Project | null>(null)
const bindModalOpen = ref(false)
const bindTargetProject = ref<Project | null>(null)
const bindPreselectServerId = ref<number | null>(null)
const bindPreselectContainerName = ref<string | null>(null)
const bookmarkModalOpen = ref(false)

// --- Status Message ---
const statusMessage = ref('')
let statusTimer: number | null = null
function notify(msg: string) {
  statusMessage.value = msg
  if (statusTimer) window.clearTimeout(statusTimer)
  statusTimer = window.setTimeout(() => {
    statusMessage.value = ''
  }, 4500)
}

const activeServer = computed(() => servers.value.find((s) => s.id === activeServerId.value) || null)
const activeProject = computed(() => projects.value.find((p) => p.id === activeProjectId.value) || null)
const radarServer = computed(() => servers.value.find((s) => s.id === radarServerId.value) || null)

const selectedServer = computed(() => {
  if (!selected.value) return null
  return servers.value.find((s) => s.id === selected.value!.serverId) || null
})

const selectedContainerGPUs = computed(() => {
  if (!selected.value) return []
  return hostRadars.value[selected.value.serverId]?.containerGpus?.[selected.value.containerName] || []
})

const selectedContainerNote = computed(() => {
  if (!selected.value) return null
  return containerNotes.value[`${selected.value.serverId}:${selected.value.containerName}`] || null
})

const onlineCount = computed(() => Object.values(serverMetrics.value).filter((m) => m.online).length)
const activeTransferCount = computed(() => transfers.value.filter((t) => t.status === 'uploading').length)

// --- Data Loading & Caching ---
async function loadBaseData() {
  try {
    const [srvs, projs, pcs, notes] = await Promise.all([
      api.listServers(),
      api.listProjects(),
      api.listProjectContainers(0),
      api.listContainerNotes(0),
    ])
    servers.value = srvs || []
    projects.value = projs || []
    projectContainers.value = pcs || []
    const noteMap: Record<string, ContainerNote> = {}
    for (const n of notes || []) {
      noteMap[`${n.serverId}:${n.containerName}`] = n
    }
    containerNotes.value = noteMap

    if (activeServerId.value === null && servers.value.length > 0) {
      activeServerId.value = servers.value[0].id
    }
    if (activeProjectId.value === null && projects.value.length > 0) {
      activeProjectId.value = projects.value[0].id
    }
  } catch (err: any) {
    notify(`加载数据失败: ${err}`)
  }
}

async function fetchServerContainers(serverId: number, forceRefresh = false) {
  if (!forceRefresh && serverContainers.value[serverId]) {
    return
  }
  loadingServers.value[serverId] = true
  try {
    const list = await api.listServerContainersCached(serverId, forceRefresh)
    serverContainers.value[serverId] = list || []
  } catch (err: any) {
    notify(`刷新服务器容器失败: ${err}`)
  } finally {
    loadingServers.value[serverId] = false
  }
}

async function fetchHostRadar(serverId: number, silent = false) {
  if (!silent) loadingRadar.value = true
  try {
    const r = await api.getHostRadar(serverId)
    if (r) hostRadars.value[serverId] = r
  } catch (err: any) {
    if (!silent) notify(`采集 GPU/进程雷达失败: ${err}`)
  } finally {
    if (!silent) loadingRadar.value = false
  }
}

function onSelectServer(serverId: number) {
  activeServerId.value = serverId
  fetchServerContainers(serverId, false)
}

function onSelectProject(projectId: number) {
  activeProjectId.value = projectId
}

function onOpenRadar(serverId: number) {
  redisSession.value = null
  activeServerId.value = serverId
  radarServerId.value = serverId
  fetchHostRadar(serverId, false)
}

function onOpenRedisBrowser() {
  if (!selected.value || !containerDetail.value) return
  radarServerId.value = null
  const p6379 = containerDetail.value.ports.find((p) => p.containerPort === '6379' && p.hostPort)
  const envPwd = containerDetail.value.env.find((e) =>
    /^(REDIS_PASSWORD|REDIS_PASS|REQUIREPASS)$/i.test(e.key)
  )
  redisSession.value = {
    serverId: selected.value.serverId,
    containerName: selected.value.containerName,
    hostPort: p6379?.hostPort || '',
    containerIp: containerDetail.value.ipAddress || '',
    initialPassword: envPwd?.value || '',
  }
}

function onJumpFromRadar(serverId: number, containerName: string) {
  radarServerId.value = null
  activeServerId.value = serverId
  onSelectContainer({ serverId, containerName })
}

async function refreshCurrentCol2() {
  if (activeView.value === 'servers' && activeServerId.value) {
    await fetchServerContainers(activeServerId.value, true)
    notify('已刷新当前服务器容器')
  } else if (activeView.value === 'projects' && activeProjectId.value) {
    const sids = Array.from(
      new Set(
        projectContainers.value
          .filter((pc) => pc.projectId === activeProjectId.value)
          .map((pc) => pc.serverId)
      )
    )
    await Promise.allSettled(sids.map((sid) => fetchServerContainers(sid, true)))
    notify('已刷新该项目关联容器状态')
  }
}

async function refreshAll() {
  notify('正在刷新服务器状态与容器列表...')
  await loadBaseData()
  api.probeAllServers().then((ms) => {
    for (const m of ms || []) {
      serverMetrics.value[m.serverId] = m
    }
  })
  await Promise.allSettled(servers.value.map((s) => fetchServerContainers(s.id, true)))
  if (selected.value) {
    await inspectSelected()
  }
  notify('刷新完成')
}

async function fetchSelectedStats() {
  if (!selected.value) return
  loadingStats.value = true
  try {
    containerStats.value = await api.getContainerStats(
      selected.value.serverId,
      selected.value.containerName
    )
  } catch {
    containerStats.value = null
  } finally {
    loadingStats.value = false
  }
}

async function inspectSelected() {
  if (!selected.value) return
  loadingDetail.value = true
  containerStats.value = null
  try {
    const [detail, mappings] = await Promise.all([
      api.inspectContainer(selected.value.serverId, selected.value.containerName),
      api.listMountMappings(selected.value.serverId, selected.value.containerName),
    ])
    containerDetail.value = detail
    mountMappings.value = mappings || []
    if (selected.value.projectContainerId) {
      bookmarks.value = (await api.listBookmarks(selected.value.projectContainerId)) || []
    } else {
      bookmarks.value = []
    }
    if (detail?.running) {
      fetchSelectedStats()
    }
  } catch (err: any) {
    containerDetail.value = null
    notify(`Inspect 失败: ${err}`)
  } finally {
    loadingDetail.value = false
  }
}

async function onSaveContainerNote(remark: string, tags: string) {
  if (!selected.value) return
  const note: ContainerNote = {
    serverId: selected.value.serverId,
    containerName: selected.value.containerName,
    remark,
    tags,
    updatedAt: new Date().toISOString(),
  }
  try {
    await api.saveContainerNote(note)
    containerNotes.value[`${note.serverId}:${note.containerName}`] = note
    notify('已保存容器备注')
  } catch (err: any) {
    notify(`保存备注失败: ${err}`)
  }
}

async function onSaveMountMapping(remotePath: string, localPath: string, autoBackup: boolean) {
  if (!selected.value) return
  try {
    await api.saveMountMapping({
      id: 0,
      serverId: selected.value.serverId,
      containerName: selected.value.containerName,
      remotePath,
      localPath,
      autoBackup,
    })
    mountMappings.value =
      (await api.listMountMappings(selected.value.serverId, selected.value.containerName)) || []
    notify('已记住本地映射路径，下次可一键同步')
  } catch (err: any) {
    notify(`绑定本地路径失败: ${err}`)
  }
}

async function onDeleteMountMapping(remotePath: string) {
  if (!selected.value) return
  try {
    await api.deleteMountMapping(selected.value.serverId, selected.value.containerName, remotePath)
    mountMappings.value =
      (await api.listMountMappings(selected.value.serverId, selected.value.containerName)) || []
    notify('已解除本地路径绑定')
  } catch (err: any) {
    notify(`解除绑定失败: ${err}`)
  }
}

function onSelectContainer(target: SelectedTarget) {
  radarServerId.value = null
  diskServerId.value = null
  redisSession.value = null
  esSession.value = null
  selected.value = target
  containerDetail.value = null
  inspectSelected()
}

const diskServer = computed(() =>
  diskServerId.value ? servers.value.find((s) => s.id === diskServerId.value) || null : null
)

function onOpenDiskAnalyzer(serverId: number) {
  radarServerId.value = null
  redisSession.value = null
  esSession.value = null
  diskServerId.value = serverId
}

function onOpenESBrowser() {
  if (!selected.value || !containerDetail.value) return
  radarServerId.value = null
  redisSession.value = null
  const p9200 = containerDetail.value.ports.find((p) => p.containerPort === '9200' && p.hostPort)
  esSession.value = {
    serverId: selected.value.serverId,
    containerName: selected.value.containerName,
    hostPort: p9200?.hostPort || containerDetail.value.ports.find((p) => p.hostPort)?.hostPort || '',
    containerIp: containerDetail.value.ipAddress || '',
  }
}

async function handleExportLogs(filename: string, content: string) {
  try {
    const saved = await api.exportLogsToFile(filename, content)
    if (saved) {
      notify(`日志已导出至 ${saved}`)
    }
  } catch (err: any) {
    notify(`导出日志失败: ${err}`)
  }
}

function sendSnippetToTerminal(cmd: string) {
  if (!activeTerminalId.value) {
    notify('请先打开一个 SSH 终端')
    return
  }
  panelOpen.value = true
  panelTab.value = 'terminal'
  // Write command WITHOUT trailing newline for safety (user reviews & presses Enter)
  api.terminalWrite(activeTerminalId.value, cmd)
  notify('命令已填入当前终端，请确认后按回车执行')
}

function handleMenuAction(name: string) {
  switch (name) {
    case 'new-server':
      editingServer.value = null
      serverModalOpen.value = true
      break
    case 'new-project':
      editingProject.value = null
      projectModalOpen.value = true
      break
    case 'lan-sync':
    case 'open-settings':
    case 'open-about':
      switchView('settings')
      break
    case 'quit':
      api.quitApp()
      break
    case 'refresh-all':
      refreshAll()
      break
    case 'copy-selected-container':
      if (selected.value) {
        api.copyText(selected.value.containerName)
        notify(`已复制容器名: ${selected.value.containerName}`)
      } else {
        notify('当前未选中任何容器')
      }
      break
    case 'view-servers':
      switchView('servers')
      break
    case 'view-projects':
      switchView('projects')
      break
    case 'toggle-panel':
      panelOpen.value = !panelOpen.value
      break
    case 'toggle-theme':
      themeMode.value = themeMode.value === 'dark' ? 'light' : 'dark'
      break
    case 'font-inc':
      fontSize.value = Math.min(24, fontSize.value + 1)
      break
    case 'font-dec':
      fontSize.value = Math.max(12, fontSize.value - 1)
      break
    case 'open-plugins':
      pluginModalOpen.value = true
      break
    case 'open-snippets':
      snippetsModalOpen.value = true
      break
    case 'open-multi-logs':
      panelOpen.value = true
      panelTab.value = 'logs'
      break
    case 'open-radar':
      if (activeServerId.value) {
        onOpenRadar(activeServerId.value)
      } else if (servers.value.length > 0) {
        onOpenRadar(servers.value[0].id)
      } else {
        notify('请先添加服务器')
      }
      break
    case 'open-disk':
      if (activeServerId.value) {
        onOpenDiskAnalyzer(activeServerId.value)
      } else if (servers.value.length > 0) {
        onOpenDiskAnalyzer(servers.value[0].id)
      } else {
        notify('请先添加服务器')
      }
      break
  }
}

// --- Server & Project Actions ---
async function onSaveServer(input: ServerInput) {
  try {
    const id = await api.saveServer(input)
    await loadBaseData()
    activeServerId.value = id
    notify(`已保存服务器 ${input.name}`)
    fetchServerContainers(id, true)
  } catch (err: any) {
    notify(`保存服务器失败: ${err}`)
  }
}

function onDeleteServer(srv: Server) {
  requestConfirm({
    title: '确认删除服务器',
    message: '删除服务器会同时移除本地保存的 SSH 凭据及该项目下的容器绑定（不会影响远程主机上的真实容器）。',
    detail: `${srv.name} (${srv.username}@${srv.host}:${srv.port})`,
    confirmText: '确认删除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      try {
        await api.deleteServer(srv.id)
        delete serverContainers.value[srv.id]
        delete serverMetrics.value[srv.id]
        delete hostRadars.value[srv.id]
        if (activeServerId.value === srv.id) activeServerId.value = null
        if (radarServerId.value === srv.id) radarServerId.value = null
        if (selected.value?.serverId === srv.id) {
          selected.value = null
          containerDetail.value = null
        }
        await loadBaseData()
        notify(`已删除服务器 ${srv.name}`)
      } catch (err: any) {
        notify(`删除失败: ${err}`)
      }
    },
  })
}

async function onSaveProject(p: Project) {
  try {
    const id = await api.saveProject(p)
    await loadBaseData()
    activeProjectId.value = id
    notify(`已保存项目 ${p.name}`)
  } catch (err: any) {
    notify(`保存项目失败: ${err}`)
  }
}

function onDeleteProject(p: Project) {
  requestConfirm({
    title: '确认删除项目分组',
    message: '删除项目分组仅移除本地分组记录，不会影响远程服务器上的实际容器。',
    detail: p.name,
    confirmText: '确认删除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      try {
        await api.deleteProject(p.id)
        if (activeProjectId.value === p.id) activeProjectId.value = null
        if (selected.value?.projectId === p.id) {
          selected.value = null
          containerDetail.value = null
        }
        await loadBaseData()
        notify(`已删除项目 ${p.name}`)
      } catch (err: any) {
        notify(`删除项目失败: ${err}`)
      }
    },
  })
}

function openBindModal(project: Project | null, serverId: number | null = null, containerName: string | null = null) {
  if (projects.value.length === 0) {
    notify('请先创建一个项目分组')
    projectModalOpen.value = true
    return
  }
  if (servers.value.length === 0) {
    notify('请先添加服务器')
    serverModalOpen.value = true
    return
  }
  bindTargetProject.value = project
  bindPreselectServerId.value = serverId
  bindPreselectContainerName.value = containerName
  bindModalOpen.value = true
}

async function onBindContainers(projectId: number, serverId: number, items: { name: string; roleTag: string }[]) {
  try {
    for (const it of items) {
      await api.addProjectContainer({
        id: 0,
        projectId,
        serverId,
        containerNameOrId: it.name,
        roleTag: it.roleTag,
        remark: '',
      })
    }
    await loadBaseData()
    notify(`已绑定 ${items.length} 个容器`)
  } catch (err: any) {
    notify(`绑定失败: ${err}`)
  }
}

function onBatchRestartBackend(project: Project) {
  requestConfirm({
    title: '确认批量重启后端容器',
    message: `即将重启项目 "${project.name}" 中所有标记为「后端」的跨机容器，可能短暂中断线上服务。`,
    detail: `项目：${project.name}`,
    confirmText: '确认批量重启',
    danger: true,
    onConfirm: async () => {
      notify(`正在批量重启 ${project.name} 的后端容器...`)
      try {
        const res = await api.batchControlProject(project.id, 'backend', 'restart')
        const ok = res.filter((r) => r.success).length
        const fail = res.length - ok
        if (res.length === 0) {
          notify(`项目 "${project.name}" 中未标记任何「后端」容器`)
        } else {
          notify(`批量重启完成: 成功 ${ok}，失败 ${fail}`)
          refreshAll()
        }
      } catch (err: any) {
        notify(`批量重启失败: ${err}`)
      }
    },
  })
}

function removeProjectContainerItem(pcId: number, cname: string) {
  requestConfirm({
    title: '确认从项目移除容器',
    message: '移除仅将该容器从当前项目分组删除，不会停止或删除远程服务器上的真实容器。',
    detail: cname,
    confirmText: '确认移除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      try {
        await api.removeProjectContainer(pcId)
        if (selected.value?.projectContainerId === pcId) {
          selected.value = null
          containerDetail.value = null
        }
        await loadBaseData()
        notify(`已从项目移除 ${cname}`)
      } catch (err: any) {
        notify(`移除失败: ${err}`)
      }
    },
  })
}

function onUnbindSelected() {
  if (!selected.value?.projectContainerId) return
  removeProjectContainerItem(selected.value.projectContainerId, selected.value.containerName)
}

async function onChangeRole(role: string) {
  if (!selected.value?.projectContainerId) return
  try {
    await api.updateProjectContainer({
      id: selected.value.projectContainerId,
      projectId: selected.value.projectId || 0,
      serverId: selected.value.serverId,
      containerNameOrId: selected.value.containerName,
      roleTag: role,
      remark: selected.value.remark || '',
    })
    selected.value = { ...selected.value, roleTag: role }
    await loadBaseData()
  } catch (err: any) {
    notify(`更新角色失败: ${err}`)
  }
}

// --- Docker Control ---
async function executeControlContainer(serverId: number, containerName: string, action: 'start' | 'stop' | 'restart') {
  actionBusy.value = true
  notify(`正在执行 docker ${action} ${containerName}...`)
  try {
    await api.controlContainer(serverId, containerName, action)
    notify(`${containerName} ${action} 成功`)
    await fetchServerContainers(serverId, true)
    if (selected.value?.serverId === serverId && selected.value?.containerName === containerName) {
      await inspectSelected()
    }
  } catch (err: any) {
    notify(`${action} 失败: ${err}`)
  } finally {
    actionBusy.value = false
  }
}

function controlContainer(serverId: number, containerName: string, action: 'start' | 'stop' | 'restart') {
  if (action === 'start') {
    executeControlContainer(serverId, containerName, action)
    return
  }
  const srv = servers.value.find((s) => s.id === serverId)
  const isStop = action === 'stop'
  requestConfirm({
    title: isStop ? '确认停止容器' : '确认重启容器',
    message: isStop
      ? '停止容器将立即终止该服务进程，请确认没有误操作。'
      : '重启容器会导致该服务短暂中断，请确认是否继续。',
    detail: `${containerName}${srv ? `  @  ${srv.name} (${srv.host})` : ''}`,
    confirmText: isStop ? '确认停止' : '确认重启',
    danger: isStop,
    onConfirm: () => executeControlContainer(serverId, containerName, action),
  })
}

// --- Logs (with RFC3339 timestamp parsing & 5,000-line ring buffer) ---
const LOG_PALETTE = ['#4fc1ff', '#4ec9b0', '#dcdcaa', '#c586c0', '#f48771', '#ce9178', '#9cdcfe']

function parseDockerLogLine(raw: string): { tsMs: number; timeStr: string; text: string; raw: string } {
  // Docker -t prefixes lines with RFC3339Nano: "2026-12-03T11:42:35.123456789Z actual message"
  const spIdx = raw.indexOf(' ')
  if (spIdx >= 20 && spIdx <= 35 && raw[4] === '-' && raw[7] === '-' && raw[10] === 'T') {
    const tsPart = raw.slice(0, spIdx)
    const parsed = Date.parse(tsPart)
    if (!Number.isNaN(parsed)) {
      const d = new Date(parsed)
      const hh = String(d.getHours()).padStart(2, '0')
      const mm = String(d.getMinutes()).padStart(2, '0')
      const ss = String(d.getSeconds()).padStart(2, '0')
      const ms = String(d.getMilliseconds()).padStart(3, '0')
      return {
        tsMs: parsed,
        timeStr: `${hh}:${mm}:${ss}.${ms}`,
        text: raw.slice(spIdx + 1),
        raw,
      }
    }
  }
  const now = Date.now()
  return { tsMs: now, timeStr: '', text: raw, raw }
}

async function openLogStream(serverId: number, containerName: string) {
  panelOpen.value = true
  panelTab.value = 'logs'
  const existing = logTabs.value.find(
    (t) => t.serverId === serverId && t.containerName === containerName && t.active
  )
  if (existing) {
    activeLogId.value = existing.id
    return
  }

  try {
    const streamId = await api.startLogStream(serverId, containerName, defaultLogTail.value)
    const srv = servers.value.find((s) => s.id === serverId)
    const color = LOG_PALETTE[logTabs.value.length % LOG_PALETTE.length]
    const tab: LogTabItem = {
      id: streamId,
      serverId,
      serverName: srv?.name || srv?.host || `Server#${serverId}`,
      containerName,
      title: containerName,
      color,
      lines: [],
      entries: [],
      active: true,
    }
    logTabs.value.push(tab)
    activeLogId.value = streamId

    api.onEvent(`docker:log:${streamId}`, (line: string) => {
      const target = logTabs.value.find((t) => t.id === streamId)
      if (!target) return
      const entry = parseDockerLogLine(line)
      target.lines.push(line)
      target.entries.push(entry)
      if (target.entries.length > 5000) {
        const drop = target.entries.length - 4000
        target.entries.splice(0, drop)
        target.lines.splice(0, drop)
      }
    })
    api.onEvent(`docker:log-exit:${streamId}`, (errMsg: string) => {
      const target = logTabs.value.find((t) => t.id === streamId)
      if (target) {
        target.active = false
        if (errMsg) {
          const msg = `[stream ended: ${errMsg}]`
          target.lines.push(msg)
          target.entries.push({ tsMs: Date.now(), timeStr: '', text: msg, raw: msg })
        }
      }
    })
  } catch (err: any) {
    notify(`拉取日志失败: ${err}`)
  }
}

function stopLogStream(streamId: string) {
  api.stopLogStream(streamId)
  const target = logTabs.value.find((t) => t.id === streamId)
  if (target) target.active = false
}

function closeLogTab(streamId: string) {
  api.stopLogStream(streamId)
  api.offEvent(`docker:log:${streamId}`)
  api.offEvent(`docker:log-exit:${streamId}`)
  logTabs.value = logTabs.value.filter((t) => t.id !== streamId)
  if (activeLogId.value === streamId) {
    activeLogId.value = logTabs.value[logTabs.value.length - 1]?.id || null
  }
}

function clearLogTab(streamId: string) {
  const target = logTabs.value.find((t) => t.id === streamId)
  if (target) {
    target.lines = []
    target.entries = []
  }
}

// --- Terminal ---
async function openTerminal(serverId: number, containerName: string) {
  panelOpen.value = true
  panelTab.value = 'terminal'
  try {
    const sessionId = await api.startTerminal(serverId, containerName, 110, 26)
    const srv = servers.value.find((s) => s.id === serverId)
    terminalTabs.value.push({
      id: sessionId,
      serverId,
      containerName,
      title: containerName || `${srv?.name || 'Host'} (SSH)`,
      exited: false,
    })
    activeTerminalId.value = sessionId
  } catch (err: any) {
    notify(`打开终端失败: ${err}`)
  }
}

async function openHostPathTerminal(serverId: number, remotePath: string) {
  panelOpen.value = true
  panelTab.value = 'terminal'
  try {
    const sessionId = await api.startHostTerminalAtPath(serverId, remotePath, 110, 26)
    const parts = remotePath.split('/').filter(Boolean)
    const shortName = parts[parts.length - 1] || remotePath
    terminalTabs.value.push({
      id: sessionId,
      serverId,
      containerName: '',
      title: `SSH: ${shortName}`,
      exited: false,
    })
    activeTerminalId.value = sessionId
  } catch (err: any) {
    notify(`SSH 进入目录失败: ${err}`)
  }
}

function closeTerminalTab(sessionId: string) {
  api.terminalClose(sessionId)
  terminalTabs.value = terminalTabs.value.filter((t) => t.id !== sessionId)
  if (activeTerminalId.value === sessionId) {
    activeTerminalId.value = terminalTabs.value[terminalTabs.value.length - 1]?.id || null
  }
}

function onTerminalExited(sessionId: string) {
  const t = terminalTabs.value.find((item) => item.id === sessionId)
  if (t) t.exited = true
}

async function openExternalTerminal() {
  if (!selected.value) return
  try {
    await api.openExternalTerminal(selected.value.serverId, selected.value.containerName)
  } catch (err: any) {
    notify(`唤起外部终端失败: ${err}`)
  }
}

// --- SFTP Upload (with accurate target path preview & confirmation) ---
function baseNameOf(p: string): string {
  const parts = p.replace(/\\/g, '/').replace(/\/+$/, '').split('/')
  return parts[parts.length - 1] || p
}

function isLikelyRemoteFile(remotePath: string): boolean {
  const base = baseNameOf(remotePath)
  return /\.(jar|war|yaml|yml|json|conf|cfg|ini|env|properties|xml|toml|sh|py|js|ts|txt|crt|key|pem)$/i.test(base)
}

function onUploadPaths(remoteDir: string, localPaths: string[], backup: boolean) {
  if (!selected.value || localPaths.length === 0) return
  const serverId = selected.value.serverId
  const containerName = selected.value.containerName
  const srv = servers.value.find((s) => s.id === serverId)
  const hostPrefix = srv ? `${srv.host}:` : ''

  const cleanRemote = remoteDir.replace(/\/+$/, '') || '/'
  const remoteBase = baseNameOf(cleanRemote)
  const firstLocalBase = baseNameOf(localPaths[0])

  const remoteIsSingleFile = isLikelyRemoteFile(cleanRemote)
  const sameNameDir = !remoteIsSingleFile && localPaths.length === 1 && firstLocalBase === remoteBase

  let title = '确认上传到远程目录'
  let message = ''
  let effectiveTarget = cleanRemote

  if (remoteIsSingleFile) {
    title = '确认覆盖远程单文件'
    effectiveTarget = cleanRemote
    message = backup
      ? `将覆盖远端文件「${remoteBase}」，上传前会自动复制备份为 ${remoteBase}.bak.日期时间。`
      : `未开启自动备份，将直接覆盖远端文件「${remoteBase}」，请确认无误！`
  } else if (sameNameDir) {
    title = '确认同步覆盖同名目录'
    effectiveTarget = cleanRemote
    message = backup
      ? `本地与远端目录同名（「${remoteBase}」），上传前将先备份旧目录为 ${remoteBase}.bak.日期时间，再写入新文件。`
      : `未开启自动备份，将直接覆盖目录「${remoteBase}」内同名文件。`
  } else {
    title = '确认上传到远程目录'
    effectiveTarget =
      localPaths.length === 1
        ? `${cleanRemote === '/' ? '' : cleanRemote}/${firstLocalBase}`
        : `${cleanRemote === '/' ? '' : cleanRemote}/ (${localPaths.length} 项)`
    message = backup
      ? `将上传到「${remoteBase}」目录下；若该目录内已存在同名「${firstLocalBase}」，上传前会自动备份为 ${firstLocalBase}.bak.日期时间（不会影响同级其他文件）。`
      : `将上传到「${remoteBase}」目录下，若存在同名「${firstLocalBase}」将直接覆盖（不会影响同级其他文件）。`
  }

  requestConfirm({
    title,
    message,
    detail: `本地来源: ${localPaths.join(', ')}\n实际落盘: ${hostPrefix}${effectiveTarget}`,
    confirmText: '确认上传',
    danger: !backup,
    forceConfirm: true,
    onConfirm: async () => {
      panelOpen.value = true
      panelTab.value = 'transfers'
      notify(`开始异步上传至 ${effectiveTarget}...`)
      try {
        const tid = await api.uploadLocalPaths(serverId, localPaths, remoteDir, backup)
        transferContainerMap.set(tid, containerName)
        const existing = transfers.value.find((t) => t.transferId === tid)
        if (existing) existing.containerName = containerName
        fileBrowserRefreshToken.value++
        notify(`上传完成: ${effectiveTarget}`)
        if (autoRestartAfterUpload.value) {
          await executeControlContainer(serverId, containerName, 'restart')
        }
      } catch (err: any) {
        notify(`上传失败: ${err}`)
      }
    },
  })
}

// --- Config Bookmarks & CodeMirror Editor ---
async function onCreateBookmark(title: string, remotePath: string) {
  if (!selected.value?.projectContainerId) return
  try {
    await api.createBookmark({
      id: 0,
      projectContainerId: selected.value.projectContainerId,
      title,
      remotePath,
    })
    bookmarks.value = (await api.listBookmarks(selected.value.projectContainerId)) || []
    notify(`已收藏配置 ${title}`)
  } catch (err: any) {
    notify(`添加书签失败: ${err}`)
  }
}

function onDeleteBookmark(bm: ConfigBookmark) {
  requestConfirm({
    title: '确认删除配置书签',
    message: '仅删除本地收藏的快捷书签，不会删除远程服务器上的实际配置文件。',
    detail: `${bm.title} (${bm.remotePath})`,
    confirmText: '确认删除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      try {
        await api.deleteBookmark(bm.id)
        if (selected.value?.projectContainerId) {
          bookmarks.value = (await api.listBookmarks(selected.value.projectContainerId)) || []
        }
        notify(`已删除书签 ${bm.title}`)
      } catch (err: any) {
        notify(`删除书签失败: ${err}`)
      }
    },
  })
}

function openRemoteFileBrowser(serverId: number, remotePath: string) {
  editorFile.value = null
  fileBrowser.value = { serverId, initialPath: remotePath }
}

function onDeleteRemoteEntry(entry: RemoteEntry) {
  if (!fileBrowser.value) return
  const sid = fileBrowser.value.serverId
  const srv = servers.value.find((s) => s.id === sid)
  const eqCmd = entry.isDir ? `rm -rf '${entry.path}'` : `rm -f '${entry.path}'`
  requestConfirm({
    title: entry.isDir ? '高危确认：递归删除远程文件夹' : '确认删除远程文件',
    message: entry.isDir
      ? '将永久递归删除远程服务器上的该文件夹及其全部子文件（不可恢复），请仔细核对下方等效命令！'
      : '将永久删除远程服务器上的该文件（不可恢复），请仔细核对下方等效命令！',
    detail: `主机: ${srv ? `${srv.name} (${srv.host})` : sid}\n等效命令: ${eqCmd}`,
    confirmText: entry.isDir ? '确认递归删除' : '确认删除文件',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      try {
        await api.deleteRemotePath(sid, entry.path)
        fileBrowserRefreshToken.value++
        notify(`已删除 ${entry.name}`)
      } catch (err: any) {
        notify(`删除失败: ${err}`)
      }
    },
  })
}

async function openConfigEditor(title: string, remotePath: string) {
  const sid = selected.value?.serverId || fileBrowser.value?.serverId
  const cname = selected.value?.containerName || ''
  if (!sid) return
  notify(`正在读取 ${remotePath}...`)
  try {
    const content = await api.readRemoteFile(sid, remotePath)
    fileBrowser.value = null
    editorFile.value = {
      serverId: sid,
      containerName: cname,
      title,
      remotePath,
      content,
      originalContent: content,
    }
    notify(`已打开 ${title}`)
  } catch (err: any) {
    notify(`读取远程文件失败: ${err}`)
  }
}

async function saveConfigEditor(content: string) {
  if (!editorFile.value) return
  savingEditor.value = true
  try {
    await api.writeRemoteFile(editorFile.value.serverId, editorFile.value.remotePath, content)
    editorFile.value.originalContent = content
    editorFile.value.content = content
    notify(`已保存 ${editorFile.value.title}`)
  } catch (err: any) {
    notify(`保存失败: ${err}`)
  } finally {
    savingEditor.value = false
  }
}

async function reloadConfigEditor() {
  if (!editorFile.value) return
  await openConfigEditor(editorFile.value.title, editorFile.value.remotePath)
}

// --- Splitters (Mouse Drag Resize) ---
function startCol1Resize(e: MouseEvent) {
  const startX = e.clientX
  const startW = col1Width.value
  const onMove = (ev: MouseEvent) => {
    col1Width.value = Math.min(340, Math.max(160, startW + (ev.clientX - startX)))
  }
  const onUp = () => {
    window.removeEventListener('mousemove', onMove)
    window.removeEventListener('mouseup', onUp)
  }
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseup', onUp)
}

function startCol2Resize(e: MouseEvent) {
  const startX = e.clientX
  const startW = col2Width.value
  const onMove = (ev: MouseEvent) => {
    col2Width.value = Math.min(420, Math.max(180, startW + (ev.clientX - startX)))
  }
  const onUp = () => {
    window.removeEventListener('mousemove', onMove)
    window.removeEventListener('mouseup', onUp)
  }
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseup', onUp)
}

function startEditorResize(e: MouseEvent) {
  const startX = e.clientX
  const startW = editorWidth.value
  const onMove = (ev: MouseEvent) => {
    editorWidth.value = Math.min(820, Math.max(300, startW - (ev.clientX - startX)))
  }
  const onUp = () => {
    window.removeEventListener('mousemove', onMove)
    window.removeEventListener('mouseup', onUp)
  }
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseup', onUp)
}

function startPanelResize(e: MouseEvent) {
  const startY = e.clientY
  const startH = panelHeight.value
  const onMove = (ev: MouseEvent) => {
    panelMaximized.value = false
    panelHeight.value = Math.min(620, Math.max(140, startH - (ev.clientY - startY)))
  }
  const onUp = () => {
    window.removeEventListener('mousemove', onMove)
    window.removeEventListener('mouseup', onUp)
  }
  window.addEventListener('mousemove', onMove)
  window.addEventListener('mouseup', onUp)
}

function onGlobalKeyDown(e: KeyboardEvent) {
  if (e.ctrlKey && e.key === '`') {
    e.preventDefault()
    panelOpen.value = !panelOpen.value
  }
}

onMounted(async () => {
  window.addEventListener('keydown', onGlobalKeyDown)

  api.onEvent('server:metrics', (list: ServerMetrics[]) => {
    for (const m of list || []) {
      serverMetrics.value[m.serverId] = m
    }
  })

  api.onEvent('sftp:progress', (p: TransferProgress) => {
    const idx = transfers.value.findIndex((t) => t.transferId === p.transferId)
    const cName = transferContainerMap.get(p.transferId) || selected.value?.containerName
    const merged: TransferProgress = { ...p, containerName: cName }
    if (idx >= 0) {
      transfers.value[idx] = merged
    } else {
      transfers.value.unshift(merged)
    }
  })

  await loadBaseData()
  api.getAppVersion().then((v) => {
    if (v) appVersion.value = v
  }).catch(() => {})
  if (localStorage.getItem('lmanger.lanSync.enabled') === 'true') {
    api.configureLanSync({
      enabled: true,
      peerName: localStorage.getItem('lmanger.lanSync.peerName') || '',
      port: Number(localStorage.getItem('lmanger.lanSync.port')) || 19876,
      token: localStorage.getItem('lmanger.lanSync.token') || '',
    })
  }
  if (activeServerId.value) {
    fetchServerContainers(activeServerId.value, false)
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('keydown', onGlobalKeyDown)
  api.offEvent('server:metrics')
  api.offEvent('sftp:progress')
})
</script>

<template>
  <NConfigProvider :theme="themeMode === 'dark' ? darkTheme : null" class="w-full h-full">
    <div class="w-full h-full flex flex-col overflow-hidden bg-[#1f1f1f]">
      <!-- Top 28px Native Desktop IDE Menu Bar -->
      <MenuBar
        :theme-mode="themeMode"
        :panel-open="panelOpen"
        :active-view="activeView"
        :app-version="appVersion"
        @action="handleMenuAction"
      />

      <!-- Main 3-Column IDE Body -->
      <div class="flex-1 flex min-h-0 overflow-hidden">
        <!-- 0. Far-Left Narrow Activity Bar (44px) -->
        <ActivityBar
          :active-view="activeView"
          :panel-open="panelOpen"
          :active-transfers="activeTransferCount"
          @select-view="switchView"
          @toggle-panel="panelOpen = !panelOpen"
        />

        <!-- Full 2-Pane Modern Settings View -->
        <SettingsView
          v-if="activeView === 'settings'"
          v-model:default-backup="defaultBackup"
          v-model:default-log-tail="defaultLogTail"
          v-model:auto-restart-after-upload="autoRestartAfterUpload"
          v-model:confirm-dangerous-actions="confirmDangerousActions"
          v-model:font-size="fontSize"
          v-model:font-family="fontFamily"
          v-model:theme-mode="themeMode"
          @config-imported="refreshAll"
          @notify="notify"
          @close="activeView = lastNonSettingsView"
        />

        <!-- 3-Column Mode: Col 1 (Servers/Projects) -> Col 2 (Containers) -> Col 3 (Details/Radar) -->
        <template v-else>
          <!-- Column 1: Server List or Project List -->
          <div :style="{ width: col1Width + 'px' }" class="h-full shrink-0 overflow-hidden">
            <PrimaryList
              :active-view="activeView"
              :servers="servers"
              :projects="projects"
              :project-containers="projectContainers"
              :server-containers="serverContainers"
              :server-metrics="serverMetrics"
              :loading-servers="loadingServers"
              :active-server-id="activeServerId"
              :active-project-id="activeProjectId"
              @select-server="onSelectServer"
              @select-project="onSelectProject"
              @add-server="editingServer = null; serverModalOpen = true"
              @edit-server="(s) => { editingServer = s; serverModalOpen = true }"
              @delete-server="onDeleteServer"
              @refresh-server="(sid) => fetchServerContainers(sid, true)"
              @open-radar="onOpenRadar"
              @open-disk="onOpenDiskAnalyzer"
              @open-host-terminal="(sid) => openTerminal(sid, '')"
              @add-project="editingProject = null; projectModalOpen = true"
              @edit-project="(p) => { editingProject = p; projectModalOpen = true }"
              @delete-project="onDeleteProject"
              @bind-container="(p) => openBindModal(p)"
              @batch-restart-backend="onBatchRestartBackend"
              @refresh-all="refreshAll"
            />
          </div>

          <div class="splitter-v" @mousedown="startCol1Resize" />

          <!-- Column 2: Container List -->
          <div :style="{ width: col2Width + 'px' }" class="h-full shrink-0 overflow-hidden">
            <ContainerList
              :active-view="activeView"
              :active-server="activeServer"
              :active-project="activeProject"
              :servers="servers"
              :project-containers="projectContainers"
              :server-containers="serverContainers"
              :host-radars="hostRadars"
              :container-notes="containerNotes"
              :loading="Boolean(activeServerId && loadingServers[activeServerId])"
              :selected="selected"
              @select-container="onSelectContainer"
              @refresh-current="refreshCurrentCol2"
              @open-radar="onOpenRadar"
              @bind-project="(p) => openBindModal(p)"
              @batch-restart-backend="onBatchRestartBackend"
              @quick-restart="(sid, cname) => controlContainer(sid, cname, 'restart')"
              @quick-logs="openLogStream"
              @quick-terminal="openTerminal"
              @bind-from-server="(sid, cname) => openBindModal(null, sid, cname)"
              @remove-from-project="(pc) => removeProjectContainerItem(pc.id, pc.containerNameOrId)"
            />
          </div>

          <div class="splitter-v" @mousedown="startCol2Resize" />

          <!-- Column 3: Main Workspace (Detail or Radar + Split Editor + Bottom Drawer) -->
          <main class="flex-1 h-full flex flex-col min-w-0 overflow-hidden">
          <!-- Top Area -->
          <div
            v-show="!(panelOpen && panelMaximized)"
            class="flex-1 flex min-h-0 overflow-hidden"
          >
            <HostRadarPane
              v-if="radarServer"
              :server="radarServer"
              :radar="hostRadars[radarServer.id] || null"
              :loading="loadingRadar"
              @refresh="fetchHostRadar(radarServer.id, false)"
              @close="radarServerId = null"
              @jump-container="onJumpFromRadar"
              @open-logs="openLogStream"
              @open-terminal="openTerminal"
            />
            <DiskAnalyzerPane
              v-else-if="diskServer"
              :server="diskServer"
              @close="diskServerId = null"
              @browse-dir="(p) => diskServer && openRemoteFileBrowser(diskServer.id, p)"
              @open-terminal-at="(p) => diskServer && openHostPathTerminal(diskServer.id, p)"
              @notify="notify"
              @request-confirm="requestConfirm"
            />
            <RedisBrowserPane
              v-else-if="redisSession"
              :server-id="redisSession.serverId"
              :container-name="redisSession.containerName"
              :host-port="redisSession.hostPort"
              :container-ip="redisSession.containerIp"
              :initial-password="redisSession.initialPassword"
              @close="redisSession = null"
              @notify="notify"
              @request-confirm="requestConfirm"
            />
            <ESBrowserPane
              v-else-if="esSession"
              :server-id="esSession.serverId"
              :container-name="esSession.containerName"
              :host-port="esSession.hostPort"
              :container-ip="esSession.containerIp"
              @close="esSession = null"
              @notify="notify"
              @request-confirm="requestConfirm"
            />
            <ContainerWorkspace
              v-else
              :selected="selected"
              :server="selectedServer"
              :detail="containerDetail"
              :stats="containerStats"
              :loading-stats="loadingStats"
              :note="selectedContainerNote"
              :mount-mappings="mountMappings"
              :loading="loadingDetail"
              :action-busy="actionBusy"
              :bookmarks="bookmarks"
              :default-backup="defaultBackup"
              :gpu-usages="selectedContainerGPUs"
              @refresh="inspectSelected"
              @refresh-stats="fetchSelectedStats"
              @control="(act) => selected && controlContainer(selected.serverId, selected.containerName, act)"
              @open-logs="selected && openLogStream(selected.serverId, selected.containerName)"
              @open-terminal="selected && openTerminal(selected.serverId, selected.containerName)"
              @open-host-path-terminal="(p) => selected && openHostPathTerminal(selected.serverId, p)"
              @browse-remote-dir="(p) => selected && openRemoteFileBrowser(selected.serverId, p)"
              @open-redis="onOpenRedisBrowser"
              @open-es="onOpenESBrowser"
              @open-external-terminal="openExternalTerminal"
              @open-radar="selected && onOpenRadar(selected.serverId)"
              @unbind="onUnbindSelected"
              @change-role="onChangeRole"
              @save-note="onSaveContainerNote"
              @save-mount-mapping="onSaveMountMapping"
              @delete-mount-mapping="onDeleteMountMapping"
              @upload-paths="onUploadPaths"
              @open-config="openConfigEditor"
              @add-bookmark="bookmarkModalOpen = true"
              @delete-bookmark="onDeleteBookmark"
              @copy-notice="notify"
            />

            <!-- Split CodeMirror 6 Config Editor Pane -->
            <template v-if="editorFile">
              <div class="splitter-v" @mousedown="startEditorResize" />
              <div :style="{ width: editorWidth + 'px' }" class="h-full shrink-0 overflow-hidden">
                <ConfigEditorPane
                  :file="editorFile"
                  :saving="savingEditor"
                  @update:content="(v) => editorFile && (editorFile.content = v)"
                  @save="saveConfigEditor"
                  @reload="reloadConfigEditor"
                  @close="editorFile = null"
                  @restart-container="editorFile && controlContainer(editorFile.serverId, editorFile.containerName, 'restart')"
                />
              </div>
            </template>

            <!-- Split Remote SFTP File Browser Pane -->
            <template v-else-if="fileBrowser">
              <div class="splitter-v" @mousedown="startEditorResize" />
              <div :style="{ width: editorWidth + 'px' }" class="h-full shrink-0 overflow-hidden">
                <RemoteFileBrowser
                  :server-id="fileBrowser.serverId"
                  :initial-path="fileBrowser.initialPath"
                  :refresh-token="fileBrowserRefreshToken"
                  :default-backup="defaultBackup"
                  @close="fileBrowser = null"
                  @open-config="openConfigEditor"
                  @upload-paths="onUploadPaths"
                  @open-terminal-at="(p) => fileBrowser && openHostPathTerminal(fileBrowser.serverId, p)"
                  @delete-entry="onDeleteRemoteEntry"
                  @notify="notify"
                />
              </div>
            </template>
          </div>

          <!-- Bottom Collapsible Drawer (Logs / Terminal / Transfers) -->
          <template v-if="panelOpen">
            <div v-if="!panelMaximized" class="splitter-h" @mousedown="startPanelResize" />
            <div
              :style="panelMaximized ? { flex: '1 1 0%' } : { height: panelHeight + 'px' }"
              class="w-full shrink-0 overflow-hidden"
            >
              <BottomPanel
                v-model:active-tab="panelTab"
                :maximized="panelMaximized"
                :log-tabs="logTabs"
                :active-log-id="activeLogId"
                :terminal-tabs="terminalTabs"
                :active-terminal-id="activeTerminalId"
                :transfers="transfers"
                :servers="servers"
                :server-containers="serverContainers"
                :font-size="fontSize"
                @toggle-maximize="panelMaximized = !panelMaximized"
                @close-panel="panelOpen = false"
                @select-log="(id) => (activeLogId = id)"
                @close-log="closeLogTab"
                @clear-log="clearLogTab"
                @stop-log="stopLogStream"
                @add-log-stream="openLogStream"
                @load-server-containers="(sid) => fetchServerContainers(sid, false)"
                @export-logs="handleExportLogs"
                @open-snippets="snippetsModalOpen = true"
                @select-terminal="(id) => (activeTerminalId = id)"
                @close-terminal="closeTerminalTab"
                @new-terminal="selected && openTerminal(selected.serverId, selected.containerName)"
                @terminal-exited="onTerminalExited"
                @restart-after-transfer="(sid, cname) => controlContainer(sid, cname, 'restart')"
                @clear-transfers="transfers = transfers.filter((t) => t.status === 'uploading')"
              />
            </div>
          </template>
          </main>
        </template>
      </div>

      <!-- Bottom 22px VS Code Status Bar -->
      <StatusBar
        :online-count="onlineCount"
        :total-servers="servers.length"
        :active-transfers="activeTransferCount"
        :panel-open="panelOpen"
        :status-message="statusMessage"
        @toggle-panel="panelOpen = !panelOpen"
        @open-transfers="panelOpen = true; panelTab = 'transfers'"
      />

      <!-- Compact Native-Style Modals -->
      <Modals
        v-model:server-modal-open="serverModalOpen"
        v-model:project-modal-open="projectModalOpen"
        v-model:bind-modal-open="bindModalOpen"
        v-model:bookmark-modal-open="bookmarkModalOpen"
        :editing-server="editingServer"
        :editing-project="editingProject"
        :servers="servers"
        :projects="projects"
        :cached-server-containers="serverContainers"
        :bind-target-project="bindTargetProject"
        :bind-preselect-server-id="bindPreselectServerId"
        :bind-preselect-container-name="bindPreselectContainerName"
        :bookmark-mounts="containerDetail?.mounts || []"
        @save-server="onSaveServer"
        @save-project="onSaveProject"
        @bind-containers="onBindContainers"
        @create-bookmark="onCreateBookmark"
        @cache-containers="(sid, list) => (serverContainers[sid] = list)"
      />

      <!-- Reusable Desktop Confirmation Dialog -->
      <ConfirmDialog
        v-model:show="confirmOpen"
        :title="confirmTitle"
        :message="confirmMessage"
        :detail="confirmDetail"
        :confirm-text="confirmBtnText"
        :danger="confirmDanger"
        @confirm="runConfirmedAction"
      />

      <!-- Plugin Management Center -->
      <PluginManagerModal
        v-if="pluginModalOpen"
        v-model:show="pluginModalOpen"
        @notify="notify"
      />

      <!-- Linux / Docker Troubleshooting Command Manual -->
      <SnippetsDrawer
        v-if="snippetsModalOpen"
        v-model:show="snippetsModalOpen"
        :has-active-terminal="Boolean(activeTerminalId)"
        @send-to-terminal="sendSnippetToTerminal"
        @notify="notify"
        @request-confirm="requestConfirm"
      />
    </div>
  </NConfigProvider>
</template>
