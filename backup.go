package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"LManger/internal/crypto"
	"LManger/internal/db"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// BackupEnvelope is the top-level JSON structure written to disk.
type BackupEnvelope struct {
	Format     string `json:"format"`
	Version    int    `json:"version"`
	Encrypted  bool   `json:"encrypted"`
	KDF        string `json:"kdf"`
	ExportedAt string `json:"exportedAt"`
	Payload    string `json:"payload"`
}

// BackupServer stores a server entry with its decrypted secret (inside the encrypted payload).
type BackupServer struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Username string `json:"username"`
	AuthType string `json:"authType"`
	Secret   string `json:"secret"`
}

// BackupPayload holds all exported configuration data before encryption.
type BackupPayload struct {
	Servers           []BackupServer        `json:"servers"`
	Projects          []db.Project          `json:"projects"`
	ProjectContainers []db.ProjectContainer `json:"projectContainers"`
	ConfigBookmarks   []db.ConfigBookmark   `json:"configBookmarks"`
}

// ImportSummary reports how many entities were imported.
type ImportSummary struct {
	Servers    int    `json:"servers"`
	Projects   int    `json:"projects"`
	Containers int    `json:"containers"`
	Bookmarks  int    `json:"bookmarks"`
	FilePath   string `json:"filePath"`
}

func (a *App) buildBackupJSON(passphrase string) ([]byte, error) {
	if strings.TrimSpace(passphrase) == "" {
		return nil, errors.New("请输入导出加密口令")
	}

	servers, err := a.store.ListServers()
	if err != nil {
		return nil, err
	}
	projects, err := a.store.ListProjects()
	if err != nil {
		return nil, err
	}
	pcs, err := a.store.ListProjectContainers(0)
	if err != nil {
		return nil, err
	}
	bookmarks, err := a.store.ListAllBookmarks()
	if err != nil {
		return nil, err
	}

	backupServers := make([]BackupServer, 0, len(servers))
	for _, s := range servers {
		sec, decErr := a.cipher.Decrypt(s.EncryptedSecret)
		if decErr != nil {
			return nil, fmt.Errorf("解密服务器 %s 凭据失败: %w", s.Name, decErr)
		}
		backupServers = append(backupServers, BackupServer{
			ID:       s.ID,
			Name:     s.Name,
			Host:     s.Host,
			Port:     s.Port,
			Username: s.Username,
			AuthType: s.AuthType,
			Secret:   sec,
		})
	}

	payload := BackupPayload{
		Servers:           backupServers,
		Projects:          projects,
		ProjectContainers: pcs,
		ConfigBookmarks:   bookmarks,
	}
	rawPayload, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	encryptedPayload, err := crypto.EncryptWithPassphrase(rawPayload, passphrase)
	if err != nil {
		return nil, err
	}

	env := BackupEnvelope{
		Format:     "lmanger-backup",
		Version:    1,
		Encrypted:  true,
		KDF:        "scrypt-aes256gcm",
		ExportedAt: time.Now().Format(time.RFC3339),
		Payload:    encryptedPayload,
	}
	return json.MarshalIndent(env, "", "  ")
}

