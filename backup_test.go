package main

import (
	"testing"

	"LManger/internal/crypto"
	"LManger/internal/db"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	c, err := crypto.NewCipher(dir)
	if err != nil {
		t.Fatalf("NewCipher: %v", err)
	}
	s, err := db.Open(dir)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return &App{store: s, cipher: c}
}

func TestEncryptedBackupExportImport(t *testing.T) {
	src := newTestApp(t)

	encPwd, err := src.cipher.Encrypt("TopSecretSSH#2026")
	if err != nil {
		t.Fatal(err)
	}
	srvID, err := src.store.CreateServer(&db.Server{
		Name:            "prod-node-1",
		Host:            "192.168.10.21",
		Port:            22,
		Username:        "root",
		AuthType:        "password",
		EncryptedSecret: encPwd,
	})
	if err != nil {
		t.Fatal(err)
	}
	projID, err := src.store.CreateProject(&db.Project{
		Name:        "AI-Platform",
		Description: "LLM services",
	})
	if err != nil {
		t.Fatal(err)
	}
	pcID, err := src.store.AddProjectContainer(&db.ProjectContainer{
		ProjectID:         projID,
		ServerID:          srvID,
		ContainerNameOrID: "api-gateway",
		RoleTag:           "backend",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := src.store.CreateBookmark(&db.ConfigBookmark{
		ProjectContainerID: pcID,
		Title:              "nginx.conf",
		RemotePath:         "/etc/nginx/nginx.conf",
	}); err != nil {
		t.Fatal(err)
	}

	// Export with passphrase
	jsonBytes, err := src.buildBackupJSON("MyBackupPass123!")
	if err != nil {
		t.Fatalf("buildBackupJSON failed: %v", err)
	}

	// Import into a brand new machine (different master.key!)
	dst := newTestApp(t)

	// Wrong passphrase must fail
	if _, err := dst.restoreBackupJSON(jsonBytes, "WrongPass", false); err == nil {
		t.Fatalf("expected error with wrong passphrase")
	}

	// Correct passphrase must succeed and preserve decrypted SSH password
	summary, err := dst.restoreBackupJSON(jsonBytes, "MyBackupPass123!", false)
	if err != nil {
		t.Fatalf("restoreBackupJSON failed: %v", err)
	}
	if summary.Servers != 1 || summary.Projects != 1 || summary.Containers != 1 || summary.Bookmarks != 1 {
		t.Fatalf("unexpected summary: %+v", summary)
	}

	srvs, err := dst.store.ListServers()
	if err != nil || len(srvs) != 1 {
		t.Fatalf("expected 1 server, got %d, err=%v", len(srvs), err)
	}
	gotPwd, err := dst.cipher.Decrypt(srvs[0].EncryptedSecret)
	if err != nil || gotPwd != "TopSecretSSH#2026" {
		t.Fatalf("expected decrypted password to match, got %q err=%v", gotPwd, err)
	}
}
