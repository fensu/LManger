package db

import (
	"testing"
)

func TestStoreCRUD(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer store.Close()

	srvID, err := store.CreateServer(&Server{
		Name:            "prod-01",
		Host:            "10.0.0.10",
		Port:            22,
		Username:        "root",
		AuthType:        "password",
		EncryptedSecret: "enc-secret",
	})
	if err != nil || srvID == 0 {
		t.Fatalf("CreateServer failed: id=%d err=%v", srvID, err)
	}

	projID, err := store.CreateProject(&Project{
		Name:        "E-Commerce",
		Description: "Core cluster",
	})
	if err != nil || projID == 0 {
		t.Fatalf("CreateProject failed: id=%d err=%v", projID, err)
	}

	pcID, err := store.AddProjectContainer(&ProjectContainer{
		ProjectID:         projID,
		ServerID:          srvID,
		ContainerNameOrID: "order-service",
		RoleTag:           "backend",
	})
	if err != nil || pcID == 0 {
		t.Fatalf("AddProjectContainer failed: id=%d err=%v", pcID, err)
	}

	bmID, err := store.CreateBookmark(&ConfigBookmark{
		ProjectContainerID: pcID,
		Title:              "application-prod.yml",
		RemotePath:         "/data/order/application-prod.yml",
	})
	if err != nil || bmID == 0 {
		t.Fatalf("CreateBookmark failed: id=%d err=%v", bmID, err)
	}

	bms, err := store.ListBookmarks(pcID)
	if err != nil || len(bms) != 1 || bms[0].Title != "application-prod.yml" {
		t.Fatalf("ListBookmarks unexpected: %+v err=%v", bms, err)
	}

	// Cascade delete on project
	if err := store.DeleteProject(projID); err != nil {
		t.Fatalf("DeleteProject failed: %v", err)
	}
	pcs, err := store.ListProjectContainers(0)
	if err != nil || len(pcs) != 0 {
		t.Fatalf("expected 0 project_containers after cascade, got %d", len(pcs))
	}
}
