export interface Server {
  id: number
  name: string
  host: string
  port: number
  username: string
  authType: 'password' | 'key'
  hasSecret: boolean
  createdAt: string
}

export interface ServerInput {
  id: number
  name: string
  host: string
  port: number
  username: string
  authType: 'password' | 'key'
  secret: string
}

export interface ServerMetrics {
  serverId: number
  online: boolean
  cpu: number
  mem: number
  disk: number
  arch: string
  error: string
  updatedAt: string
}

export interface Project {
  id: number
  name: string
  description: string
  sortOrder: number
}

export type RoleTag = 'frontend' | 'backend' | 'db' | 'cache' | 'es' | 'mq' | 'other'

export interface ProjectContainer {
  id: number
  projectId: number
  serverId: number
  containerNameOrId: string
  roleTag: RoleTag | string
  remark: string
}

export interface ConfigBookmark {
  id: number
  projectContainerId: number
  title: string
  remotePath: string
}

export interface ContainerSummary {
  id: string
  name: string
  image: string
  state: string
  status: string
  ports: string
  created: string
  composeProject: string
}

export interface ContainerStats {
  cpuPerc: string
  memUsage: string
  memPerc: string
  netIo: string
  blockIo: string
  pids: string
  updatedAt: string
}

export interface ContainerNote {
  serverId: number
  containerName: string
  remark: string
  tags: string
  updatedAt: string
}

export interface MountSyncMapping {
  id: number
  serverId: number
  containerName: string
  remotePath: string
  localPath: string
  autoBackup: boolean
}

export interface RemoteEntry {
  name: string
  path: string
  isDir: boolean
  size: number
  mode: string
  modTime: string
}

export interface RemoteDirListing {
  dirPath: string
  entries: RemoteEntry[]
}

export interface PortMapping {
  hostIp: string
  hostPort: string
  containerPort: string
  protocol: string
}

export interface MountInfo {
  type: string
  source: string
  destination: string
  mode: string
  rw: boolean
}

export interface EnvVar {
  key: string
  value: string
  sensitive: boolean
}

export interface ContainerDetail {
  id: string
  shortId: string
  name: string
  image: string
  state: string
  running: boolean
  startedAt: string
  finishedAt: string
  restartCount: number
  pid: number
  restartPolicy: string
  ports: PortMapping[]
  mounts: MountInfo[]
  env: EnvVar[]
  networks: string[]
  ipAddress: string
}

export interface TransferProgress {
  transferId: string
  serverId: number
  targetDir: string
  label: string
  current: string
  totalFiles: number
  doneFiles: number
  totalBytes: number
  doneBytes: number
  percent: number
  status: 'uploading' | 'done' | 'error'
  error: string
  backedUp: boolean
  containerName?: string
}

export interface BatchActionResult {
  serverId: number
  containerName: string
  success: boolean
  error: string
}

export interface ImportSummary {
  servers: number
  projects: number
  containers: number
  bookmarks: number
  filePath: string
}

export interface GPUProcess {
  gpuIndex: number
  gpuUuid: string
  pid: number
  processName: string
  usedMemMb: number
  containerId: string
  containerName: string
}

export interface GPUCard {
  index: number
  uuid: string
  name: string
  util: number
  memUsedMb: number
  memTotalMb: number
  tempC: number
  processes: GPUProcess[]
}

export interface TopProcess {
  pid: number
  cpu: number
  mem: number
  rssMb: number
  command: string
  containerId: string
  containerName: string
}

export interface ContainerGPUUsage {
  gpuIndex: number
  gpuName: string
  usedMemMb: number
  memTotalMb: number
  pid: number
}

export interface HostRadar {
  serverId: number
  hasGpu: boolean
  gpus: GPUCard[]
  topProcs: TopProcess[]
  containerGpus: Record<string, ContainerGPUUsage[]>
  updatedAt: string
}

// --- LAN Team Sync ---

export interface LanSyncConfig {
  enabled: boolean
  peerName: string
  port: number
  token: string
}

