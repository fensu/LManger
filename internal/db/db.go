package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// Store wraps the SQLite database connection.
type Store struct {
	db *sql.DB
}

// Open initializes the SQLite database in dataDir and runs migrations.
func Open(dataDir string) (*Store, error) {
	if err := os.MkdirAll(dataDir, 0700); err != nil {
		return nil, err
	}
	dbPath := filepath.Join(dataDir, "lmanger.db")
	conn, err := sql.Open("sqlite", dbPath+"?_pragma=foreign_keys(1)&_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)")
	if err != nil {
		return nil, err
	}
	conn.SetMaxOpenConns(1) // SQLite single-writer safety

	s := &Store{db: conn}
	if err := s.migrate(); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return s, nil
}

// Close closes the underlying database.
func (s *Store) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

func (s *Store) migrate() error {
	schema := `
CREATE TABLE IF NOT EXISTS servers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	host TEXT NOT NULL,
	port INTEGER NOT NULL DEFAULT 22,
	username TEXT NOT NULL,
	auth_type TEXT NOT NULL DEFAULT 'password',
	encrypted_secret TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS projects (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS project_containers (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	project_id INTEGER NOT NULL,
	server_id INTEGER NOT NULL,
	container_name_or_id TEXT NOT NULL,
	role_tag TEXT NOT NULL DEFAULT 'backend',
	remark TEXT NOT NULL DEFAULT '',
	FOREIGN KEY(project_id) REFERENCES projects(id) ON DELETE CASCADE,
	FOREIGN KEY(server_id) REFERENCES servers(id) ON DELETE CASCADE,
	UNIQUE(project_id, server_id, container_name_or_id)
);

CREATE TABLE IF NOT EXISTS config_bookmarks (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	project_container_id INTEGER NOT NULL,
	title TEXT NOT NULL,
	remote_path TEXT NOT NULL,
	FOREIGN KEY(project_container_id) REFERENCES project_containers(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS container_notes (
	server_id INTEGER NOT NULL,
	container_name TEXT NOT NULL,
	remark TEXT NOT NULL DEFAULT '',
	tags TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT '',
	PRIMARY KEY(server_id, container_name),
	FOREIGN KEY(server_id) REFERENCES servers(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS mount_sync_mappings (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	server_id INTEGER NOT NULL,
	container_name TEXT NOT NULL,
	remote_path TEXT NOT NULL,
	local_path TEXT NOT NULL,
	auto_backup INTEGER NOT NULL DEFAULT 1,
	UNIQUE(server_id, container_name, remote_path),
	FOREIGN KEY(server_id) REFERENCES servers(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS service_credentials (
	server_id INTEGER NOT NULL,
	container_name TEXT NOT NULL,
	service_type TEXT NOT NULL,
	username TEXT NOT NULL DEFAULT '',
	encrypted_password TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT '',
	PRIMARY KEY(server_id, container_name, service_type),
	FOREIGN KEY(server_id) REFERENCES servers(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS command_snippets (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	category TEXT NOT NULL DEFAULT 'custom',
	command TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL DEFAULT ''
);
`
	_, err := s.db.Exec(schema)
	return err
}

// --- Servers ---

