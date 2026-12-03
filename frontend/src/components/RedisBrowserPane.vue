<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { NModal } from 'naive-ui'
import {
  Database,
  RefreshCw,
  Plus,
  KeyRound,
  Terminal,
  X,
  Search,
  Folder,
  FolderOpen,
  FileKey2,
  ChevronDown,
  ChevronRight,
  Copy,
  Pencil,
  Clock,
  Trash2,
  Save,
  Braces,
  Check,
  Send,
} from 'lucide-vue-next'
import { api } from '../api'
import type {
  RedisConnSpec,
  RedisKeyDetail,
  RedisOverview,
} from '../types'

const props = defineProps<{
  serverId: number
  containerName: string
  hostPort: string
  containerIp: string
  initialPassword?: string
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'notify', msg: string): void
  (e: 'request-confirm', opts: {
    title: string
    message: string
    detail?: string
    confirmText?: string
    danger?: boolean
    forceConfirm?: boolean
    onConfirm: () => void
  }): void
}>()

// --- Connection & Auth ---
const username = ref('')
const password = ref(props.initialPassword || '')
const saveAuth = ref(true)
const showAuthPanel = ref(false)
const connecting = ref(false)
const overview = ref<RedisOverview | null>(null)

const currentSpec = computed<RedisConnSpec>(() => ({
  serverId: props.serverId,
  containerName: props.containerName,
  hostPort: props.hostPort,
  containerIp: props.containerIp,
  username: username.value.trim(),
  password: password.value,
  saveAuth: saveAuth.value,
}))

// --- View Mode ---
const viewMode = ref<'browser' | 'cli'>('browser')
const activeDb = ref(0)

// --- Keys & Tree ---
const pattern = ref('*')
const separator = ref<':' | '/' | ''>(':')
const keys = ref<string[]>([])
const scanCursor = ref(0)
const scanDone = ref(true)
const scanning = ref(false)
const expandedDirs = ref<Record<string, boolean>>({})
const selectedKey = ref<string | null>(null)

interface FlatTreeNode {
  id: string
  label: string
  isDir: boolean
  depth: number
  count: number
  fullKey?: string
}

const flatTreeNodes = computed<FlatTreeNode[]>(() => {
  const sep = separator.value
  if (!sep) {
    return keys.value.map((k) => ({
      id: `k:${k}`,
      label: k,
      isDir: false,
      depth: 0,
      count: 0,
      fullKey: k,
    }))
  }

  interface RawNode {
    name: string
    path: string
    children: Map<string, RawNode>
    keys: string[]
    totalKeys: number
  }
  const root: RawNode = { name: '', path: '', children: new Map(), keys: [], totalKeys: 0 }

  for (const k of keys.value) {
    const parts = k.split(sep)
    if (parts.length <= 1) {
      root.keys.push(k)
      root.totalKeys++
      continue
    }
    let cur = root
    for (let i = 0; i < parts.length - 1; i++) {
      const seg = parts[i] || '(empty)'
      const nextPath = cur.path ? `${cur.path}${sep}${seg}` : seg
      let child = cur.children.get(seg)
      if (!child) {
        child = { name: seg, path: nextPath, children: new Map(), keys: [], totalKeys: 0 }
        cur.children.set(seg, child)
      }
      child.totalKeys++
      cur = child
    }
    cur.keys.push(k)
  }

  const out: FlatTreeNode[] = []
  const walk = (node: RawNode, depth: number) => {
    const dirNames = Array.from(node.children.keys()).sort()
    for (const dn of dirNames) {
      const child = node.children.get(dn)!
      out.push({
        id: `d:${child.path}`,
        label: child.name,
        isDir: true,
        depth,
        count: child.totalKeys,
      })
      if (expandedDirs.value[child.path]) {
        walk(child, depth + 1)
      }
    }
    for (const k of node.keys) {
      const parts = k.split(sep)
      out.push({
        id: `k:${k}`,
        label: parts[parts.length - 1] || k,
        isDir: false,
        depth,
        count: 0,
        fullKey: k,
      })
    }
  }
  walk(root, 0)
  return out
})

function toggleDir(path: string) {
  expandedDirs.value[path] = !expandedDirs.value[path]
}

// --- Value Detail & CRUD ---
const keyDetail = ref<RedisKeyDetail | null>(null)
const loadingValue = ref(false)
const stringDraft = ref('')
const stringViewMode = ref<'decoded' | 'hex'>('decoded')
const savingVal = ref(false)
const ttlEditing = ref(false)
const ttlDraft = ref(-1)
const renamingKey = ref(false)
const renameDraft = ref('')

function encodingLabel(enc?: string): string {
  switch (enc) {
    case 'java-string':
      return 'Java 序列化 (已自动解码)'
    case 'java-object':
      return 'Java Object (提取文本)'
    case 'gzip':
      return 'GZIP (已自动解压)'
    case 'binary':
      return 'Binary (二进制)'
    default:
      return ''
  }
}

function cleanKeyDisplay(k: string): string {
  // Strip Java JdkSerializationRedisSerializer prefix if key itself was serialized
  const idx = k.indexOf('\u0005t')
  if (idx >= 0 && idx <= 6 && k.length > idx + 4) {
    return k.slice(idx + 4)
  }
  return k
}

// Add item inputs for Hash / List / Set / ZSet
const newField = ref('')
const newItemVal = ref('')
const newScore = ref(0)

