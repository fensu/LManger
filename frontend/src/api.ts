import type {
  ApplySyncRequest,
  ApplySyncSummary,
  BatchActionResult,
  ConfigBookmark,
  ContainerDetail,
  ContainerNote,
  ContainerStats,
  ContainerSummary,
  DiscoveredPeer,
  HostRadar,
  ImportSummary,
  LanSyncConfig,
  LanSyncStatus,
  MountSyncMapping,
  Project,
  ProjectContainer,
  RemoteDirListing,
  Server,
  ServerInput,
  ServerMetrics,
  SyncDiffResult,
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

  copyText: (text: string) => ClipboardSetText(text),
  onEvent: EventsOn,
  offEvent: EventsOff,
  onFileDrop: OnFileDrop,
  offFileDrop: OnFileDropOff,
}