export interface LanSyncStatus {
  running: boolean
  peerName: string
  port: number
  localIps: string[]
  error: string
}

export interface DiscoveredPeer {
  peerName: string
  ip: string
  port: number
  lastSeen: string
}

export interface NoteDiffItem {
  key: string
  serverId: number
  serverName: string
  serverHost: string
  serverPort: number
  containerName: string
  status: 'new' | 'conflict' | 'missing_server'
  localRemark: string
  remoteRemark: string
  localTags: string
  remoteTags: string
}

export interface RoleChangeItem {
  containerName: string
  serverHost: string
  localRole: string
  remoteRole: string
}

export interface SyncProject {
  name: string
  description: string
  containers: any[]
}

export interface ProjectDiffItem {
  projectName: string
  status: 'new' | 'conflict'
  localDesc: string
  remoteDesc: string
  localCount: number
  remoteCount: number
  addedContainers: string[]
  onlyLocalContainers: string[]
  roleChanges: RoleChangeItem[]
  unmatchedServers: string[]
  remoteProject: SyncProject
}

export interface SyncDiffResult {
  peerName: string
  peerAddr: string
  noteDiffs: NoteDiffItem[]
  projectDiffs: ProjectDiffItem[]
}

export interface NoteDecision {
  serverId: number
  containerName: string
  action: 'take_remote' | 'keep_local'
  remoteRemark: string
  remoteTags: string
}

export interface ProjectDecision {
  projectName: string
  action: 'merge_keep_local' | 'merge_take_remote' | 'keep_local'
  remoteProject: SyncProject
}

export interface ApplySyncRequest {
  notes: NoteDecision[]
  projects: ProjectDecision[]
}

export interface ApplySyncSummary {
  appliedNotes: number
  appliedProjects: number
  addedContainers: number
  addedBookmarks: number
}

// --- Redis Browser ---

export interface RedisConnSpec {
  serverId: number
  containerName: string
  hostPort: string
  containerIp: string
  username: string
  password: string
  saveAuth: boolean
}

export interface RedisDBInfo {
  index: number
  keys: number
}

export interface RedisOverview {
  connected: boolean
  authRequired: boolean
  targetAddr: string
  version: string
  usedMemory: string
  dbs: RedisDBInfo[]
  error: string
}

export interface RedisScanResult {
  keys: string[]
  nextCursor: number
  done: boolean
}

export interface RedisHashEntry {
  field: string
  value: string
}

export interface RedisZSetEntry {
  member: string
  score: number
}

export interface RedisKeyDetail {
  key: string
  type: string
  ttl: number
  length: number
  encoding: string
  truncated?: boolean
  hexVal: string
  stringVal: string
  hashVal: RedisHashEntry[]
  listVal: string[]
  setVal: string[]
  zsetVal: RedisZSetEntry[]
}

// --- Elasticsearch Browser ---

export interface ESConnSpec {
  serverId: number
  containerName: string
  hostPort: string
  containerIp: string
  scheme: string // 'http' | 'https'
  username: string
  password: string
  saveAuth: boolean
}

export interface ESIndexInfo {
  name: string
  health: string
  status: string
  docsCount: number
  storeSize: string
  storeBytes: number
  pri: string
  rep: string
}

export interface ESOverview {
  connected: boolean
  authRequired: boolean
  targetAddr: string
  scheme: string
  clusterName: string
  status: string
  version: string
  nodeCount: number
  indexCount: number
  totalDocs: number
  indices: ESIndexInfo[]
  error: string
}

export interface ESDocHit {
  id: string
  index: string
  score: number
  source: string
}

export interface ESSearchResult {
  total: number
  tookMs: number
  hits: ESDocHit[]
}

export interface ESIndexMeta {
  index: string
  mapping: string
  settings: string
}

export interface ESDSLResult {
  statusCode: number
  tookMs: number
  body: string
  truncated: boolean
}

// --- Command Snippets (Linux Manual) ---

export interface CommandSnippet {
  id: number
  title: string
  category: string
  command: string
  description: string
  createdAt?: string
  builtin?: boolean
}