func (a *App) restoreBackupJSON(data []byte, passphrase string, replaceExisting bool) (*ImportSummary, error) {
	if strings.TrimSpace(passphrase) == "" {
		return nil, errors.New("请输入解密口令")
	}

	var env BackupEnvelope
	if err := json.Unmarshal(data, &env); err != nil {
		return nil, fmt.Errorf("JSON 文件解析失败: %w", err)
	}
	if env.Format != "lmanger-backup" || !env.Encrypted || env.Payload == "" {
		return nil, errors.New("不是有效的 LManger 加密备份文件")
	}

	rawPayload, err := crypto.DecryptWithPassphrase(env.Payload, passphrase)
	if err != nil {
		return nil, err
	}

	var payload BackupPayload
	if err := json.Unmarshal(rawPayload, &payload); err != nil {
		return nil, fmt.Errorf("解析备份内容失败: %w", err)
	}

	if replaceExisting {
		if err := a.store.ClearAllData(); err != nil {
			return nil, err
		}
		if a.pool != nil {
			existingServers, _ := a.store.ListServers()
			for _, s := range existingServers {
				a.pool.Invalidate(s.ID)
			}
		}
	}

	summary := &ImportSummary{}

	// 1. Restore Servers (deduplicate by host:port:username in merge mode)
	existingServers, err := a.store.ListServers()
	if err != nil {
		return nil, err
	}
	serverKeyToID := make(map[string]int64, len(existingServers))
	for _, s := range existingServers {
		key := fmt.Sprintf("%s:%d:%s", strings.TrimSpace(s.Host), s.Port, strings.TrimSpace(s.Username))
		serverKeyToID[key] = s.ID
	}

	serverIDMap := make(map[int64]int64, len(payload.Servers))
	for _, bs := range payload.Servers {
		encSecret, encErr := a.cipher.Encrypt(bs.Secret)
		if encErr != nil {
			return nil, encErr
		}
		port := bs.Port
		if port <= 0 {
			port = 22
		}
		authType := bs.AuthType
		if authType == "" {
			authType = "password"
		}
		key := fmt.Sprintf("%s:%d:%s", strings.TrimSpace(bs.Host), port, strings.TrimSpace(bs.Username))
		if existingID, ok := serverKeyToID[key]; ok && !replaceExisting {
			if err := a.store.UpdateServer(&db.Server{
				ID:              existingID,
				Name:            bs.Name,
				Host:            bs.Host,
				Port:            port,
				Username:        bs.Username,
				AuthType:        authType,
				EncryptedSecret: encSecret,
			}, bs.Secret != ""); err != nil {
				return nil, err
			}
			if a.pool != nil {
				a.pool.Invalidate(existingID)
			}
			serverIDMap[bs.ID] = existingID
		} else {
			newID, err := a.store.CreateServer(&db.Server{
				Name:            bs.Name,
				Host:            bs.Host,
				Port:            port,
				Username:        bs.Username,
				AuthType:        authType,
				EncryptedSecret: encSecret,
			})
			if err != nil {
				return nil, err
			}
			serverKeyToID[key] = newID
			serverIDMap[bs.ID] = newID
		}
		summary.Servers++
	}

	// 2. Restore Projects (deduplicate by name in merge mode)
	existingProjects, err := a.store.ListProjects()
	if err != nil {
		return nil, err
	}
	projNameToID := make(map[string]int64, len(existingProjects))
	for _, p := range existingProjects {
		projNameToID[p.Name] = p.ID
	}

	projIDMap := make(map[int64]int64, len(payload.Projects))
	for _, bp := range payload.Projects {
		if existingID, ok := projNameToID[bp.Name]; ok && !replaceExisting {
			projIDMap[bp.ID] = existingID
		} else {
			newID, err := a.store.CreateProject(&db.Project{
				Name:        bp.Name,
				Description: bp.Description,
				SortOrder:   bp.SortOrder,
			})
			if err != nil {
				return nil, err
			}
			projNameToID[bp.Name] = newID
			projIDMap[bp.ID] = newID
		}
		summary.Projects++
	}

	// 3. Restore Project Containers
	pcIDMap := make(map[int64]int64, len(payload.ProjectContainers))
	for _, bpc := range payload.ProjectContainers {
		newProjID, okP := projIDMap[bpc.ProjectID]
		newSrvID, okS := serverIDMap[bpc.ServerID]
		if !okP || !okS {
			continue
		}
		newPCID, err := a.store.AddProjectContainer(&db.ProjectContainer{
			ProjectID:         newProjID,
			ServerID:          newSrvID,
			ContainerNameOrID: bpc.ContainerNameOrID,
			RoleTag:           bpc.RoleTag,
			Remark:            bpc.Remark,
		})
		if err != nil {
			return nil, err
		}
		pcIDMap[bpc.ID] = newPCID
		summary.Containers++
	}

	// 4. Restore Config Bookmarks (avoid duplicate remotePath per container)
	for _, bbm := range payload.ConfigBookmarks {
		newPCID, ok := pcIDMap[bbm.ProjectContainerID]
		if !ok {
			continue
		}
		existingBms, _ := a.store.ListBookmarks(newPCID)
		dup := false
		for _, eb := range existingBms {
			if eb.RemotePath == bbm.RemotePath {
				dup = true
				break
			}
		}
		if dup {
			continue
		}
		if _, err := a.store.CreateBookmark(&db.ConfigBookmark{
			ProjectContainerID: newPCID,
			Title:              bbm.Title,
			RemotePath:         bbm.RemotePath,
		}); err != nil {
			return nil, err
		}
		summary.Bookmarks++
	}

	return summary, nil
}

// ExportConfig encrypts all servers (with passwords/keys), projects, container bindings, and bookmarks into a JSON file.
func (a *App) ExportConfig(passphrase string) (string, error) {
	data, err := a.buildBackupJSON(passphrase)
	if err != nil {
		return "", err
	}

	defaultName := fmt.Sprintf("lmanger-backup-%s.json", time.Now().Format("20060102-150405"))
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "导出加密配置 (JSON)",
		DefaultFilename: defaultName,
		Filters: []runtime.FileFilter{
			{DisplayName: "LManger Backup JSON (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return "", err
	}
	if savePath == "" {
		return "", nil // user cancelled
	}

	if err := os.WriteFile(savePath, data, 0600); err != nil {
		return "", err
	}
	return savePath, nil
}

// ImportConfig decrypts a JSON backup file and merges or replaces local servers, projects, containers, and bookmarks.
func (a *App) ImportConfig(passphrase string, replaceExisting bool) (*ImportSummary, error) {
	if strings.TrimSpace(passphrase) == "" {
		return nil, errors.New("请输入解密口令")
	}

	filePath, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要导入的加密配置文件 (JSON)",
		Filters: []runtime.FileFilter{
			{DisplayName: "LManger Backup JSON (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return nil, err
	}
	if filePath == "" {
		return nil, nil // user cancelled
	}

	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	summary, err := a.restoreBackupJSON(data, passphrase, replaceExisting)
	if err != nil {
		return nil, err
	}
	summary.FilePath = filePath
	go a.emitAllMetrics()
	return summary, nil
}
