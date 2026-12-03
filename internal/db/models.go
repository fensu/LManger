package db

// Server represents a remote Linux/Docker host accessible via SSH.
type Server struct {
	ID              int64  `json:"id"`
	Name            string `json:"name"`
	Host            string `json:"host"`
	Port            int    `json:"port"`
	Username        string `json:"username"`
	AuthType        string `json:"authType"` // "password" or "key"
	EncryptedSecret string `json:"-"`        // never serialized to frontend
	HasSecret       bool   `json:"hasSecret"`
	CreatedAt       string `json:"createdAt"`
}

// ServerInput is used for creating or updating a server from the frontend.
type ServerInput struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	AuthType string `json:"authType"` // "password" or "key"
	Secret   string `json:"secret"`   // plaintext password or private key content/path
}

// Project groups containers across multiple servers.
type Project struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
}

// ProjectContainer binds a container on a specific server to a project.
type ProjectContainer struct {
	ID                int64  `json:"id"`
	ProjectID         int64  `json:"projectId"`
	ServerID          int64  `json:"serverId"`
	ContainerNameOrID string `json:"containerNameOrId"`
	RoleTag           string `json:"roleTag"` // frontend, backend, db, cache, es, mq, other
	Remark            string `json:"remark"`
}

// ConfigBookmark stores a frequently edited remote config file path for a container.
type ConfigBookmark struct {
	ID                 int64  `json:"id"`
	ProjectContainerID int64  `json:"projectContainerId"`
	Title              string `json:"title"`
	RemotePath         string `json:"remotePath"`
}

// ContainerNote stores user-defined remark and tags for any container on a server.
type ContainerNote struct {
	ServerID      int64  `json:"serverId"`
	ContainerName string `json:"containerName"`
	Remark        string `json:"remark"`
	Tags          string `json:"tags"`
	UpdatedAt     string `json:"updatedAt"`
}

// MountSyncMapping remembers a local file/directory mapped to a container's remote mount path.
type MountSyncMapping struct {
	ID            int64  `json:"id"`
	ServerID      int64  `json:"serverId"`
	ContainerName string `json:"containerName"`
	RemotePath    string `json:"remotePath"`
	LocalPath     string `json:"localPath"`
	AutoBackup    bool   `json:"autoBackup"`
}

// ServiceCredential stores encrypted connection credentials for Redis, ES, DB, etc.
type ServiceCredential struct {
	ServerID          int64  `json:"serverId"`
	ContainerName     string `json:"containerName"`
	ServiceType       string `json:"serviceType"` // redis, es, mysql, pg
	Username          string `json:"username"`
	EncryptedPassword string `json:"-"`
	HasPassword       bool   `json:"hasPassword"`
	UpdatedAt         string `json:"updatedAt"`
}

// CommandSnippet stores a user-defined Linux / Docker troubleshooting command.
type CommandSnippet struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	Category    string `json:"category"` // network, disk, process, docker, jvm, logs, custom
	Command     string `json:"command"`
	Description string `json:"description"`
	CreatedAt   string `json:"createdAt"`
}