// Create Key Modal
const createModalOpen = ref(false)
const createForm = ref({
  key: '',
  type: 'string',
  field: '',
  value: '',
  score: 0,
  ttl: -1,
})

// --- CLI Console ---
const cliInput = ref('')
const cliHistory = ref<string[]>([])
const cliHistIdx = ref(-1)
const cliLogs = ref<{ cmd: string; output: string; isErr?: boolean }[]>([])
const cliBusy = ref(false)

async function connectAndLoad() {
  connecting.value = true
  try {
    const ov = await api.redisGetOverview(currentSpec.value)
    overview.value = ov
    if (ov.authRequired) {
      showAuthPanel.value = true
      return
    }
    if (ov.connected) {
      showAuthPanel.value = false
      await scanFresh()
    }
  } catch (err: any) {
    overview.value = {
      connected: false,
      authRequired: false,
      targetAddr: '',
      version: '',
      usedMemory: '',
      dbs: [],
      error: String(err),
    }
  } finally {
    connecting.value = false
  }
}

async function scanFresh() {
  keys.value = []
  scanCursor.value = 0
  scanDone.value = false
  selectedKey.value = null
  keyDetail.value = null
  await scanMore()
}

async function scanMore() {
  if (scanning.value) return
  scanning.value = true
  try {
    const res = await api.redisScanKeys(
      currentSpec.value,
      activeDb.value,
      pattern.value.trim() || '*',
      scanCursor.value,
      200
    )
    const set = new Set([...keys.value, ...(res.keys || [])])
    keys.value = Array.from(set).sort()
    scanCursor.value = res.nextCursor
    scanDone.value = res.done
  } catch (err: any) {
    emit('notify', `SCAN 失败: ${err}`)
  } finally {
    scanning.value = false
  }
}

async function selectKey(k: string) {
  selectedKey.value = k
  loadingValue.value = true
  ttlEditing.value = false
  renamingKey.value = false
  stringViewMode.value = 'decoded'
  try {
    const d = await api.redisGetKeyValue(currentSpec.value, activeDb.value, k)
    keyDetail.value = d
    stringDraft.value = d.stringVal || ''
    ttlDraft.value = d.ttl
  } catch (err: any) {
    keyDetail.value = null
    emit('notify', `读取 Key 失败: ${err}`)
  } finally {
    loadingValue.value = false
  }
}

function formatJsonDraft() {
  try {
    const obj = JSON.parse(stringDraft.value)
    stringDraft.value = JSON.stringify(obj, null, 2)
  } catch {
    emit('notify', '当前内容不是有效的 JSON')
  }
}

async function saveStringValue() {
  if (!keyDetail.value) return
  savingVal.value = true
  try {
    await api.redisSetString(currentSpec.value, activeDb.value, keyDetail.value.key, stringDraft.value, -99)
    emit('notify', `已保存 ${keyDetail.value.key}`)
    await selectKey(keyDetail.value.key)
  } catch (err: any) {
    emit('notify', `保存失败: ${err}`)
  } finally {
    savingVal.value = false
  }
}

async function saveTTL() {
  if (!keyDetail.value) return
  try {
    await api.redisSetTTL(currentSpec.value, activeDb.value, keyDetail.value.key, Number(ttlDraft.value))
    ttlEditing.value = false
    emit('notify', 'TTL 已更新')
    await selectKey(keyDetail.value.key)
  } catch (err: any) {
    emit('notify', `更新 TTL 失败: ${err}`)
  }
}

async function saveRename() {
  if (!keyDetail.value) return
  const nk = renameDraft.value.trim()
  if (!nk || nk === keyDetail.value.key) {
    renamingKey.value = false
    return
  }
  const oldKey = keyDetail.value.key
  try {
    await api.redisRenameKey(currentSpec.value, activeDb.value, oldKey, nk)
    renamingKey.value = false
    emit('notify', `已重命名: ${oldKey} → ${nk}`)
    keys.value = keys.value.map((k) => (k === oldKey ? nk : k)).sort()
    await selectKey(nk)
  } catch (err: any) {
    emit('notify', `重命名失败: ${err}`)
  }
}

function confirmDeleteKey(key: string) {
  emit('request-confirm', {
    title: '确认删除 Redis Key',
    message: '删除后该 Key 及其全部数据将立即从当前库移除，不可恢复。',
    detail: `DB ${activeDb.value}\n等效命令: DEL '${key}'`,
    confirmText: '确认删除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      try {
        await api.redisDeleteKey(currentSpec.value, activeDb.value, key)
        keys.value = keys.value.filter((k) => k !== key)
        if (selectedKey.value === key) {
          selectedKey.value = null
          keyDetail.value = null
        }
        emit('notify', `已删除 Key: ${key}`)
      } catch (err: any) {
        emit('notify', `删除失败: ${err}`)
      }
    },
  })
}

async function submitCreateKey() {
  if (!createForm.value.key.trim()) return
  try {
    await api.redisCreateKey(
      currentSpec.value,
      activeDb.value,
      createForm.value.key.trim(),
      createForm.value.type,
      createForm.value.value,
      createForm.value.field,
      Number(createForm.value.score) || 0,
      Number(createForm.value.ttl) || -1
    )
    const created = createForm.value.key.trim()
    createModalOpen.value = false
    createForm.value = { key: '', type: 'string', field: '', value: '', score: 0, ttl: -1 }
    if (!keys.value.includes(created)) {
      keys.value = [...keys.value, created].sort()
    }
    emit('notify', `已新增 Key: ${created}`)
    await selectKey(created)
  } catch (err: any) {
    emit('notify', `新增失败: ${err}`)
  }
}

