<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { NModal } from 'naive-ui'
import {
  BookOpen,
  Copy,
  Plus,
  Search,
  Terminal,
  Trash2,
  X,
} from 'lucide-vue-next'
import { api } from '../api'
import type { CommandSnippet } from '../types'

const props = defineProps<{
  show: boolean
  hasActiveTerminal: boolean
}>()

const emit = defineEmits<{
  (e: 'update:show', v: boolean): void
  (e: 'send-to-terminal', cmd: string): void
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

const BUILTIN_SNIPPETS: CommandSnippet[] = [
  // 网络排障
  { id: -1, category: 'network', builtin: true, title: '查看所有监听端口与对应进程 (ss)', command: 'ss -tulpn', description: '比 netstat 更快的端口排查，查看占用端口的 PID 和进程名' },
  { id: -2, category: 'network', builtin: true, title: '按连接状态统计 TCP 连接数', command: "ss -ant | awk 'NR>1 {print $1}' | sort | uniq -c | sort -rn", description: '快速排查 TIME_WAIT / CLOSE_WAIT 暴涨问题' },
  { id: -3, category: 'network', builtin: true, title: '测试目标 IP:端口 连通性与耗时', command: 'curl -Iv --connect-timeout 3 http://127.0.0.1:8080/health', description: '检查 HTTP 握手、响应头及超时' },
  { id: -4, category: 'network', builtin: true, title: '抓包排查指定端口 HTTP/TCP 流量', command: 'tcpdump -i any port 8080 -nn -A -c 50', description: '抓取 50 个经过 8080 端口的数据包并打印 ASCII' },
  // 磁盘与 IO
  { id: -5, category: 'disk', builtin: true, title: '查看磁盘分区与 inode 使用率', command: 'df -hT && df -ih', description: '排查磁盘满或 inode 耗尽导致无法写入' },
  { id: -6, category: 'disk', builtin: true, title: '查找当前目录下占用最大的 Top 15 目录', command: 'du -h --max-depth=1 2>/dev/null | sort -hr | head -n 15', description: '快速定位磁盘暴涨的罪魁祸首目录' },
  { id: -7, category: 'disk', builtin: true, title: '查找已删除但仍被进程占用未释放的大文件', command: 'lsof +L1 | sort -k7 -rn | head -n 20', description: '解决 rm 删除大日志后 df 空间不释放的经典问题' },
  // 进程与内存
  { id: -8, category: 'process', builtin: true, title: '按内存占用排序 Top 15 进程', command: 'ps aux --sort=-%mem | head -n 16', description: '快速定位内存泄漏或 OOM 嫌疑进程' },
  { id: -9, category: 'process', builtin: true, title: '按 CPU 占用排序 Top 15 进程', command: 'ps aux --sort=-%cpu | head -n 16', description: '快速定位 CPU 飙高进程' },
  { id: -10, category: 'process', builtin: true, title: '查看内核 OOM Killer 历史记录', command: 'dmesg -T | grep -i -E "oom|killed process" | tail -n 30', description: '确认容器或 Java 进程是否被 Linux OOM 强杀' },
  // Docker 运维
  { id: -11, category: 'docker', builtin: true, title: '查看 Docker 磁盘占用明细 (镜像/容器/卷)', command: 'docker system df -v', description: '查看各镜像、悬空镜像、卷及日志占用的具体空间' },
  { id: -12, category: 'docker', builtin: true, title: '查找占用磁盘最大的容器日志文件', command: 'du -sh /var/lib/docker/containers/*/*-json.log 2>/dev/null | sort -hr | head -n 15', description: '定位未配置 log-opt 导致单日志几十 GB 的容器' },
  { id: -13, category: 'docker', builtin: true, title: '查看所有容器实时资源占用快照', command: 'docker stats --no-stream --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}\t{{.NetIO}}\t{{.PIDs}}"', description: '一次性输出所有容器 CPU/内存/网络/线程数' },
  { id: -14, category: 'docker', builtin: true, title: '查看容器退出码与 OOM 状态', command: 'docker inspect --format "{{.Name}} State={{.State.Status}} ExitCode={{.State.ExitCode}} OOMKilled={{.State.OOMKilled}}" $(docker ps -aq)', description: '批量检查异常退出的容器是否因内存溢出被杀' },
  // Java / JVM
  { id: -15, category: 'jvm', builtin: true, title: '查找 Java 进程中 CPU 最高的线程栈', command: 'top -Hp <PID> -b -n 1 | head -n 20', description: '先找最耗 CPU 的线程 TID，再转为 16 进制去 jstack 中搜索' },
  { id: -16, category: 'jvm', builtin: true, title: '实时观察 JVM GC 频率与堆内存变化', command: 'jstat -gcutil <PID> 1000 10', description: '每秒输出一次 Eden/Old/Meta/FGC 统计，共 10 次' },
  { id: -17, category: 'jvm', builtin: true, title: '导出线程死锁与线程堆栈快照', command: 'jstack -l <PID> > /tmp/jstack_$(date +%H%M%S).txt', description: '排查接口卡死、线程池打满或死锁' },
  // 日志检索
  { id: -18, category: 'logs', builtin: true, title: '检索报错及前后 10 行上下文', command: 'grep -n -C 10 -i "Exception\\|ERROR" app.log | tail -n 100', description: '带行号与上下文快速定位异常堆栈' },
  { id: -19, category: 'logs', builtin: true, title: '统计 Nginx 访问日志中耗时最慢或 5xx 最多接口', command: "awk '$9 ~ /^5/ {print $7}' access.log | sort | uniq -c | sort -rn | head -n 20", description: '按 5xx 状态码聚合排名前 20 的故障 URL' },
  { id: -20, category: 'logs', builtin: true, title: '重载 Nginx 配置前校验语法', command: 'nginx -t && nginx -s reload', description: '修改 nginx.conf 后安全热重载，语法有误自动中止' },
]

const CATEGORIES = [
  { key: 'all', label: '全部' },
  { key: 'network', label: '网络排障' },
  { key: 'disk', label: '磁盘与IO' },
  { key: 'process', label: '进程与内存' },
  { key: 'docker', label: 'Docker' },
  { key: 'jvm', label: 'Java / JVM' },
  { key: 'logs', label: '日志与Nginx' },
  { key: 'custom', label: '我的收藏' },
]

const activeCat = ref('all')
const query = ref('')
const userSnippets = ref<CommandSnippet[]>([])
const showAddForm = ref(false)
const newForm = ref({ title: '', category: 'custom', command: '', description: '' })

async function loadUserSnippets() {
  try {
    userSnippets.value = (await api.listSnippets()) || []
  } catch {
    userSnippets.value = []
  }
}

const allSnippets = computed(() => [...userSnippets.value, ...BUILTIN_SNIPPETS])

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  return allSnippets.value.filter((s) => {
    if (activeCat.value !== 'all') {
      if (activeCat.value === 'custom') {
        if (s.builtin) return false
      } else if (s.category !== activeCat.value) {
        return false
      }
    }
    if (!q) return true
    return (
      s.title.toLowerCase().includes(q) ||
      s.command.toLowerCase().includes(q) ||
      s.description.toLowerCase().includes(q)
    )
  })
})

