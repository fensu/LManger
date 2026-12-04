import type {
  ApplySyncRequest,
  ApplySyncSummary,
  BatchActionResult,
  CommandSnippet,
  ConfigBookmark,
  ContainerDetail,
  ContainerNote,
  ContainerStats,
  ContainerSummary,
  DiscoveredPeer,
  DiskOverview,
  DiskScanPlan,
  DiskScanReport,
  DiskScanRequest,
  ESConnSpec,
  ESDSLResult,
  ESIndexMeta,
  ESOverview,
  ESSearchResult,
  HostRadar,
  ImportSummary,
  LanSyncConfig,
  LanSyncStatus,
  MountSyncMapping,
  Project,
  ProjectContainer,
  RedisConnSpec,
  RedisKeyDetail,
  RedisOverview,
  RedisScanResult,
  RemoteDirListing,
  Server,
  ServerInput,
  ServerMetrics,
  SyncDiffResult,
  UpdateInfo,
} from './types'
import {
  ClipboardSetText,
  EventsOff,
  EventsOn,
  OnFileDrop,
  OnFileDropOff,
} from '../wailsjs/runtime/runtime'

declare global {
  interface Window {
    go: {
      main: {
        App: {
          ProbeAllServers(): Promise<ServerMetrics[]>
          ListServers(): Promise<Server[]>
          SaveServer(input: ServerInput): Promise<number>
          DeleteServer(id: number): Promise<void>
          TestServerConnection(input: ServerInput): Promise<void>
          GetConnectedServerCount(): Promise<number>
          PickPrivateKeyFile(): Promise<string>

          ListProjects(): Promise<Project[]>
          SaveProject(p: Project): Promise<number>
          DeleteProject(id: number): Promise<void>

          ListProjectContainers(projectId: number): Promise<ProjectContainer[]>
          AddProjectContainer(pc: ProjectContainer): Promise<number>
          UpdateProjectContainer(pc: ProjectContainer): Promise<void>
          RemoveProjectContainer(id: number): Promise<void>

          ListBookmarks(projectContainerId: number): Promise<ConfigBookmark[]>
          CreateBookmark(b: ConfigBookmark): Promise<number>
          DeleteBookmark(id: number): Promise<void>

          ListServerContainers(serverId: number): Promise<ContainerSummary[]>
          ListServerContainersCached(serverId: number, forceRefresh: boolean): Promise<ContainerSummary[]>
          GetHostRadar(serverId: number): Promise<HostRadar>
          InspectContainer(serverId: number, containerNameOrId: string): Promise<ContainerDetail>
          GetContainerStats(serverId: number, containerNameOrId: string): Promise<ContainerStats>
          ListContainerNotes(serverId: number): Promise<ContainerNote[]>
          SaveContainerNote(n: ContainerNote): Promise<void>
          ListMountMappings(serverId: number, containerName: string): Promise<MountSyncMapping[]>
          SaveMountMapping(m: MountSyncMapping): Promise<void>
          DeleteMountMapping(serverId: number, containerName: string, remotePath: string): Promise<void>
          PickSingleLocalFile(): Promise<string>
          ControlContainer(serverId: number, containerNameOrId: string, action: string): Promise<void>
          BatchControlProjectContainers(projectId: number, roleTag: string, action: string): Promise<BatchActionResult[]>
          StartLogStream(serverId: number, containerNameOrId: string, tail: number): Promise<string>
          StopLogStream(streamId: string): Promise<void>

          ListRemoteDir(serverId: number, remotePath: string): Promise<RemoteDirListing>
          MakeRemoteDir(serverId: number, remotePath: string): Promise<void>
          RenameRemotePath(serverId: number, oldPath: string, newPath: string): Promise<void>
          DeleteRemotePath(serverId: number, remotePath: string): Promise<void>
          DownloadRemoteFile(serverId: number, remotePath: string): Promise<string>
          ReadRemoteFile(serverId: number, remotePath: string): Promise<string>
          WriteRemoteFile(serverId: number, remotePath: string, content: string): Promise<void>
          UploadLocalPaths(serverId: number, localPaths: string[], remoteDir: string, backup: boolean): Promise<string>
          PickLocalFiles(): Promise<string[]>
          PickLocalDirectory(): Promise<string>

          StartTerminal(serverId: number, containerName: string, cols: number, rows: number): Promise<string>
          StartHostTerminalAtPath(serverId: number, targetPath: string, cols: number, rows: number): Promise<string>
          TerminalWrite(sessionId: string, data: string): Promise<void>
          TerminalResize(sessionId: string, cols: number, rows: number): Promise<void>
          TerminalClose(sessionId: string): Promise<void>
          OpenExternalTerminal(serverId: number, containerName: string): Promise<void>
          OpenBrowserURL(url: string): Promise<void>
          ExportConfig(passphrase: string): Promise<string>
          ImportConfig(passphrase: string, replaceExisting: boolean): Promise<ImportSummary | null>
          ConfigureLanSync(cfg: LanSyncConfig): Promise<LanSyncStatus>
          GetLanSyncStatus(): Promise<LanSyncStatus>
          ListLanSyncPeers(): Promise<DiscoveredPeer[]>
          FetchLanSyncDiff(peerAddr: string, token: string): Promise<SyncDiffResult>
          ApplyLanSyncDecisions(req: ApplySyncRequest): Promise<ApplySyncSummary>

          RedisGetOverview(spec: RedisConnSpec): Promise<RedisOverview>
          RedisSaveCredential(serverId: number, containerName: string, username: string, password: string): Promise<void>
          RedisScanKeys(spec: RedisConnSpec, dbIdx: number, pattern: string, cursor: number, count: number): Promise<RedisScanResult>
          RedisGetKeyValue(spec: RedisConnSpec, dbIdx: number, key: string): Promise<RedisKeyDetail>
          RedisSetString(spec: RedisConnSpec, dbIdx: number, key: string, value: string, ttlSec: number): Promise<void>
          RedisCreateKey(spec: RedisConnSpec, dbIdx: number, key: string, keyType: string, value: string, field: string, score: number, ttlSec: number): Promise<void>
          RedisSetTTL(spec: RedisConnSpec, dbIdx: number, key: string, ttlSec: number): Promise<void>
          RedisRenameKey(spec: RedisConnSpec, dbIdx: number, oldKey: string, newKey: string): Promise<void>
          RedisDeleteKey(spec: RedisConnSpec, dbIdx: number, key: string): Promise<void>
          RedisHashSetField(spec: RedisConnSpec, dbIdx: number, key: string, field: string, value: string): Promise<void>
          RedisHashDelField(spec: RedisConnSpec, dbIdx: number, key: string, field: string): Promise<void>
          RedisListPush(spec: RedisConnSpec, dbIdx: number, key: string, value: string, head: boolean): Promise<void>
          RedisListSetIndex(spec: RedisConnSpec, dbIdx: number, key: string, index: number, value: string): Promise<void>
          RedisListRemoveValue(spec: RedisConnSpec, dbIdx: number, key: string, value: string): Promise<void>
          RedisSetAddMember(spec: RedisConnSpec, dbIdx: number, key: string, member: string): Promise<void>
          RedisSetRemMember(spec: RedisConnSpec, dbIdx: number, key: string, member: string): Promise<void>
          RedisZSetAddMember(spec: RedisConnSpec, dbIdx: number, key: string, member: string, score: number): Promise<void>
          RedisZSetRemMember(spec: RedisConnSpec, dbIdx: number, key: string, member: string): Promise<void>
          RedisExecCommand(spec: RedisConnSpec, dbIdx: number, cmdLine: string): Promise<string>

          GetAppVersion(): Promise<string>
          CheckForUpdate(): Promise<UpdateInfo>
          DownloadAndApplyUpdate(assetUrl: string, assetName: string): Promise<void>

          ESGetOverview(spec: ESConnSpec): Promise<ESOverview>
          ESSearchDocs(spec: ESConnSpec, index: string, query: string, from: number, size: number): Promise<ESSearchResult>
          ESGetIndexMeta(spec: ESConnSpec, index: string): Promise<ESIndexMeta>
          ESExecuteDSL(spec: ESConnSpec, method: string, path: string, body: string): Promise<ESDSLResult>

          ListSnippets(): Promise<CommandSnippet[]>
          SaveSnippet(sn: CommandSnippet): Promise<number>
          DeleteSnippet(id: number): Promise<void>
          ExportLogsToFile(defaultFilename: string, content: string): Promise<string>
          QuitApp(): Promise<void>

          DiskGetOverview(serverId: number): Promise<DiskOverview>
          DiskPreparePlan(serverId: number, targetPath: string, remoteBinPath: string, topN: number, oneFs: boolean, autoCleanup: boolean): Promise<DiskScanPlan>
          DiskExecuteScan(req: DiskScanRequest): Promise<DiskScanReport>
        }
      }
    }
  }
}