// Collection CRUD helpers
async function addHashField() {
  if (!keyDetail.value || !newField.value.trim()) return
  try {
    await api.redisHashSetField(currentSpec.value, activeDb.value, keyDetail.value.key, newField.value.trim(), newItemVal.value)
    newField.value = ''
    newItemVal.value = ''
    await selectKey(keyDetail.value.key)
  } catch (err: any) {
    emit('notify', String(err))
  }
}

function delHashField(field: string) {
  if (!keyDetail.value) return
  const key = keyDetail.value.key
  emit('request-confirm', {
    title: '确认删除 Hash 字段',
    message: '将从该 Hash 中永久移除此字段。',
    detail: `等效命令: HDEL '${key}' '${field}'`,
    confirmText: '确认删除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      await api.redisHashDelField(currentSpec.value, activeDb.value, key, field)
      await selectKey(key)
    },
  })
}

async function addListValue(head: boolean) {
  if (!keyDetail.value || !newItemVal.value) return
  await api.redisListPush(currentSpec.value, activeDb.value, keyDetail.value.key, newItemVal.value, head)
  newItemVal.value = ''
  await selectKey(keyDetail.value.key)
}

function delListValue(val: string) {
  if (!keyDetail.value) return
  const key = keyDetail.value.key
  emit('request-confirm', {
    title: '确认移除 List 元素',
    message: '将从该 List 中移除一个匹配元素。',
    detail: `等效命令: LREM '${key}' 1 '${val}'`,
    confirmText: '确认移除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      await api.redisListRemoveValue(currentSpec.value, activeDb.value, key, val)
      await selectKey(key)
    },
  })
}

async function addSetMember() {
  if (!keyDetail.value || !newItemVal.value) return
  await api.redisSetAddMember(currentSpec.value, activeDb.value, keyDetail.value.key, newItemVal.value)
  newItemVal.value = ''
  await selectKey(keyDetail.value.key)
}

function delSetMember(member: string) {
  if (!keyDetail.value) return
  const key = keyDetail.value.key
  emit('request-confirm', {
    title: '确认移除 Set 成员',
    message: '将从该 Set 中移除此成员。',
    detail: `等效命令: SREM '${key}' '${member}'`,
    confirmText: '确认移除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      await api.redisSetRemMember(currentSpec.value, activeDb.value, key, member)
      await selectKey(key)
    },
  })
}

async function addZSetMember() {
  if (!keyDetail.value || !newItemVal.value) return
  await api.redisZSetAddMember(currentSpec.value, activeDb.value, keyDetail.value.key, newItemVal.value, Number(newScore.value) || 0)
  newItemVal.value = ''
  await selectKey(keyDetail.value.key)
}

function delZSetMember(member: string) {
  if (!keyDetail.value) return
  const key = keyDetail.value.key
  emit('request-confirm', {
    title: '确认移除 ZSet 成员',
    message: '将从该有序集合中移除此成员。',
    detail: `等效命令: ZREM '${key}' '${member}'`,
    confirmText: '确认移除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      await api.redisZSetRemMember(currentSpec.value, activeDb.value, key, member)
      await selectKey(key)
    },
  })
}

// --- CLI Execution ---
async function runCliCommand(cmd: string) {
  cliBusy.value = true
  try {
    const out = await api.redisExecCommand(currentSpec.value, activeDb.value, cmd)
    cliLogs.value.push({ cmd, output: out })
  } catch (err: any) {
    cliLogs.value.push({ cmd, output: String(err), isErr: true })
  } finally {
    cliBusy.value = false
  }
}

function submitCli() {
  const cmd = cliInput.value.trim()
  if (!cmd || cliBusy.value) return
  cliHistory.value.unshift(cmd)
  cliHistIdx.value = -1
  cliInput.value = ''

  const upper = cmd.split(/\s+/)[0].toUpperCase()
  if (['FLUSHDB', 'FLUSHALL', 'DEL', 'UNLINK', 'SHUTDOWN'].includes(upper)) {
    emit('request-confirm', {
      title: `高危 Redis 命令确认 (${upper})`,
      message: '即将执行可能清空或删除数据的 Redis 命令，请仔细确认！',
      detail: `DB ${activeDb.value} > ${cmd}`,
      confirmText: '确认执行',
      danger: true,
      forceConfirm: true,
      onConfirm: () => runCliCommand(cmd),
    })
    return
  }
  runCliCommand(cmd)
}

function onCliKeydown(e: KeyboardEvent) {
  if (e.key === 'ArrowUp') {
    e.preventDefault()
    if (cliHistIdx.value < cliHistory.value.length - 1) {
      cliHistIdx.value++
      cliInput.value = cliHistory.value[cliHistIdx.value]
    }
  } else if (e.key === 'ArrowDown') {
    e.preventDefault()
    if (cliHistIdx.value > 0) {
      cliHistIdx.value--
      cliInput.value = cliHistory.value[cliHistIdx.value]
    } else {
      cliHistIdx.value = -1
      cliInput.value = ''
    }
  }
}