func (s *Store) ListServers() ([]Server, error) {
	rows, err := s.db.Query(`SELECT id, name, host, port, username, auth_type, encrypted_secret, created_at FROM servers ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]Server, 0)
	for rows.Next() {
		var srv Server
		if err := rows.Scan(&srv.ID, &srv.Name, &srv.Host, &srv.Port, &srv.Username, &srv.AuthType, &srv.EncryptedSecret, &srv.CreatedAt); err != nil {
			return nil, err
		}
		srv.HasSecret = srv.EncryptedSecret != ""
		res = append(res, srv)
	}
	return res, rows.Err()
}

func (s *Store) GetServer(id int64) (*Server, error) {
	var srv Server
	err := s.db.QueryRow(`SELECT id, name, host, port, username, auth_type, encrypted_secret, created_at FROM servers WHERE id = ?`, id).
		Scan(&srv.ID, &srv.Name, &srv.Host, &srv.Port, &srv.Username, &srv.AuthType, &srv.EncryptedSecret, &srv.CreatedAt)
	if err != nil {
		return nil, err
	}
	srv.HasSecret = srv.EncryptedSecret != ""
	return &srv, nil
}

func (s *Store) CreateServer(srv *Server) (int64, error) {
	if srv.Port <= 0 {
		srv.Port = 22
	}
	if srv.CreatedAt == "" {
		srv.CreatedAt = time.Now().Format(time.RFC3339)
	}
	res, err := s.db.Exec(
		`INSERT INTO servers (name, host, port, username, auth_type, encrypted_secret, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		srv.Name, srv.Host, srv.Port, srv.Username, srv.AuthType, srv.EncryptedSecret, srv.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateServer(srv *Server, updateSecret bool) error {
	if srv.Port <= 0 {
		srv.Port = 22
	}
	if updateSecret {
		_, err := s.db.Exec(
			`UPDATE servers SET name = ?, host = ?, port = ?, username = ?, auth_type = ?, encrypted_secret = ? WHERE id = ?`,
			srv.Name, srv.Host, srv.Port, srv.Username, srv.AuthType, srv.EncryptedSecret, srv.ID,
		)
		return err
	}
	_, err := s.db.Exec(
		`UPDATE servers SET name = ?, host = ?, port = ?, username = ?, auth_type = ? WHERE id = ?`,
		srv.Name, srv.Host, srv.Port, srv.Username, srv.AuthType, srv.ID,
	)
	return err
}

func (s *Store) DeleteServer(id int64) error {
	_, err := s.db.Exec(`DELETE FROM servers WHERE id = ?`, id)
	return err
}

// --- Projects ---

func (s *Store) ListProjects() ([]Project, error) {
	rows, err := s.db.Query(`SELECT id, name, description, sort_order FROM projects ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]Project, 0)
	for rows.Next() {
		var p Project
		if err := rows.Scan(&p.ID, &p.Name, &p.Description, &p.SortOrder); err != nil {
			return nil, err
		}
		res = append(res, p)
	}
	return res, rows.Err()
}

func (s *Store) CreateProject(p *Project) (int64, error) {
	res, err := s.db.Exec(`INSERT INTO projects (name, description, sort_order) VALUES (?, ?, ?)`, p.Name, p.Description, p.SortOrder)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateProject(p *Project) error {
	_, err := s.db.Exec(`UPDATE projects SET name = ?, description = ?, sort_order = ? WHERE id = ?`, p.Name, p.Description, p.SortOrder, p.ID)
	return err
}

func (s *Store) DeleteProject(id int64) error {
	_, err := s.db.Exec(`DELETE FROM projects WHERE id = ?`, id)
	return err
}

// --- Project Containers ---

func (s *Store) ListProjectContainers(projectID int64) ([]ProjectContainer, error) {
	var rows *sql.Rows
	var err error
	if projectID > 0 {
		rows, err = s.db.Query(`SELECT id, project_id, server_id, container_name_or_id, role_tag, remark FROM project_containers WHERE project_id = ? ORDER BY id ASC`, projectID)
	} else {
		rows, err = s.db.Query(`SELECT id, project_id, server_id, container_name_or_id, role_tag, remark FROM project_containers ORDER BY project_id ASC, id ASC`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]ProjectContainer, 0)
	for rows.Next() {
		var pc ProjectContainer
		if err := rows.Scan(&pc.ID, &pc.ProjectID, &pc.ServerID, &pc.ContainerNameOrID, &pc.RoleTag, &pc.Remark); err != nil {
			return nil, err
		}
		res = append(res, pc)
	}
	return res, rows.Err()
}

func (s *Store) AddProjectContainer(pc *ProjectContainer) (int64, error) {
	if pc.RoleTag == "" {
		pc.RoleTag = "backend"
	}
	res, err := s.db.Exec(
		`INSERT OR REPLACE INTO project_containers (project_id, server_id, container_name_or_id, role_tag, remark) VALUES (?, ?, ?, ?, ?)`,
		pc.ProjectID, pc.ServerID, pc.ContainerNameOrID, pc.RoleTag, pc.Remark,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) UpdateProjectContainer(pc *ProjectContainer) error {
	_, err := s.db.Exec(
		`UPDATE project_containers SET role_tag = ?, remark = ? WHERE id = ?`,
		pc.RoleTag, pc.Remark, pc.ID,
	)
	return err
}

func (s *Store) RemoveProjectContainer(id int64) error {
	_, err := s.db.Exec(`DELETE FROM project_containers WHERE id = ?`, id)
	return err
}

// --- Config Bookmarks ---

func (s *Store) ListBookmarks(projectContainerID int64) ([]ConfigBookmark, error) {
	rows, err := s.db.Query(`SELECT id, project_container_id, title, remote_path FROM config_bookmarks WHERE project_container_id = ? ORDER BY id ASC`, projectContainerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]ConfigBookmark, 0)
	for rows.Next() {
		var b ConfigBookmark
		if err := rows.Scan(&b.ID, &b.ProjectContainerID, &b.Title, &b.RemotePath); err != nil {
			return nil, err
		}
		res = append(res, b)
	}
	return res, rows.Err()
}

func (s *Store) CreateBookmark(b *ConfigBookmark) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO config_bookmarks (project_container_id, title, remote_path) VALUES (?, ?, ?)`,
		b.ProjectContainerID, b.Title, b.RemotePath,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteBookmark(id int64) error {
	_, err := s.db.Exec(`DELETE FROM config_bookmarks WHERE id = ?`, id)
	return err
}

func (s *Store) ListAllBookmarks() ([]ConfigBookmark, error) {
	rows, err := s.db.Query(`SELECT id, project_container_id, title, remote_path FROM config_bookmarks ORDER BY id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]ConfigBookmark, 0)
	for rows.Next() {
		var b ConfigBookmark
		if err := rows.Scan(&b.ID, &b.ProjectContainerID, &b.Title, &b.RemotePath); err != nil {
			return nil, err
		}
		res = append(res, b)
	}
	return res, rows.Err()
}

func (s *Store) ClearAllData() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	for _, stmt := range []string{
		`DELETE FROM config_bookmarks`,
		`DELETE FROM mount_sync_mappings`,
		`DELETE FROM container_notes`,
		`DELETE FROM project_containers`,
		`DELETE FROM projects`,
		`DELETE FROM servers`,
	} {
		if _, err := tx.Exec(stmt); err != nil {
			_ = tx.Rollback()
			return err
		}
	}
	return tx.Commit()
}

// --- Container Notes ---

func (s *Store) ListContainerNotes(serverID int64) ([]ContainerNote, error) {
	var rows *sql.Rows
	var err error
	if serverID > 0 {
		rows, err = s.db.Query(`SELECT server_id, container_name, remark, tags, updated_at FROM container_notes WHERE server_id = ?`, serverID)
	} else {
		rows, err = s.db.Query(`SELECT server_id, container_name, remark, tags, updated_at FROM container_notes`)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]ContainerNote, 0)
	for rows.Next() {
		var n ContainerNote
		if err := rows.Scan(&n.ServerID, &n.ContainerName, &n.Remark, &n.Tags, &n.UpdatedAt); err != nil {
			return nil, err
		}
		res = append(res, n)
	}
	return res, rows.Err()
}

func (s *Store) UpsertContainerNote(n *ContainerNote) error {
	if n.UpdatedAt == "" {
		n.UpdatedAt = time.Now().Format(time.RFC3339)
	}
	_, err := s.db.Exec(
		`INSERT INTO container_notes (server_id, container_name, remark, tags, updated_at) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(server_id, container_name) DO UPDATE SET remark = excluded.remark, tags = excluded.tags, updated_at = excluded.updated_at`,
		n.ServerID, n.ContainerName, n.Remark, n.Tags, n.UpdatedAt,
	)
	return err
}

// --- Mount Sync Mappings ---

func (s *Store) ListMountMappings(serverID int64, containerName string) ([]MountSyncMapping, error) {
	rows, err := s.db.Query(
		`SELECT id, server_id, container_name, remote_path, local_path, auto_backup
		 FROM mount_sync_mappings WHERE server_id = ? AND container_name = ? ORDER BY id ASC`,
		serverID, containerName,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]MountSyncMapping, 0)
	for rows.Next() {
		var m MountSyncMapping
		var ab int
		if err := rows.Scan(&m.ID, &m.ServerID, &m.ContainerName, &m.RemotePath, &m.LocalPath, &ab); err != nil {
			return nil, err
		}
		m.AutoBackup = ab != 0
		res = append(res, m)
	}
	return res, rows.Err()
}

func (s *Store) UpsertMountMapping(m *MountSyncMapping) error {
	ab := 0
	if m.AutoBackup {
		ab = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO mount_sync_mappings (server_id, container_name, remote_path, local_path, auto_backup) VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(server_id, container_name, remote_path) DO UPDATE SET local_path = excluded.local_path, auto_backup = excluded.auto_backup`,
		m.ServerID, m.ContainerName, m.RemotePath, m.LocalPath, ab,
	)
	return err
}

func (s *Store) DeleteMountMapping(serverID int64, containerName string, remotePath string) error {
	_, err := s.db.Exec(
		`DELETE FROM mount_sync_mappings WHERE server_id = ? AND container_name = ? AND remote_path = ?`,
		serverID, containerName, remotePath,
	)
	return err
}

// --- Service Credentials (Redis / ES / DB) ---

func (s *Store) GetServiceCredential(serverID int64, containerName string, serviceType string) (*ServiceCredential, error) {
	var c ServiceCredential
	err := s.db.QueryRow(
		`SELECT server_id, container_name, service_type, username, encrypted_password, updated_at
		 FROM service_credentials WHERE server_id = ? AND container_name = ? AND service_type = ?`,
		serverID, containerName, serviceType,
	).Scan(&c.ServerID, &c.ContainerName, &c.ServiceType, &c.Username, &c.EncryptedPassword, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}
	c.HasPassword = c.EncryptedPassword != ""
	return &c, nil
}

func (s *Store) UpsertServiceCredential(c *ServiceCredential) error {
	if c.UpdatedAt == "" {
		c.UpdatedAt = time.Now().Format(time.RFC3339)
	}
	_, err := s.db.Exec(
		`INSERT INTO service_credentials (server_id, container_name, service_type, username, encrypted_password, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(server_id, container_name, service_type) DO UPDATE SET
		 username = excluded.username, encrypted_password = excluded.encrypted_password, updated_at = excluded.updated_at`,
		c.ServerID, c.ContainerName, c.ServiceType, c.Username, c.EncryptedPassword, c.UpdatedAt,
	)
	return err
}

func (s *Store) DeleteServiceCredential(serverID int64, containerName string, serviceType string) error {
	_, err := s.db.Exec(
		`DELETE FROM service_credentials WHERE server_id = ? AND container_name = ? AND service_type = ?`,
		serverID, containerName, serviceType,
	)
	return err
}

// --- Command Snippets ---

func (s *Store) ListSnippets() ([]CommandSnippet, error) {
	rows, err := s.db.Query(`SELECT id, title, category, command, description, created_at FROM command_snippets ORDER BY id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := make([]CommandSnippet, 0)
	for rows.Next() {
		var sn CommandSnippet
		if err := rows.Scan(&sn.ID, &sn.Title, &sn.Category, &sn.Command, &sn.Description, &sn.CreatedAt); err != nil {
			return nil, err
		}
		res = append(res, sn)
	}
	return res, rows.Err()
}

func (s *Store) SaveSnippet(sn *CommandSnippet) (int64, error) {
	if sn.Category == "" {
		sn.Category = "custom"
	}
	if sn.CreatedAt == "" {
		sn.CreatedAt = time.Now().Format(time.RFC3339)
	}
	if sn.ID > 0 {
		_, err := s.db.Exec(
			`UPDATE command_snippets SET title = ?, category = ?, command = ?, description = ? WHERE id = ?`,
			sn.Title, sn.Category, sn.Command, sn.Description, sn.ID,
		)
		return sn.ID, err
	}
	res, err := s.db.Exec(
		`INSERT INTO command_snippets (title, category, command, description, created_at) VALUES (?, ?, ?, ?, ?)`,
		sn.Title, sn.Category, sn.Command, sn.Description, sn.CreatedAt,
	)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) DeleteSnippet(id int64) error {
	_, err := s.db.Exec(`DELETE FROM command_snippets WHERE id = ?`, id)
	return err
}