const app = () => window.go.main.App

export const api = {
  probeAllServers: () => app().ProbeAllServers(),
  listServers: () => app().ListServers(),
  saveServer: (input: ServerInput) => app().SaveServer(input),
  deleteServer: (id: number) => app().DeleteServer(id),
  testServerConnection: (input: ServerInput) => app().TestServerConnection(input),
  getConnectedServerCount: () => app().GetConnectedServerCount(),
  pickPrivateKeyFile: () => app().PickPrivateKeyFile(),

  listProjects: () => app().ListProjects(),
  saveProject: (p: Project) => app().SaveProject(p),
  deleteProject: (id: number) => app().DeleteProject(id),

  listProjectContainers: (projectId: number) => app().ListProjectContainers(projectId),
  addProjectContainer: (pc: ProjectContainer) => app().AddProjectContainer(pc),
  updateProjectContainer: (pc: ProjectContainer) => app().UpdateProjectContainer(pc),
  removeProjectContainer: (id: number) => app().RemoveProjectContainer(id),

  listBookmarks: (projectContainerId: number) => app().ListBookmarks(projectContainerId),
  createBookmark: (b: ConfigBookmark) => app().CreateBookmark(b),
  deleteBookmark: (id: number) => app().DeleteBookmark(id),

  listServerContainers: (serverId: number) => app().ListServerContainers(serverId),
  listServerContainersCached: (serverId: number, forceRefresh = false) =>
    app().ListServerContainersCached(serverId, forceRefresh),
  getHostRadar: (serverId: number) => app().GetHostRadar(serverId),
  inspectContainer: (serverId: number, target: string) => app().InspectContainer(serverId, target),
  getContainerStats: (serverId: number, target: string) => app().GetContainerStats(serverId, target),
  listContainerNotes: (serverId = 0) => app().ListContainerNotes(serverId),
  saveContainerNote: (n: ContainerNote) => app().SaveContainerNote(n),
  listMountMappings: (serverId: number, containerName: string) =>
    app().ListMountMappings(serverId, containerName),
  saveMountMapping: (m: MountSyncMapping) => app().SaveMountMapping(m),
  deleteMountMapping: (serverId: number, containerName: string, remotePath: string) =>
    app().DeleteMountMapping(serverId, containerName, remotePath),
  pickSingleLocalFile: () => app().PickSingleLocalFile(),
  controlContainer: (serverId: number, target: string, action: 'start' | 'stop' | 'restart') =>
    app().ControlContainer(serverId, target, action),
  batchControlProject: (projectId: number, roleTag: string, action: 'start' | 'stop' | 'restart') =>
    app().BatchControlProjectContainers(projectId, roleTag, action),
  startLogStream: (serverId: number, target: string, tail = 300) =>
    app().StartLogStream(serverId, target, tail),
  stopLogStream: (streamId: string) => app().StopLogStream(streamId),

  listRemoteDir: (serverId: number, remotePath: string) => app().ListRemoteDir(serverId, remotePath),
  makeRemoteDir: (serverId: number, remotePath: string) => app().MakeRemoteDir(serverId, remotePath),
  renameRemotePath: (serverId: number, oldPath: string, newPath: string) =>
    app().RenameRemotePath(serverId, oldPath, newPath),
  deleteRemotePath: (serverId: number, remotePath: string) => app().DeleteRemotePath(serverId, remotePath),
  downloadRemoteFile: (serverId: number, remotePath: string) => app().DownloadRemoteFile(serverId, remotePath),
  readRemoteFile: (serverId: number, remotePath: string) => app().ReadRemoteFile(serverId, remotePath),
  writeRemoteFile: (serverId: number, remotePath: string, content: string) =>
    app().WriteRemoteFile(serverId, remotePath, content),
  uploadLocalPaths: (serverId: number, localPaths: string[], remoteDir: string, backup: boolean) =>
    app().UploadLocalPaths(serverId, localPaths, remoteDir, backup),
  pickLocalFiles: () => app().PickLocalFiles(),
  pickLocalDirectory: () => app().PickLocalDirectory(),

  startTerminal: (serverId: number, containerName: string, cols: number, rows: number) =>
    app().StartTerminal(serverId, containerName, cols, rows),
  startHostTerminalAtPath: (serverId: number, targetPath: string, cols: number, rows: number) =>
    app().StartHostTerminalAtPath(serverId, targetPath, cols, rows),
  terminalWrite: (sessionId: string, data: string) => app().TerminalWrite(sessionId, data),
  terminalResize: (sessionId: string, cols: number, rows: number) => app().TerminalResize(sessionId, cols, rows),
  terminalClose: (sessionId: string) => app().TerminalClose(sessionId),
  openExternalTerminal: (serverId: number, containerName: string) =>
    app().OpenExternalTerminal(serverId, containerName),
  openBrowserURL: (url: string) => app().OpenBrowserURL(url),
  exportConfig: (passphrase: string) => app().ExportConfig(passphrase),
  importConfig: (passphrase: string, replaceExisting: boolean) =>
    app().ImportConfig(passphrase, replaceExisting),
  configureLanSync: (cfg: LanSyncConfig) => app().ConfigureLanSync(cfg),
  getLanSyncStatus: () => app().GetLanSyncStatus(),
  listLanSyncPeers: () => app().ListLanSyncPeers(),
  fetchLanSyncDiff: (peerAddr: string, token: string) => app().FetchLanSyncDiff(peerAddr, token),
  applyLanSyncDecisions: (req: ApplySyncRequest) => app().ApplyLanSyncDecisions(req),

  redisGetOverview: (spec: RedisConnSpec) => app().RedisGetOverview(spec),
  redisSaveCredential: (serverId: number, containerName: string, username: string, password: string) =>
    app().RedisSaveCredential(serverId, containerName, username, password),
  redisScanKeys: (spec: RedisConnSpec, dbIdx: number, pattern: string, cursor: number, count = 200) =>
    app().RedisScanKeys(spec, dbIdx, pattern, cursor, count),
  redisGetKeyValue: (spec: RedisConnSpec, dbIdx: number, key: string) =>
    app().RedisGetKeyValue(spec, dbIdx, key),
  redisSetString: (spec: RedisConnSpec, dbIdx: number, key: string, value: string, ttlSec = -99) =>
    app().RedisSetString(spec, dbIdx, key, value, ttlSec),
  redisCreateKey: (spec: RedisConnSpec, dbIdx: number, key: string, keyType: string, value: string, field: string, score: number, ttlSec: number) =>
    app().RedisCreateKey(spec, dbIdx, key, keyType, value, field, score, ttlSec),
  redisSetTTL: (spec: RedisConnSpec, dbIdx: number, key: string, ttlSec: number) =>
    app().RedisSetTTL(spec, dbIdx, key, ttlSec),
  redisRenameKey: (spec: RedisConnSpec, dbIdx: number, oldKey: string, newKey: string) =>
    app().RedisRenameKey(spec, dbIdx, oldKey, newKey),
  redisDeleteKey: (spec: RedisConnSpec, dbIdx: number, key: string) =>
    app().RedisDeleteKey(spec, dbIdx, key),
  redisHashSetField: (spec: RedisConnSpec, dbIdx: number, key: string, field: string, value: string) =>
    app().RedisHashSetField(spec, dbIdx, key, field, value),
  redisHashDelField: (spec: RedisConnSpec, dbIdx: number, key: string, field: string) =>
    app().RedisHashDelField(spec, dbIdx, key, field),
  redisListPush: (spec: RedisConnSpec, dbIdx: number, key: string, value: string, head = false) =>
    app().RedisListPush(spec, dbIdx, key, value, head),
  redisListSetIndex: (spec: RedisConnSpec, dbIdx: number, key: string, index: number, value: string) =>
    app().RedisListSetIndex(spec, dbIdx, key, index, value),
  redisListRemoveValue: (spec: RedisConnSpec, dbIdx: number, key: string, value: string) =>
    app().RedisListRemoveValue(spec, dbIdx, key, value),
  redisSetAddMember: (spec: RedisConnSpec, dbIdx: number, key: string, member: string) =>
    app().RedisSetAddMember(spec, dbIdx, key, member),
  redisSetRemMember: (spec: RedisConnSpec, dbIdx: number, key: string, member: string) =>
    app().RedisSetRemMember(spec, dbIdx, key, member),
  redisZSetAddMember: (spec: RedisConnSpec, dbIdx: number, key: string, member: string, score: number) =>
    app().RedisZSetAddMember(spec, dbIdx, key, member, score),
  redisZSetRemMember: (spec: RedisConnSpec, dbIdx: number, key: string, member: string) =>
    app().RedisZSetRemMember(spec, dbIdx, key, member),
  redisExecCommand: (spec: RedisConnSpec, dbIdx: number, cmdLine: string) =>
    app().RedisExecCommand(spec, dbIdx, cmdLine),

  getAppVersion: () => app().GetAppVersion(),
  checkForUpdate: () => app().CheckForUpdate(),
  downloadAndApplyUpdate: (assetUrl: string, assetName: string) =>
    app().DownloadAndApplyUpdate(assetUrl, assetName),

  esGetOverview: (spec: ESConnSpec) => app().ESGetOverview(spec),
  esSearchDocs: (spec: ESConnSpec, index: string, query: string, from = 0, size = 20) =>
    app().ESSearchDocs(spec, index, query, from, size),
  esGetIndexMeta: (spec: ESConnSpec, index: string) => app().ESGetIndexMeta(spec, index),
  esExecuteDSL: (spec: ESConnSpec, method: string, path: string, body: string) =>
    app().ESExecuteDSL(spec, method, path, body),

  listSnippets: () => app().ListSnippets(),
  saveSnippet: (sn: CommandSnippet) => app().SaveSnippet(sn),
  deleteSnippet: (id: number) => app().DeleteSnippet(id),
  exportLogsToFile: (defaultFilename: string, content: string) =>
    app().ExportLogsToFile(defaultFilename, content),
  quitApp: () => app().QuitApp(),

  diskGetOverview: (serverId: number) => app().DiskGetOverview(serverId),
  diskPreparePlan: (
    serverId: number,
    targetPath: string,
    remoteBinPath: string,
    topN: number,
    oneFs: boolean,
    autoCleanup: boolean
  ) => app().DiskPreparePlan(serverId, targetPath, remoteBinPath, topN, oneFs, autoCleanup),
  diskExecuteScan: (req: DiskScanRequest) => app().DiskExecuteScan(req),

  copyText: (text: string) => ClipboardSetText(text),
  onEvent: EventsOn,
  offEvent: EventsOff,
  onFileDrop: OnFileDrop,
  offFileDrop: OnFileDropOff,
}
