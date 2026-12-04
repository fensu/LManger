export namespace db {
	
	export class CommandSnippet {
	    id: number;
	    title: string;
	    category: string;
	    command: string;
	    description: string;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new CommandSnippet(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.category = source["category"];
	        this.command = source["command"];
	        this.description = source["description"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class ConfigBookmark {
	    id: number;
	    projectContainerId: number;
	    title: string;
	    remotePath: string;
	
	    static createFrom(source: any = {}) {
	        return new ConfigBookmark(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.projectContainerId = source["projectContainerId"];
	        this.title = source["title"];
	        this.remotePath = source["remotePath"];
	    }
	}
	export class ContainerNote {
	    serverId: number;
	    containerName: string;
	    remark: string;
	    tags: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerNote(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverId = source["serverId"];
	        this.containerName = source["containerName"];
	        this.remark = source["remark"];
	        this.tags = source["tags"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class MountSyncMapping {
	    id: number;
	    serverId: number;
	    containerName: string;
	    remotePath: string;
	    localPath: string;
	    autoBackup: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MountSyncMapping(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.serverId = source["serverId"];
	        this.containerName = source["containerName"];
	        this.remotePath = source["remotePath"];
	        this.localPath = source["localPath"];
	        this.autoBackup = source["autoBackup"];
	    }
	}
	export class Project {
	    id: number;
	    name: string;
	    description: string;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new Project(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class ProjectContainer {
	    id: number;
	    projectId: number;
	    serverId: number;
	    containerNameOrId: string;
	    roleTag: string;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new ProjectContainer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.projectId = source["projectId"];
	        this.serverId = source["serverId"];
	        this.containerNameOrId = source["containerNameOrId"];
	        this.roleTag = source["roleTag"];
	        this.remark = source["remark"];
	    }
	}
	export class Server {
	    id: number;
	    name: string;
	    host: string;
	    port: number;
	    username: string;
	    authType: string;
	    hasSecret: boolean;
	    createdAt: string;
	
	    static createFrom(source: any = {}) {
	        return new Server(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.username = source["username"];
	        this.authType = source["authType"];
	        this.hasSecret = source["hasSecret"];
	        this.createdAt = source["createdAt"];
	    }
	}
	export class ServerInput {
	    id: number;
	    name: string;
	    host: string;
	    port: number;
	    username: string;
	    authType: string;
	    secret: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.host = source["host"];
	        this.port = source["port"];
	        this.username = source["username"];
	        this.authType = source["authType"];
	        this.secret = source["secret"];
	    }
	}

}

export namespace diskscan {
	
	export class DirNode {
	    name: string;
	    path: string;
	    bytes: number;
	    fileCount: number;
	    isDir: boolean;
	    children?: DirNode[];
	
	    static createFrom(source: any = {}) {
	        return new DirNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.bytes = source["bytes"];
	        this.fileCount = source["fileCount"];
	        this.isDir = source["isDir"];
	        this.children = this.convertValues(source["children"], DirNode);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PartitionInfo {
	    filesystem: string;
	    fsType: string;
	    totalBytes: number;
	    usedBytes: number;
	    availBytes: number;
	    usePercent: number;
	    mountPoint: string;
	
	    static createFrom(source: any = {}) {
	        return new PartitionInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.filesystem = source["filesystem"];
	        this.fsType = source["fsType"];
	        this.totalBytes = source["totalBytes"];
	        this.usedBytes = source["usedBytes"];
	        this.availBytes = source["availBytes"];
	        this.usePercent = source["usePercent"];
	        this.mountPoint = source["mountPoint"];
	    }
	}
	export class DiskOverview {
	    arch: string;
	    partitions: PartitionInfo[];
	    dockerDfOutput: string;
	
	    static createFrom(source: any = {}) {
	        return new DiskOverview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.arch = source["arch"];
	        this.partitions = this.convertValues(source["partitions"], PartitionInfo);
	        this.dockerDfOutput = source["dockerDfOutput"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class FileEntry {
	    path: string;
	    size: number;
	    modTime: string;
	
	    static createFrom(source: any = {}) {
	        return new FileEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.size = source["size"];
	        this.modTime = source["modTime"];
	    }
	}
	
	export class ScanPlan {
	    serverId: number;
	    arch: string;
	    binaryName: string;
	    binarySizeBytes: number;
	    remoteBinPath: string;
	    alreadyUploaded: boolean;
	    targetPath: string;
	    execCommand: string;
	    cleanupCommand: string;
	    autoCleanup: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ScanPlan(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverId = source["serverId"];
	        this.arch = source["arch"];
	        this.binaryName = source["binaryName"];
	        this.binarySizeBytes = source["binarySizeBytes"];
	        this.remoteBinPath = source["remoteBinPath"];
	        this.alreadyUploaded = source["alreadyUploaded"];
	        this.targetPath = source["targetPath"];
	        this.execCommand = source["execCommand"];
	        this.cleanupCommand = source["cleanupCommand"];
	        this.autoCleanup = source["autoCleanup"];
	    }
	}
	export class ScanReport {
	    rootPath: string;
	    totalBytes: number;
	    totalFiles: number;
	    totalDirs: number;
	    skippedCount: number;
	    durationMs: number;
	    uploadedNow: boolean;
	    cleanedUp: boolean;
	    remoteBinPath: string;
	    children: DirNode[];
	    topFiles: FileEntry[];
	
	    static createFrom(source: any = {}) {
	        return new ScanReport(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.rootPath = source["rootPath"];
	        this.totalBytes = source["totalBytes"];
	        this.totalFiles = source["totalFiles"];
	        this.totalDirs = source["totalDirs"];
	        this.skippedCount = source["skippedCount"];
	        this.durationMs = source["durationMs"];
	        this.uploadedNow = source["uploadedNow"];
	        this.cleanedUp = source["cleanedUp"];
	        this.remoteBinPath = source["remoteBinPath"];
	        this.children = this.convertValues(source["children"], DirNode);
	        this.topFiles = this.convertValues(source["topFiles"], FileEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ScanRequest {
	    serverId: number;
	    targetPath: string;
	    remoteBinPath: string;
	    topN: number;
	    oneFs: boolean;
	    autoCleanup: boolean;
	    forceUpload: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ScanRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverId = source["serverId"];
	        this.targetPath = source["targetPath"];
	        this.remoteBinPath = source["remoteBinPath"];
	        this.topN = source["topN"];
	        this.oneFs = source["oneFs"];
	        this.autoCleanup = source["autoCleanup"];
	        this.forceUpload = source["forceUpload"];
	    }
	}

}

export namespace docker {
	
	export class EnvVar {
	    key: string;
	    value: string;
	    sensitive: boolean;
	
	    static createFrom(source: any = {}) {
	        return new EnvVar(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.value = source["value"];
	        this.sensitive = source["sensitive"];
	    }
	}
	export class MountInfo {
	    type: string;
	    source: string;
	    destination: string;
	    mode: string;
	    rw: boolean;
	
	    static createFrom(source: any = {}) {
	        return new MountInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = source["type"];
	        this.source = source["source"];
	        this.destination = source["destination"];
	        this.mode = source["mode"];
	        this.rw = source["rw"];
	    }
	}
	export class PortMapping {
	    hostIp: string;
	    hostPort: string;
	    containerPort: string;
	    protocol: string;
	
	    static createFrom(source: any = {}) {
	        return new PortMapping(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hostIp = source["hostIp"];
	        this.hostPort = source["hostPort"];
	        this.containerPort = source["containerPort"];
	        this.protocol = source["protocol"];
	    }
	}
	export class ContainerDetail {
	    id: string;
	    shortId: string;
	    name: string;
	    image: string;
	    state: string;
	    running: boolean;
	    startedAt: string;
	    finishedAt: string;
	    restartCount: number;
	    pid: number;
	    restartPolicy: string;
	    ports: PortMapping[];
	    mounts: MountInfo[];
	    env: EnvVar[];
	    networks: string[];
	    ipAddress: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.shortId = source["shortId"];
	        this.name = source["name"];
	        this.image = source["image"];
	        this.state = source["state"];
	        this.running = source["running"];
	        this.startedAt = source["startedAt"];
	        this.finishedAt = source["finishedAt"];
	        this.restartCount = source["restartCount"];
	        this.pid = source["pid"];
	        this.restartPolicy = source["restartPolicy"];
	        this.ports = this.convertValues(source["ports"], PortMapping);
	        this.mounts = this.convertValues(source["mounts"], MountInfo);
	        this.env = this.convertValues(source["env"], EnvVar);
	        this.networks = source["networks"];
	        this.ipAddress = source["ipAddress"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ContainerStats {
	    cpuPerc: string;
	    memUsage: string;
	    memPerc: string;
	    netIo: string;
	    blockIo: string;
	    pids: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpuPerc = source["cpuPerc"];
	        this.memUsage = source["memUsage"];
	        this.memPerc = source["memPerc"];
	        this.netIo = source["netIo"];
	        this.blockIo = source["blockIo"];
	        this.pids = source["pids"];
	        this.updatedAt = source["updatedAt"];
	    }
	}
	export class ContainerSummary {
	    id: string;
	    name: string;
	    image: string;
	    state: string;
	    status: string;
	    ports: string;
	    created: string;
	    composeProject: string;
	
	    static createFrom(source: any = {}) {
	        return new ContainerSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.image = source["image"];
	        this.state = source["state"];
	        this.status = source["status"];
	        this.ports = source["ports"];
	        this.created = source["created"];
	        this.composeProject = source["composeProject"];
	    }
	}
	
	

}

export namespace esops {
	
	export class ConnSpec {
	    serverId: number;
	    containerName: string;
	    hostPort: string;
	    containerIp: string;
	    scheme: string;
	    username: string;
	    password: string;
	    saveAuth: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConnSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverId = source["serverId"];
	        this.containerName = source["containerName"];
	        this.hostPort = source["hostPort"];
	        this.containerIp = source["containerIp"];
	        this.scheme = source["scheme"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.saveAuth = source["saveAuth"];
	    }
	}
	export class DSLResult {
	    statusCode: number;
	    tookMs: number;
	    body: string;
	    truncated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DSLResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.statusCode = source["statusCode"];
	        this.tookMs = source["tookMs"];
	        this.body = source["body"];
	        this.truncated = source["truncated"];
	    }
	}
	export class DocHit {
	    id: string;
	    index: string;
	    score: number;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new DocHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.index = source["index"];
	        this.score = source["score"];
	        this.source = source["source"];
	    }
	}
	export class IndexInfo {
	    name: string;
	    health: string;
	    status: string;
	    docsCount: number;
	    storeSize: string;
	    storeBytes: number;
	    pri: string;
	    rep: string;
	
	    static createFrom(source: any = {}) {
	        return new IndexInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.health = source["health"];
	        this.status = source["status"];
	        this.docsCount = source["docsCount"];
	        this.storeSize = source["storeSize"];
	        this.storeBytes = source["storeBytes"];
	        this.pri = source["pri"];
	        this.rep = source["rep"];
	    }
	}
	export class IndexMeta {
	    index: string;
	    mapping: string;
	    settings: string;
	
	    static createFrom(source: any = {}) {
	        return new IndexMeta(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.mapping = source["mapping"];
	        this.settings = source["settings"];
	    }
	}
	export class Overview {
	    connected: boolean;
	    authRequired: boolean;
	    targetAddr: string;
	    scheme: string;
	    clusterName: string;
	    status: string;
	    version: string;
	    nodeCount: number;
	    indexCount: number;
	    totalDocs: number;
	    indices: IndexInfo[];
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Overview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.authRequired = source["authRequired"];
	        this.targetAddr = source["targetAddr"];
	        this.scheme = source["scheme"];
	        this.clusterName = source["clusterName"];
	        this.status = source["status"];
	        this.version = source["version"];
	        this.nodeCount = source["nodeCount"];
	        this.indexCount = source["indexCount"];
	        this.totalDocs = source["totalDocs"];
	        this.indices = this.convertValues(source["indices"], IndexInfo);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SearchResult {
	    total: number;
	    tookMs: number;
	    hits: DocHit[];
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.tookMs = source["tookMs"];
	        this.hits = this.convertValues(source["hits"], DocHit);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace lansync {
	
	export class SyncBookmark {
	    title: string;
	    remotePath: string;
	
	    static createFrom(source: any = {}) {
	        return new SyncBookmark(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.remotePath = source["remotePath"];
	    }
	}
	export class SyncProjectContainer {
	    serverHost: string;
	    serverPort: number;
	    containerName: string;
	    roleTag: string;
	    remark: string;
	    bookmarks: SyncBookmark[];
	
	    static createFrom(source: any = {}) {
	        return new SyncProjectContainer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverHost = source["serverHost"];
	        this.serverPort = source["serverPort"];
	        this.containerName = source["containerName"];
	        this.roleTag = source["roleTag"];
	        this.remark = source["remark"];
	        this.bookmarks = this.convertValues(source["bookmarks"], SyncBookmark);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SyncProject {
	    name: string;
	    description: string;
	    containers: SyncProjectContainer[];
	
	    static createFrom(source: any = {}) {
	        return new SyncProject(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.description = source["description"];
	        this.containers = this.convertValues(source["containers"], SyncProjectContainer);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProjectDecision {
	    projectName: string;
	    action: string;
	    remoteProject: SyncProject;
	
	    static createFrom(source: any = {}) {
	        return new ProjectDecision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectName = source["projectName"];
	        this.action = source["action"];
	        this.remoteProject = this.convertValues(source["remoteProject"], SyncProject);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NoteDecision {
	    serverId: number;
	    containerName: string;
	    action: string;
	    remoteRemark: string;
	    remoteTags: string;
	
	    static createFrom(source: any = {}) {
	        return new NoteDecision(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverId = source["serverId"];
	        this.containerName = source["containerName"];
	        this.action = source["action"];
	        this.remoteRemark = source["remoteRemark"];
	        this.remoteTags = source["remoteTags"];
	    }
	}
	export class ApplyRequest {
	    notes: NoteDecision[];
	    projects: ProjectDecision[];
	
	    static createFrom(source: any = {}) {
	        return new ApplyRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.notes = this.convertValues(source["notes"], NoteDecision);
	        this.projects = this.convertValues(source["projects"], ProjectDecision);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ApplySummary {
	    appliedNotes: number;
	    appliedProjects: number;
	    addedContainers: number;
	    addedBookmarks: number;
	
	    static createFrom(source: any = {}) {
	        return new ApplySummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.appliedNotes = source["appliedNotes"];
	        this.appliedProjects = source["appliedProjects"];
	        this.addedContainers = source["addedContainers"];
	        this.addedBookmarks = source["addedBookmarks"];
	    }
	}
	export class Config {
	    enabled: boolean;
	    peerName: string;
	    port: number;
	    token: string;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.peerName = source["peerName"];
	        this.port = source["port"];
	        this.token = source["token"];
	    }
	}
	export class DiscoveredPeer {
	    peerName: string;
	    ip: string;
	    port: number;
	    lastSeen: string;
	
	    static createFrom(source: any = {}) {
	        return new DiscoveredPeer(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.peerName = source["peerName"];
	        this.ip = source["ip"];
	        this.port = source["port"];
	        this.lastSeen = source["lastSeen"];
	    }
	}
	
	export class NoteDiffItem {
	    key: string;
	    serverId: number;
	    serverName: string;
	    serverHost: string;
	    serverPort: number;
	    containerName: string;
	    status: string;
	    localRemark: string;
	    remoteRemark: string;
	    localTags: string;
	    remoteTags: string;
	
	    static createFrom(source: any = {}) {
	        return new NoteDiffItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.serverId = source["serverId"];
	        this.serverName = source["serverName"];
	        this.serverHost = source["serverHost"];
	        this.serverPort = source["serverPort"];
	        this.containerName = source["containerName"];
	        this.status = source["status"];
	        this.localRemark = source["localRemark"];
	        this.remoteRemark = source["remoteRemark"];
	        this.localTags = source["localTags"];
	        this.remoteTags = source["remoteTags"];
	    }
	}
	
	export class RoleChangeItem {
	    containerName: string;
	    serverHost: string;
	    localRole: string;
	    remoteRole: string;
	
	    static createFrom(source: any = {}) {
	        return new RoleChangeItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.containerName = source["containerName"];
	        this.serverHost = source["serverHost"];
	        this.localRole = source["localRole"];
	        this.remoteRole = source["remoteRole"];
	    }
	}
	export class ProjectDiffItem {
	    projectName: string;
	    status: string;
	    localDesc: string;
	    remoteDesc: string;
	    localCount: number;
	    remoteCount: number;
	    addedContainers: string[];
	    onlyLocalContainers: string[];
	    roleChanges: RoleChangeItem[];
	    unmatchedServers: string[];
	    remoteProject: SyncProject;
	
	    static createFrom(source: any = {}) {
	        return new ProjectDiffItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.projectName = source["projectName"];
	        this.status = source["status"];
	        this.localDesc = source["localDesc"];
	        this.remoteDesc = source["remoteDesc"];
	        this.localCount = source["localCount"];
	        this.remoteCount = source["remoteCount"];
	        this.addedContainers = source["addedContainers"];
	        this.onlyLocalContainers = source["onlyLocalContainers"];
	        this.roleChanges = this.convertValues(source["roleChanges"], RoleChangeItem);
	        this.unmatchedServers = source["unmatchedServers"];
	        this.remoteProject = this.convertValues(source["remoteProject"], SyncProject);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Status {
	    running: boolean;
	    peerName: string;
	    port: number;
	    localIps: string[];
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new Status(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.running = source["running"];
	        this.peerName = source["peerName"];
	        this.port = source["port"];
	        this.localIps = source["localIps"];
	        this.error = source["error"];
	    }
	}
	
	export class SyncDiffResult {
	    peerName: string;
	    peerAddr: string;
	    noteDiffs: NoteDiffItem[];
	    projectDiffs: ProjectDiffItem[];
	
	    static createFrom(source: any = {}) {
	        return new SyncDiffResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.peerName = source["peerName"];
	        this.peerAddr = source["peerAddr"];
	        this.noteDiffs = this.convertValues(source["noteDiffs"], NoteDiffItem);
	        this.projectDiffs = this.convertValues(source["projectDiffs"], ProjectDiffItem);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	

}

export namespace main {
	
	export class BatchActionResult {
	    serverId: number;
	    containerName: string;
	    success: boolean;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new BatchActionResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverId = source["serverId"];
	        this.containerName = source["containerName"];
	        this.success = source["success"];
	        this.error = source["error"];
	    }
	}
	export class ImportSummary {
	    servers: number;
	    projects: number;
	    containers: number;
	    bookmarks: number;
	    filePath: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportSummary(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.servers = source["servers"];
	        this.projects = source["projects"];
	        this.containers = source["containers"];
	        this.bookmarks = source["bookmarks"];
	        this.filePath = source["filePath"];
	    }
	}
	export class UpdateInfo {
	    currentVersion: string;
	    latestVersion: string;
	    hasUpdate: boolean;
	    releaseName: string;
	    releaseNotes: string;
	    releaseUrl: string;
	    publishedAt: string;
	    assetName: string;
	    assetUrl: string;
	    assetSize: number;
	
	    static createFrom(source: any = {}) {
	        return new UpdateInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.currentVersion = source["currentVersion"];
	        this.latestVersion = source["latestVersion"];
	        this.hasUpdate = source["hasUpdate"];
	        this.releaseName = source["releaseName"];
	        this.releaseNotes = source["releaseNotes"];
	        this.releaseUrl = source["releaseUrl"];
	        this.publishedAt = source["publishedAt"];
	        this.assetName = source["assetName"];
	        this.assetUrl = source["assetUrl"];
	        this.assetSize = source["assetSize"];
	    }
	}

}

export namespace monitor {
	
	export class ContainerGPUUsage {
	    gpuIndex: number;
	    gpuName: string;
	    usedMemMb: number;
	    memTotalMb: number;
	    pid: number;
	
	    static createFrom(source: any = {}) {
	        return new ContainerGPUUsage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gpuIndex = source["gpuIndex"];
	        this.gpuName = source["gpuName"];
	        this.usedMemMb = source["usedMemMb"];
	        this.memTotalMb = source["memTotalMb"];
	        this.pid = source["pid"];
	    }
	}
	export class GPUProcess {
	    gpuIndex: number;
	    gpuUuid: string;
	    pid: number;
	    processName: string;
	    usedMemMb: number;
	    containerId: string;
	    containerName: string;
	
	    static createFrom(source: any = {}) {
	        return new GPUProcess(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.gpuIndex = source["gpuIndex"];
	        this.gpuUuid = source["gpuUuid"];
	        this.pid = source["pid"];
	        this.processName = source["processName"];
	        this.usedMemMb = source["usedMemMb"];
	        this.containerId = source["containerId"];
	        this.containerName = source["containerName"];
	    }
	}
	export class GPUCard {
	    index: number;
	    uuid: string;
	    name: string;
	    util: number;
	    memUsedMb: number;
	    memTotalMb: number;
	    tempC: number;
	    processes: GPUProcess[];
	
	    static createFrom(source: any = {}) {
	        return new GPUCard(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.uuid = source["uuid"];
	        this.name = source["name"];
	        this.util = source["util"];
	        this.memUsedMb = source["memUsedMb"];
	        this.memTotalMb = source["memTotalMb"];
	        this.tempC = source["tempC"];
	        this.processes = this.convertValues(source["processes"], GPUProcess);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class TopProcess {
	    pid: number;
	    cpu: number;
	    mem: number;
	    rssMb: number;
	    command: string;
	    containerId: string;
	    containerName: string;
	
	    static createFrom(source: any = {}) {
	        return new TopProcess(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.cpu = source["cpu"];
	        this.mem = source["mem"];
	        this.rssMb = source["rssMb"];
	        this.command = source["command"];
	        this.containerId = source["containerId"];
	        this.containerName = source["containerName"];
	    }
	}
	export class HostRadar {
	    serverId: number;
	    hasGpu: boolean;
	    gpus: GPUCard[];
	    topProcs: TopProcess[];
	    containerGpus: Record<string, Array<ContainerGPUUsage>>;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new HostRadar(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverId = source["serverId"];
	        this.hasGpu = source["hasGpu"];
	        this.gpus = this.convertValues(source["gpus"], GPUCard);
	        this.topProcs = this.convertValues(source["topProcs"], TopProcess);
	        this.containerGpus = this.convertValues(source["containerGpus"], Array<ContainerGPUUsage>, true);
	        this.updatedAt = source["updatedAt"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace redisops {
	
	export class ConnSpec {
	    serverId: number;
	    containerName: string;
	    hostPort: string;
	    containerIp: string;
	    username: string;
	    password: string;
	    saveAuth: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ConnSpec(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverId = source["serverId"];
	        this.containerName = source["containerName"];
	        this.hostPort = source["hostPort"];
	        this.containerIp = source["containerIp"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.saveAuth = source["saveAuth"];
	    }
	}
	export class DBInfo {
	    index: number;
	    keys: number;
	
	    static createFrom(source: any = {}) {
	        return new DBInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.index = source["index"];
	        this.keys = source["keys"];
	    }
	}
	export class HashEntry {
	    field: string;
	    value: string;
	
	    static createFrom(source: any = {}) {
	        return new HashEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.field = source["field"];
	        this.value = source["value"];
	    }
	}
	export class ZSetEntry {
	    member: string;
	    score: number;
	
	    static createFrom(source: any = {}) {
	        return new ZSetEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.member = source["member"];
	        this.score = source["score"];
	    }
	}
	export class KeyValueDetail {
	    key: string;
	    type: string;
	    ttl: number;
	    length: number;
	    encoding: string;
	    truncated: boolean;
	    stringVal: string;
	    hexVal: string;
	    hashVal: HashEntry[];
	    listVal: string[];
	    setVal: string[];
	    zsetVal: ZSetEntry[];
	
	    static createFrom(source: any = {}) {
	        return new KeyValueDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.type = source["type"];
	        this.ttl = source["ttl"];
	        this.length = source["length"];
	        this.encoding = source["encoding"];
	        this.truncated = source["truncated"];
	        this.stringVal = source["stringVal"];
	        this.hexVal = source["hexVal"];
	        this.hashVal = this.convertValues(source["hashVal"], HashEntry);
	        this.listVal = source["listVal"];
	        this.setVal = source["setVal"];
	        this.zsetVal = this.convertValues(source["zsetVal"], ZSetEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RedisOverview {
	    connected: boolean;
	    authRequired: boolean;
	    targetAddr: string;
	    version: string;
	    usedMemory: string;
	    dbs: DBInfo[];
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new RedisOverview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.connected = source["connected"];
	        this.authRequired = source["authRequired"];
	        this.targetAddr = source["targetAddr"];
	        this.version = source["version"];
	        this.usedMemory = source["usedMemory"];
	        this.dbs = this.convertValues(source["dbs"], DBInfo);
	        this.error = source["error"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ScanResult {
	    keys: string[];
	    nextCursor: number;
	    done: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ScanResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keys = source["keys"];
	        this.nextCursor = source["nextCursor"];
	        this.done = source["done"];
	    }
	}

}

export namespace sftpops {
	
	export class RemoteEntry {
	    name: string;
	    path: string;
	    isDir: boolean;
	    size: number;
	    mode: string;
	    modTime: string;
	
	    static createFrom(source: any = {}) {
	        return new RemoteEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.path = source["path"];
	        this.isDir = source["isDir"];
	        this.size = source["size"];
	        this.mode = source["mode"];
	        this.modTime = source["modTime"];
	    }
	}
	export class RemoteDirListing {
	    dirPath: string;
	    entries: RemoteEntry[];
	
	    static createFrom(source: any = {}) {
	        return new RemoteDirListing(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.dirPath = source["dirPath"];
	        this.entries = this.convertValues(source["entries"], RemoteEntry);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace sshpool {
	
	export class ServerMetrics {
	    serverId: number;
	    online: boolean;
	    cpu: number;
	    mem: number;
	    disk: number;
	    arch: string;
	    error: string;
	    updatedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerMetrics(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.serverId = source["serverId"];
	        this.online = source["online"];
	        this.cpu = source["cpu"];
	        this.mem = source["mem"];
	        this.disk = source["disk"];
	        this.arch = source["arch"];
	        this.error = source["error"];
	        this.updatedAt = source["updatedAt"];
	    }
	}

}