watch(activeDb, () => {
  if (overview.value?.connected) {
    scanFresh()
  }
})

watch(
  () => `${props.serverId}:${props.containerName}`,
  () => {
    password.value = props.initialPassword || ''
    activeDb.value = 0
    connectAndLoad()
  }
)

onMounted(() => {
  connectAndLoad()
})
</script>

<template>
  <section class="flex-1 h-full bg-[#1f1f1f] flex flex-col overflow-hidden min-w-0">
    <!-- Top Compact 38px Tiny RDM Header -->
    <header class="h-[38px] px-3 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between gap-2 shrink-0">
      <div class="flex items-center gap-2 min-w-0">
        <Database :size="15" class="text-[#f48771] shrink-0" />
        <span class="fs-base font-semibold text-[#e5e5e5] truncate">
          Redis · {{ containerName }}
        </span>
        <span v-if="overview?.version" class="fs-xs font-mono text-[#7a7a85] shrink-0">
          v{{ overview.version }} · {{ overview.usedMemory }}
        </span>

        <!-- DB Selector -->
        <select
          v-if="overview?.connected && overview.dbs.length > 0"
          v-model.number="activeDb"
          class="ide-input h-[24px] font-mono fs-xs shrink-0"
          title="切换 Redis 数据库"
        >
          <option v-for="d in overview.dbs" :key="d.index" :value="d.index">
            db{{ d.index }} ({{ d.keys }})
          </option>
        </select>
      </div>

      <div class="flex items-center gap-1 shrink-0">
        <div v-if="overview?.connected" class="inline-flex p-0.5 rounded-[3px] bg-[#252526] border border-[#333] mr-1">
          <button
            class="px-2 h-[22px] rounded-[2px] fs-xs transition-colors"
            :class="viewMode === 'browser' ? 'bg-[#2f71e3] text-white' : 'text-[#858585]'"
            @click="viewMode = 'browser'"
          >
            数据树
          </button>
          <button
            class="px-2 h-[22px] rounded-[2px] fs-xs flex items-center gap-1 transition-colors"
            :class="viewMode === 'cli' ? 'bg-[#2f71e3] text-white' : 'text-[#858585]'"
            @click="viewMode = 'cli'"
          >
            <Terminal :size="11" />
            <span>CLI</span>
          </button>
        </div>

        <button
          v-if="overview?.connected"
          class="ide-icon-btn sm success"
          title="新增 Key"
          @click="createModalOpen = true"
        >
          <Plus :size="14" />
        </button>
        <button
          class="ide-icon-btn sm"
          :class="{ active: showAuthPanel }"
          title="设置 / 修改 Redis 认证密码"
          @click="showAuthPanel = !showAuthPanel"
        >
          <KeyRound :size="13" />
        </button>
        <button
          class="ide-icon-btn sm"
          :disabled="connecting || scanning"
          title="重新连接并刷新"
          @click="connectAndLoad"
        >
          <RefreshCw :size="13" :class="{ 'animate-spin': connecting || scanning }" />
        </button>
        <button class="ide-icon-btn sm" title="关闭 Redis 预览并返回容器详情" @click="emit('close')">
          <X :size="14" />
        </button>
      </div>
    </header>

    <!-- Inline Auth Panel (vertical stacked layout) -->
    <div
      v-if="showAuthPanel || (overview && !overview.connected)"
      class="p-4 bg-[#16161a] border-b border-[#2b2b2b] shrink-0"
    >
      <div class="max-w-[440px] space-y-3">
        <div class="flex items-center justify-between gap-2">
          <span class="fs-sm font-semibold text-[#e5e5e5]">
            {{ overview?.authRequired ? '该 Redis 需要密码认证' : 'Redis 连接认证设置' }}
          </span>
          <span v-if="overview?.targetAddr" class="fs-xs font-mono text-[#7a7a85]">
            SSH 隧道 → {{ overview.targetAddr }}
          </span>
        </div>

        <div v-if="overview?.error && !overview.connected" class="px-2.5 py-1.5 rounded-[3px] bg-[#f48771]/10 border border-[#f48771]/30 fs-xs font-mono text-[#f48771] break-all">
          {{ overview.error }}
        </div>

        <div class="space-y-2.5">
          <div>
            <label class="block fs-xs text-[#858585] mb-1">ACL 用户名（可选，默认留空）</label>
            <input
              v-model="username"
              type="text"
              class="ide-input w-full font-mono fs-sm"
              placeholder="default"
            />
          </div>
          <div>
            <label class="block fs-xs text-[#858585] mb-1">Redis 密码</label>
            <input
              v-model="password"
              type="password"
              class="ide-input w-full font-mono fs-sm"
              placeholder="输入 Redis 密码，回车连接..."
              @keyup.enter="connectAndLoad"
            />
          </div>
        </div>

        <div class="flex items-center justify-between pt-0.5">
          <label class="flex items-center gap-1.5 fs-xs text-[#999] cursor-pointer">
            <input v-model="saveAuth" type="checkbox" class="accent-[#2f71e3]" />
            <span>记住密码 (AES 加密保存)</span>
          </label>
          <button
            class="px-4 h-[30px] rounded-[4px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-xs font-medium"
            :disabled="connecting"
            @click="connectAndLoad"
          >
            {{ connecting ? '连接中...' : '连接 Redis' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Main Connected Body -->
    <template v-if="overview?.connected">
      <!-- MODE 1: Tiny RDM Dual-Pane Key Tree + Value Viewer -->
      <div v-if="viewMode === 'browser'" class="flex-1 flex min-h-0 overflow-hidden">
        <!-- Left Key Tree Column -->
        <div class="w-[300px] h-full bg-[#181818] border-r border-[#2b2b2b] flex flex-col shrink-0 overflow-hidden">
          <!-- Search & Separator Strip -->
          <div class="p-2 border-b border-[#2b2b2b] space-y-1.5 shrink-0">
            <div class="relative flex items-center">
              <Search :size="13" class="absolute left-2.5 text-[#858585] pointer-events-none" />
              <input
                v-model="pattern"
                type="text"
                class="ide-input w-full pl-8 pr-2 font-mono fs-xs"
                placeholder="匹配模式 (如 user:*) 回车扫描"
                @keyup.enter="scanFresh"
              />
            </div>
            <div class="flex items-center justify-between fs-xs">
              <div class="flex items-center gap-1">
                <span class="text-[#7a7a7a]">树分隔:</span>
                <button
                  v-for="s in ([{ v: ':', l: ':' }, { v: '/', l: '/' }, { v: '', l: '平铺' }] as const)"
                  :key="s.l"
                  class="px-1.5 h-[20px] rounded-[2px] font-mono"
                  :class="separator === s.v ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
                  @click="separator = s.v"
                >
                  {{ s.l }}
                </button>
              </div>
              <span class="font-mono text-[#7a7a7a]">{{ keys.length }} keys</span>
            </div>
          </div>

          <!-- Tree List -->
          <div class="flex-1 overflow-y-auto py-1">
            <div v-if="scanning && keys.length === 0" class="p-4 text-center fs-xs font-mono text-[#858585]">
              正在 SCAN 扫描 Key...
            </div>
            <div v-else-if="flatTreeNodes.length === 0" class="p-4 text-center fs-xs text-[#6e6e6e]">
              当前库无匹配 Key
            </div>
            <div
              v-for="node in flatTreeNodes"
              :key="node.id"
              class="h-[26px] pr-2 flex items-center justify-between gap-1 cursor-pointer transition-colors"
              :style="{ paddingLeft: `${8 + node.depth * 14}px` }"
              :class="
                !node.isDir && selectedKey === node.fullKey
                  ? 'bg-[#04395e] text-white'
                  : 'hover:bg-[#2a2d2e] text-[#cccccc]'
              "
              @click="node.isDir ? toggleDir(node.id.slice(2)) : selectKey(node.fullKey!)"
            >
              <div class="flex items-center gap-1.5 min-w-0 flex-1">
                <template v-if="node.isDir">
                  <component :is="expandedDirs[node.id.slice(2)] ? ChevronDown : ChevronRight" :size="12" class="text-[#858585] shrink-0" />
                  <component :is="expandedDirs[node.id.slice(2)] ? FolderOpen : Folder" :size="13" class="text-[#dcb67a] shrink-0" />
                  <span class="truncate font-mono fs-xs">{{ node.label }}</span>
                </template>
                <template v-else>
                  <FileKey2 :size="12" class="text-[#4fc1ff] shrink-0" />
                  <span class="truncate font-mono fs-xs" :title="node.fullKey">{{ cleanKeyDisplay(node.label) }}</span>
                </template>
              </div>
              <span v-if="node.isDir" class="font-mono text-[10px] text-[#7a7a7a] shrink-0">
                {{ node.count }}
              </span>
            </div>
          </div>

          <!-- Load More SCAN footer -->
          <div v-if="!scanDone" class="p-1.5 border-t border-[#2b2b2b] shrink-0">
            <button
              class="w-full h-[26px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] fs-xs text-[#4fc1ff]"
              :disabled="scanning"
              @click="scanMore"
            >
              {{ scanning ? '扫描中...' : '加载更多 Key (SCAN 下一页)' }}
            </button>
          </div>
        </div>

        <!-- Right Value Detail & CRUD Area -->
        <div class="flex-1 h-full flex flex-col overflow-hidden min-w-0">
          <div v-if="!selectedKey" class="flex-1 flex items-center justify-center text-[#6e6e6e] fs-sm">
            从左侧选择 Key 查看与编辑数据
          </div>
          <div v-else-if="loadingValue && !keyDetail" class="p-6 fs-sm font-mono text-[#858585]">
            正在读取 Key 数据...
          </div>
          <template v-else-if="keyDetail">
            <!-- Key Meta Toolbar -->
            <div class="px-3 py-2 bg-[#181818] border-b border-[#2b2b2b] flex items-center justify-between gap-2 flex-wrap shrink-0">
              <div class="flex items-center gap-2 min-w-0 flex-1">
                <span class="px-1.5 py-0.5 rounded-[2px] bg-[#2f71e3]/20 text-[#4fc1ff] font-mono fs-xs font-semibold uppercase shrink-0">
                  {{ keyDetail.type }}
                </span>
                <span
                  v-if="encodingLabel(keyDetail.encoding)"
                  class="px-1.5 py-0.5 rounded-[2px] bg-[#cca700]/20 text-[#dcdcaa] border border-[#cca700]/40 font-mono fs-xs shrink-0"
                  title="检测到非纯文本序列化格式，已自动解码展示"
                >
                  {{ encodingLabel(keyDetail.encoding) }}
                </span>

                <div v-if="renamingKey" class="flex items-center gap-1 flex-1">
                  <input
                    v-model="renameDraft"
                    class="ide-input flex-1 font-mono fs-xs"
                    @keyup.enter="saveRename"
                    @keyup.esc="renamingKey = false"
                  />
                  <button class="ide-icon-btn sm success" @click="saveRename"><Check :size="12" /></button>
                  <button class="ide-icon-btn sm" @click="renamingKey = false"><X :size="12" /></button>
                </div>
                <span v-else class="font-mono fs-sm font-medium text-[#e5e5e5] truncate" :title="keyDetail.key">
                  {{ cleanKeyDisplay(keyDetail.key) }}
                </span>
              </div>

              <div class="flex items-center gap-1 shrink-0">
                <!-- TTL Editor -->
                <div v-if="ttlEditing" class="flex items-center gap-1">
                  <input v-model.number="ttlDraft" type="number" class="ide-input w-[85px] font-mono fs-xs" placeholder="-1永久" />
                  <button class="ide-icon-btn sm success" title="保存 TTL (-1 为永久)" @click="saveTTL"><Check :size="12" /></button>
                  <button class="ide-icon-btn sm" @click="ttlEditing = false"><X :size="12" /></button>
                </div>
                <button
                  v-else
                  class="px-2 h-[24px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] font-mono fs-xs text-[#dcdcaa] flex items-center gap-1"
                  title="点击修改 TTL 过期时间 (秒)"
                  @click="ttlEditing = true; ttlDraft = keyDetail.ttl"
                >
                  <Clock :size="11" />
                  <span>{{ keyDetail.ttl < 0 ? 'TTL: 永久' : `TTL: ${keyDetail.ttl}s` }}</span>
                </button>

                <button class="ide-icon-btn sm" title="复制 Key 名" @click="api.copyText(keyDetail.key); emit('notify', '已复制 Key')">
                  <Copy :size="12" />
                </button>
                <button class="ide-icon-btn sm" title="重命名 Key" @click="renamingKey = true; renameDraft = keyDetail.key">
                  <Pencil :size="12" />
                </button>
                <button class="ide-icon-btn sm" title="刷新该 Key" @click="selectKey(keyDetail.key)">
                  <RefreshCw :size="12" />
                </button>
                <button class="ide-icon-btn sm danger" title="删除 Key (二次确认)" @click="confirmDeleteKey(keyDetail.key)">
                  <Trash2 :size="12" />
                </button>
              </div>
            </div>

            <!-- Value Body by Type -->
            <div class="flex-1 overflow-y-auto p-3 flex flex-col gap-2.5 select-text">
              <!-- STRING -->
              <template v-if="keyDetail.type === 'string'">
                <div
                  v-if="keyDetail.truncated"
                  class="px-2.5 py-1.5 rounded-[3px] bg-[#cca700]/15 border border-[#cca700]/40 fs-xs text-[#dcdcaa] shrink-0"
                >
                  大 Value 保护：当前值体积 {{ (keyDetail.length / 1024).toFixed(1) }} KB，为防止界面卡顿已安全截断前 256 KB 预览（请勿直接覆盖保存）。
                </div>
                <div class="flex items-center justify-between shrink-0 flex-wrap gap-1.5">
                  <div class="flex items-center gap-2">
                    <span class="fs-xs text-[#7a7a7a] font-mono">长度: {{ keyDetail.length }} bytes</span>
                    <div
                      v-if="keyDetail.hexVal"
                      class="flex items-center bg-[#252526] border border-[#333] rounded-[2px] p-0.5 fs-xs"
                    >
                      <button
                        class="px-2 h-[20px] rounded-[2px]"
                        :class="stringViewMode === 'decoded' ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
                        @click="stringViewMode = 'decoded'"
                      >
                        解码视图
                      </button>
                      <button
                        class="px-2 h-[20px] rounded-[2px] font-mono"
                        :class="stringViewMode === 'hex' ? 'bg-[#04395e] text-white' : 'text-[#858585] hover:text-white'"
                        @click="stringViewMode = 'hex'"
                      >
                        Hex
                      </button>
                    </div>
                  </div>
                  <div class="flex items-center gap-1.5">
                    <button
                      v-if="stringViewMode === 'decoded'"
                      class="px-2 h-[24px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] fs-xs flex items-center gap-1"
                      @click="formatJsonDraft"
                    >
                      <Braces :size="12" class="text-[#dcdcaa]" />
                      <span>格式化 JSON</span>
                    </button>
                    <button
                      v-if="stringViewMode === 'decoded'"
                      class="px-3 h-[24px] rounded-[2px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-xs flex items-center gap-1"
                      :disabled="savingVal"
                      @click="saveStringValue"
                    >
                      <Save :size="12" />
                      <span>保存修改</span>
                    </button>
                  </div>
                </div>
                <textarea
                  v-if="stringViewMode === 'decoded'"
                  v-model="stringDraft"
                  class="flex-1 w-full min-h-[260px] p-3 rounded-[3px] bg-[#141414] border border-[#2b2b2b] focus:border-[#2f71e3] font-mono fs-sm text-[#e5e5e5] outline-none resize-none"
                  spellcheck="false"
                />
                <pre
                  v-else
                  class="flex-1 w-full min-h-[260px] p-3 rounded-[3px] bg-[#141414] border border-[#2b2b2b] font-mono fs-xs text-[#9cdcfe] whitespace-pre-wrap break-all overflow-y-auto"
                >{{ keyDetail.hexVal }}</pre>
              </template>

              <!-- HASH -->
              <template v-else-if="keyDetail.type === 'hash'">
                <div class="flex items-center gap-1.5 shrink-0">
                  <input v-model="newField" class="ide-input w-[180px] font-mono fs-xs" placeholder="Field" />
                  <input v-model="newItemVal" class="ide-input flex-1 font-mono fs-xs" placeholder="Value" @keyup.enter="addHashField" />
                  <button class="px-2.5 h-[26px] rounded-[2px] bg-[#2f71e3] text-white fs-xs" @click="addHashField">HSET</button>
                </div>
                <div class="border border-[#2b2b2b] rounded-[2px] overflow-hidden">
                  <table class="w-full text-left font-mono fs-xs border-collapse">
                    <thead>
                      <tr class="bg-[#161616] border-b border-[#2b2b2b] text-[#858585]">
                        <th class="py-1.5 px-2.5 w-[220px]">Field</th>
                        <th class="py-1.5 px-2.5">Value</th>
                        <th class="py-1.5 px-2 w-[48px]"></th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-[#232323]">
                      <tr v-for="h in keyDetail.hashVal" :key="h.field" class="hover:bg-[#252526]">
                        <td class="py-1.5 px-2.5 text-[#9cdcfe] break-all">{{ h.field }}</td>
                        <td class="py-1.5 px-2.5 text-[#e5e5e5] break-all">{{ h.value }}</td>
                        <td class="py-1 px-2 text-right">
                          <button class="ide-icon-btn sm danger" title="删除字段" @click="delHashField(h.field)">
                            <Trash2 :size="11" />
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </template>

              <!-- LIST -->
              <template v-else-if="keyDetail.type === 'list'">
                <div class="flex items-center gap-1.5 shrink-0">
                  <input v-model="newItemVal" class="ide-input flex-1 font-mono fs-xs" placeholder="新元素值..." @keyup.enter="addListValue(false)" />
                  <button class="px-2.5 h-[26px] rounded-[2px] bg-[#252526] border border-[#333] fs-xs" @click="addListValue(true)">LPUSH</button>
                  <button class="px-2.5 h-[26px] rounded-[2px] bg-[#2f71e3] text-white fs-xs" @click="addListValue(false)">RPUSH</button>
                </div>
                <div class="border border-[#2b2b2b] rounded-[2px] divide-y divide-[#232323] font-mono fs-xs">
                  <div v-for="(v, i) in keyDetail.listVal" :key="i" class="px-2.5 py-1.5 flex items-center justify-between gap-2 hover:bg-[#252526]">
                    <div class="flex items-center gap-2 min-w-0">
                      <span class="text-[#7a7a7a] w-[36px] shrink-0">#{{ i }}</span>
                      <span class="text-[#e5e5e5] break-all">{{ v }}</span>
                    </div>
                    <button class="ide-icon-btn sm danger shrink-0" title="移除元素" @click="delListValue(v)">
                      <Trash2 :size="11" />
                    </button>
                  </div>
                </div>
              </template>

              <!-- SET -->
              <template v-else-if="keyDetail.type === 'set'">
                <div class="flex items-center gap-1.5 shrink-0">
                  <input v-model="newItemVal" class="ide-input flex-1 font-mono fs-xs" placeholder="新增 Set 成员..." @keyup.enter="addSetMember" />
                  <button class="px-2.5 h-[26px] rounded-[2px] bg-[#2f71e3] text-white fs-xs" @click="addSetMember">SADD</button>
                </div>
                <div class="border border-[#2b2b2b] rounded-[2px] divide-y divide-[#232323] font-mono fs-xs">
                  <div v-for="m in keyDetail.setVal" :key="m" class="px-2.5 py-1.5 flex items-center justify-between gap-2 hover:bg-[#252526]">
                    <span class="text-[#e5e5e5] break-all">{{ m }}</span>
                    <button class="ide-icon-btn sm danger shrink-0" title="移除成员" @click="delSetMember(m)">
                      <Trash2 :size="11" />
                    </button>
                  </div>
                </div>
              </template>

              <!-- ZSET -->
              <template v-else-if="keyDetail.type === 'zset'">
                <div class="flex items-center gap-1.5 shrink-0">
                  <input v-model="newItemVal" class="ide-input flex-1 font-mono fs-xs" placeholder="Member" />
                  <input v-model.number="newScore" type="number" step="0.1" class="ide-input w-[100px] font-mono fs-xs" placeholder="Score" />
                  <button class="px-2.5 h-[26px] rounded-[2px] bg-[#2f71e3] text-white fs-xs" @click="addZSetMember">ZADD</button>
                </div>
                <div class="border border-[#2b2b2b] rounded-[2px] overflow-hidden">
                  <table class="w-full text-left font-mono fs-xs border-collapse">
                    <thead>
                      <tr class="bg-[#161616] border-b border-[#2b2b2b] text-[#858585]">
                        <th class="py-1.5 px-2.5 w-[100px]">Score</th>
                        <th class="py-1.5 px-2.5">Member</th>
                        <th class="py-1.5 px-2 w-[48px]"></th>
                      </tr>
                    </thead>
                    <tbody class="divide-y divide-[#232323]">
                      <tr v-for="z in keyDetail.zsetVal" :key="z.member" class="hover:bg-[#252526]">
                        <td class="py-1.5 px-2.5 text-[#dcdcaa]">{{ z.score }}</td>
                        <td class="py-1.5 px-2.5 text-[#e5e5e5] break-all">{{ z.member }}</td>
                        <td class="py-1 px-2 text-right">
                          <button class="ide-icon-btn sm danger" title="移除成员" @click="delZSetMember(z.member)">
                            <Trash2 :size="11" />
                          </button>
                        </td>
                      </tr>
                    </tbody>
                  </table>
                </div>
              </template>
            </div>
          </template>
        </div>
      </div>

      <!-- MODE 2: Built-in Redis CLI Console -->
      <div v-else class="flex-1 flex flex-col bg-[#141414] overflow-hidden">
        <div class="flex-1 overflow-y-auto p-3 font-mono fs-sm space-y-2.5 select-text">
          <div class="text-[#7a7a85] fs-xs">
            Redis CLI 已连接至 {{ overview.targetAddr }} (db{{ activeDb }}) · 支持上下键翻历史，高危命令（DEL / FLUSHDB）会自动拦截确认。
          </div>
          <div v-for="(item, idx) in cliLogs" :key="idx" class="space-y-0.5">
            <div class="text-[#4fc1ff]">&gt; {{ item.cmd }}</div>
            <pre
              class="m-0 whitespace-pre-wrap break-all pl-3"
              :class="item.isErr ? 'text-[#f48771]' : 'text-[#d4d4d4]'"
            >{{ item.output }}</pre>
          </div>
        </div>
        <div class="p-2 border-t border-[#2b2b2b] bg-[#181818] flex items-center gap-2 shrink-0">
          <span class="font-mono fs-xs text-[#4ec9b0] shrink-0">db{{ activeDb }}&gt;</span>
          <input
            v-model="cliInput"
            type="text"
            class="ide-input flex-1 font-mono fs-sm"
            placeholder="输入 Redis 命令，如 GET mykey / INFO memory / DBSIZE..."
            @keyup.enter="submitCli"
            @keydown="onCliKeydown"
          />
          <button
            class="px-3 h-[28px] rounded-[2px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-xs flex items-center gap-1"
            :disabled="cliBusy"
            @click="submitCli"
          >
            <Send :size="12" />
            <span>执行</span>
          </button>
        </div>
      </div>
    </template>

    <!-- Create New Key Modal -->
    <NModal v-model:show="createModalOpen" :mask-closable="true">
      <div class="w-[480px] max-w-[90vw] bg-[#1e1e1e] border border-[#3c3c3c] rounded-[4px] shadow-2xl fs-sm text-[#cccccc]">
        <div class="h-[36px] px-3.5 border-b border-[#2b2b2b] flex items-center justify-between">
          <span class="font-semibold text-white">新增 Redis Key (db{{ activeDb }})</span>
          <button class="ide-icon-btn sm" @click="createModalOpen = false"><X :size="14" /></button>
        </div>
        <div class="p-4 space-y-3">
          <div class="grid grid-cols-3 gap-2">
            <div class="col-span-2">
              <label class="block fs-xs text-[#858585] mb-1">Key 名称</label>
              <input v-model="createForm.key" class="ide-input w-full font-mono" placeholder="如：mall:config:flag" />
            </div>
            <div>
              <label class="block fs-xs text-[#858585] mb-1">数据类型</label>
              <select v-model="createForm.type" class="ide-input w-full font-mono">
                <option value="string">string</option>
                <option value="hash">hash</option>
                <option value="list">list</option>
                <option value="set">set</option>
                <option value="zset">zset</option>
              </select>
            </div>
          </div>
          <div v-if="createForm.type === 'hash'">
            <label class="block fs-xs text-[#858585] mb-1">初始 Field</label>
            <input v-model="createForm.field" class="ide-input w-full font-mono" placeholder="field1" />
          </div>
          <div v-if="createForm.type === 'zset'">
            <label class="block fs-xs text-[#858585] mb-1">初始 Score</label>
            <input v-model.number="createForm.score" type="number" class="ide-input w-full font-mono" />
          </div>
          <div>
            <label class="block fs-xs text-[#858585] mb-1">值 (Value)</label>
            <textarea v-model="createForm.value" rows="4" class="w-full p-2 rounded-[2px] bg-[#141414] border border-[#3c3c3c] font-mono fs-xs text-white outline-none" />
          </div>
          <div>
            <label class="block fs-xs text-[#858585] mb-1">过期时间 TTL (秒，-1 为永久)</label>
            <input v-model.number="createForm.ttl" type="number" class="ide-input w-full font-mono" />
          </div>
        </div>
        <div class="h-[42px] px-4 border-t border-[#2b2b2b] flex items-center justify-end gap-2">
          <button class="px-3 h-[28px] rounded-[2px] border border-[#3c3c3c] fs-xs" @click="createModalOpen = false">取消</button>
          <button class="px-3.5 h-[28px] rounded-[2px] bg-[#2f71e3] text-white fs-xs" @click="submitCreateKey">创建</button>
        </div>
      </div>
    </NModal>
  </section>
</template>
