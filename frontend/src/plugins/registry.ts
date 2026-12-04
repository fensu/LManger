import { reactive } from 'vue'

export type PluginId =
  | 'redis-browser'
  | 'es-browser'
  | 'multi-logs'
  | 'linux-manual'
  | 'disk-analyzer'
  | 'mysql-browser'
  | 'mq-browser'
  | 'ssh-bastion'

export interface PluginManifest {
  id: PluginId
  name: string
  description: string
  version: string
  category: 'middleware' | 'ops' | 'network'
  bundled: boolean // true = included in Full bundle; false = future downloadable sidecar
  sizeHint: string
  status: 'installed' | 'coming_soon'
}

export const PLUGIN_CATALOG: PluginManifest[] = [
  {
    id: 'redis-browser',
    name: 'Redis 数据浏览器',
    description: 'Tiny RDM 风格双栏浏览器：SSH 隧道直连、树状 Key、Java 序列化自动解码、GZIP/Hex、CLI 控制台。',
    version: '1.2.0',
    category: 'middleware',
    bundled: true,
    sizeHint: '内置 (~1.1 MB)',
    status: 'installed',
  },
  {
    id: 'es-browser',
    name: 'Elasticsearch 浏览器',
    description: '零额外依赖 SSH 隧道直连 ES 集群：索引健康与统计、分页文档检索、Mapping/Settings、Kibana 风格 DSL 控制台。',
    version: '1.0.0',
    category: 'middleware',
    bundled: true,
    sizeHint: '内置 (~0 KB 零依赖)',
    status: 'installed',
  },
  {
    id: 'multi-logs',
    name: '跨服多容器聚合日志',
    description: '同时追踪多台服务器的多个容器日志，支持并列分屏、RFC3339 精确时间线对齐合并、正则高亮与 .log 一键导出。',
    version: '1.0.0',
    category: 'ops',
    bundled: true,
    sizeHint: '内置 (~0 KB)',
    status: 'installed',
  },
  {
    id: 'linux-manual',
    name: 'Linux 排障命令手册',
    description: '内置网络、磁盘、内存、Docker、JVM、日志高频排障命令库，支持自定义收藏与一键填入当前终端。',
    version: '1.0.0',
    category: 'ops',
    bundled: true,
    sizeHint: '内置 (~0 KB)',
    status: 'installed',
  },
  {
    id: 'disk-analyzer',
    name: '磁盘空间分析器 (lmanger-du)',
    description: '透明上传 8 协程并发 Linux 扫描器（amd64/arm64），Inode 硬链接去重、占比条下钻、Top 50 大文件榜与扫完自动清理。',
    version: '1.0.0',
    category: 'ops',
    bundled: true,
    sizeHint: '内置 (~1.6 MB 双架构)',
    status: 'installed',
  },
  {
    id: 'ssh-bastion',
    name: 'SSH 多级跳板机 (ProxyJump)',
    description: '支持通过公网中转机直连隔离内网服务器，SFTP 拖拽/终端/Redis/ES 全链路透明穿透。',
    version: '0.1.0',
    category: 'network',
    bundled: false,
    sizeHint: '规划中 (核心原生)',
    status: 'coming_soon',
  },
  {
    id: 'mysql-browser',
    name: 'MySQL / PostgreSQL 轻量浏览器',
    description: '独立外置插件包（按需下载，不增大主程序体积）：库表结构、只读 SQL 查询、导出 CSV。',
    version: '0.1.0',
    category: 'middleware',
    bundled: false,
    sizeHint: '外置扩展 (~3.5 MB)',
    status: 'coming_soon',
  },
  {
    id: 'mq-browser',
    name: 'Kafka / RabbitMQ 队列洞察',
    description: '独立外置插件包（按需下载）：Topic / Queue 积压监控、最新消息消费预览。',
    version: '0.1.0',
    category: 'middleware',
    bundled: false,
    sizeHint: '外置扩展 (~2.8 MB)',
    status: 'coming_soon',
  },
]

const STORAGE_KEY = 'lmanger.plugins.enabled.v1'

function loadEnabledState(): Record<string, boolean> {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) {
      return JSON.parse(raw)
    }
  } catch {
    // ignore
  }
  return {
    'redis-browser': true,
    'es-browser': true,
    'multi-logs': true,
    'linux-manual': true,
  }
}

export const pluginEnabledMap = reactive<Record<string, boolean>>(loadEnabledState())

export function isPluginEnabled(id: PluginId): boolean {
  const meta = PLUGIN_CATALOG.find((p) => p.id === id)
  if (!meta || meta.status !== 'installed') return false
  return pluginEnabledMap[id] !== false
}

export function togglePlugin(id: PluginId) {
  pluginEnabledMap[id] = !isPluginEnabled(id)
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(pluginEnabledMap))
  } catch {
    // ignore
  }
}