async function saveNewSnippet() {
  if (!newForm.value.title.trim() || !newForm.value.command.trim()) {
    emit('notify', '请填写标题和命令内容')
    return
  }
  try {
    await api.saveSnippet({
      id: 0,
      title: newForm.value.title.trim(),
      category: newForm.value.category,
      command: newForm.value.command.trim(),
      description: newForm.value.description.trim(),
    })
    newForm.value = { title: '', category: 'custom', command: '', description: '' }
    showAddForm.value = false
    await loadUserSnippets()
    emit('notify', '快捷命令已保存')
  } catch (err: any) {
    emit('notify', `保存失败: ${err}`)
  }
}

function confirmDelete(sn: CommandSnippet) {
  emit('request-confirm', {
    title: '删除自定义命令',
    message: `确定要删除快捷命令「${sn.title}」吗？`,
    detail: sn.command,
    confirmText: '确认删除',
    danger: true,
    forceConfirm: true,
    onConfirm: async () => {
      await api.deleteSnippet(sn.id)
      await loadUserSnippets()
      emit('notify', '已删除快捷命令')
    },
  })
}

watch(
  () => props.show,
  (v) => {
    if (v) void loadUserSnippets()
  }
)

onMounted(() => {
  if (props.show) void loadUserSnippets()
})
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    title="Linux / Docker 排障命令手册 (Snippets)"
    style="width: 820px; max-width: 95vw"
    @update:show="emit('update:show', $event)"
  >
    <div class="space-y-3">
      <!-- Search & Add Bar -->
      <div class="flex items-center gap-2">
        <div class="relative flex-1 flex items-center">
          <Search :size="13" class="absolute left-2.5 text-[#858585] pointer-events-none" />
          <input
            v-model="query"
            type="text"
            class="ide-input w-full pl-8 pr-2 fs-xs"
            placeholder="搜索命令、场景或关键词 (如 端口 / OOM / 磁盘 / jstack / nginx)..."
          />
        </div>
        <button
          class="px-3 h-[28px] rounded-[3px] bg-[#2f71e3] hover:bg-[#3f80f0] text-white fs-xs flex items-center gap-1 shrink-0"
          @click="showAddForm = !showAddForm"
        >
          <component :is="showAddForm ? X : Plus" :size="13" />
          <span>{{ showAddForm ? '收起' : '新增自定义命令' }}</span>
        </button>
      </div>

      <!-- Add Form -->
      <div v-if="showAddForm" class="p-3 rounded-[4px] bg-[#161616] border border-[#2f71e3]/50 space-y-2">
        <div class="grid grid-cols-3 gap-2">
          <input v-model="newForm.title" class="ide-input col-span-2 fs-xs" placeholder="命令标题（如：查看 Java 服务内存）" />
          <select v-model="newForm.category" class="ide-input fs-xs">
            <option value="custom">我的收藏</option>
            <option value="network">网络排障</option>
            <option value="disk">磁盘与IO</option>
            <option value="process">进程与内存</option>
            <option value="docker">Docker</option>
            <option value="jvm">Java / JVM</option>
            <option value="logs">日志与Nginx</option>
          </select>
        </div>
        <input v-model="newForm.command" class="ide-input w-full font-mono fs-xs" placeholder="命令内容（支持管道符）" />
        <div class="flex items-center gap-2">
          <input v-model="newForm.description" class="ide-input flex-1 fs-xs" placeholder="用途说明（可选）" />
          <button
            class="px-3.5 h-[28px] rounded-[3px] bg-[#1f5c35] hover:bg-[#267041] text-white fs-xs font-medium"
            @click="saveNewSnippet"
          >
            保存命令
          </button>
        </div>
      </div>

      <!-- Category Tabs -->
      <div class="flex items-center gap-1 flex-wrap">
        <button
          v-for="cat in CATEGORIES"
          :key="cat.key"
          class="px-2.5 h-[24px] rounded-[3px] fs-xs border transition-colors"
          :class="
            activeCat === cat.key
              ? 'bg-[#04395e] border-[#2f71e3] text-white'
              : 'bg-[#252526] border-[#333] text-[#999] hover:text-white'
          "
          @click="activeCat = cat.key"
        >
          {{ cat.label }}
        </button>
      </div>

      <!-- Snippets List -->
      <div class="space-y-2 max-h-[440px] overflow-y-auto pr-1">
        <div v-if="filtered.length === 0" class="p-6 text-center fs-xs text-[#6e6e6e]">
          没有匹配的命令
        </div>
        <div
          v-for="sn in filtered"
          :key="sn.id"
          class="p-2.5 rounded-[4px] bg-[#181818] border border-[#2b2b2b] hover:border-[#3c3c3c] space-y-1.5"
        >
          <div class="flex items-center justify-between gap-2">
            <div class="flex items-center gap-2 min-w-0">
              <BookOpen :size="13" class="text-[#4ec9b0] shrink-0" />
              <span class="font-medium fs-xs text-[#e5e5e5] truncate">{{ sn.title }}</span>
              <span
                v-if="!sn.builtin"
                class="px-1.5 py-0.5 rounded-[2px] bg-[#2f71e3]/20 text-[#4fc1ff] text-[10px]"
              >
                自定义
              </span>
            </div>
            <div class="flex items-center gap-1 shrink-0">
              <button
                class="px-2 h-[22px] rounded-[2px] bg-[#252526] hover:bg-[#2a2d2e] border border-[#333] text-[11px] text-[#cccccc] flex items-center gap-1"
                @click="api.copyText(sn.command); emit('notify', `已复制：${sn.title}`)"
              >
                <Copy :size="11" />
                <span>复制</span>
              </button>
              <button
                class="px-2 h-[22px] rounded-[2px] border text-[11px] flex items-center gap-1"
                :class="
                  hasActiveTerminal
                    ? 'bg-[#1f5c35] hover:bg-[#267041] border-[#2e854e] text-white'
                    : 'bg-[#252526] border-[#333] text-[#666] cursor-not-allowed'
                "
                :disabled="!hasActiveTerminal"
                :title="hasActiveTerminal ? '填入当前激活终端（不自动回车，安全确认后执行）' : '请先打开一个 SSH 终端'"
                @click="emit('send-to-terminal', sn.command); emit('update:show', false)"
              >
                <Terminal :size="11" />
                <span>填入终端</span>
              </button>
              <button
                v-if="!sn.builtin"
                class="ide-icon-btn sm danger"
                title="删除自定义命令"
                @click="confirmDelete(sn)"
              >
                <Trash2 :size="11" />
              </button>
            </div>
          </div>

          <pre class="px-2.5 py-1.5 rounded-[3px] bg-[#121212] border border-[#242424] font-mono fs-xs text-[#dcdcaa] overflow-x-auto select-text">{{ sn.command }}</pre>
          <div v-if="sn.description" class="fs-xs text-[#858585]">{{ sn.description }}</div>
        </div>
      </div>
    </div>
  </NModal>
</template>