// --- Transparent-Upload Disk Space Analyzer ---

export interface DiskPartitionInfo {
  filesystem: string
  fsType: string
  totalBytes: number
  usedBytes: number
  availBytes: number
  usePercent: number
  mountPoint: string
}

export interface DiskOverview {
  arch: string
  partitions: DiskPartitionInfo[]
  dockerDfOutput: string
}

export interface DiskScanPlan {
  serverId: number
  arch: string
  binaryName: string
  binarySizeBytes: number
  remoteBinPath: string
  alreadyUploaded: boolean
  targetPath: string
  execCommand: string
  cleanupCommand: string
  autoCleanup: boolean
}

export interface DiskScanRequest {
  serverId: number
  targetPath: string
  remoteBinPath: string
  topN: number
  oneFs: boolean
  autoCleanup: boolean
  forceUpload: boolean
}

export interface DiskFileEntry {
  path: string
  size: number
  modTime: string
}

export interface DiskDirNode {
  name: string
  path: string
  bytes: number
  fileCount: number
  isDir: boolean
  children?: DiskDirNode[]
}

export interface DiskScanReport {
  rootPath: string
  totalBytes: number
  totalFiles: number
  totalDirs: number
  skippedCount: number
  durationMs: number
  uploadedNow: boolean
  cleanedUp: boolean
  remoteBinPath: string
  children: DiskDirNode[]
  topFiles: DiskFileEntry[]
}

// --- Auto Update ---

export interface UpdateInfo {
  currentVersion: string
  latestVersion: string
  hasUpdate: boolean
  releaseName: string
  releaseNotes: string
  releaseUrl: string
  publishedAt: string
  assetName: string
  assetUrl: string
  assetSize: number
}

export interface UpdateProgress {
  percent: number
  downloaded: number
  total: number
  status: 'downloading' | 'applying' | 'done' | 'error'
  error: string
}

export interface SelectedTarget {
  serverId: number
  containerName: string
  projectContainerId?: number
  projectId?: number
  roleTag?: string
  remark?: string
}

export interface LogEntry {
  tsMs: number
  timeStr: string
  text: string
  raw: string
}

export interface LogTabItem {
  id: string // streamId
  serverId: number
  serverName: string
  containerName: string
  title: string
  color: string
  lines: string[]
  entries: LogEntry[]
  active: boolean
}

export interface TerminalTabItem {
  id: string // sessionId
  serverId: number
  containerName: string
  title: string
  exited: boolean
}

export interface EditorFileState {
  serverId: number
  containerName: string
  title: string
  remotePath: string
  content: string
  originalContent: string
}

import { t } from './i18n'

export const ROLE_META: Record<string, { short: string; label: string; color: string; bg: string }> = {
  frontend: { short: '前端', label: '前端 (Nginx/Web)', color: '#4fc1ff', bg: 'rgba(79,193,255,0.16)' },
  backend:  { short: '后端', label: '后端 (Java/Go)',  color: '#4ec9b0', bg: 'rgba(78,201,176,0.16)' },
  db:       { short: '数据', label: '数据库 (MySQL/PG)', color: '#dcdcaa', bg: 'rgba(220,220,170,0.16)' },
  cache:    { short: '缓存', label: '缓存 (Redis)',     color: '#f48771', bg: 'rgba(244,135,113,0.16)' },
  es:       { short: '检索', label: '检索 (ES/向量库)', color: '#c586c0', bg: 'rgba(197,134,192,0.16)' },
  mq:       { short: '队列', label: '消息队列 (MQ)',    color: '#ce9178', bg: 'rgba(206,145,120,0.16)' },
  other:    { short: '其他', label: '其他组件',          color: '#9cdcfe', bg: 'rgba(156,220,254,0.14)' },
}

export function getRoleMeta(tag?: string) {
  const key = tag && ROLE_META[tag] ? tag : 'other'
  const base = ROLE_META[key]
  return {
    ...base,
    short: t(`role.${key}`),
  }
}
