package lansync

import (
	"testing"

	"LManger/internal/db"
)

func TestLanSyncDiffAndMerge(t *testing.T) {
	srcStore, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer srcStore.Close()

	dstStore, err := db.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer dstStore.Close()

	// Colleague (src) has server 10.0.0.5, remark, project + bookmark
	s1, _ := srcStore.CreateServer(&db.Server{Name: "gz-prod", Host: "10.0.0.5", Port: 22, Username: "root", EncryptedSecret: "SECRET_SHOULD_NEVER_SYNC"})
	_ = srcStore.UpsertContainerNote(&db.ContainerNote{ServerID: s1, ContainerName: "order-api", Remark: "订单核心服务(张三)"})
	p1, _ := srcStore.CreateProject(&db.Project{Name: "广州电商", Description: "核心交易"})
	pc1, _ := srcStore.AddProjectContainer(&db.ProjectContainer{ProjectID: p1, ServerID: s1, ContainerNameOrID: "order-api", RoleTag: "backend"})
	_, _ = srcStore.CreateBookmark(&db.ConfigBookmark{ProjectContainerID: pc1, Title: "application.yaml", RemotePath: "/app/application.yaml"})

	// Local (dst) has the same host IP under a different nickname and a conflicting note
	d1, _ := dstStore.CreateServer(&db.Server{Name: "my-prod", Host: "10.0.0.5", Port: 22, Username: "ops", EncryptedSecret: "MY_OWN_SECRET"})
	_ = dstStore.UpsertContainerNote(&db.ContainerNote{ServerID: d1, ContainerName: "order-api", Remark: "旧备注"})

	srcSvc := NewService(srcStore)
	snap, err := srcSvc.BuildLocalSnapshot()
	if err != nil {
		t.Fatalf("BuildLocalSnapshot: %v", err)
	}

	dstSvc := NewService(dstStore)
	diff, err := dstSvc.ComputeDiff(snap, "192.168.1.55:19876")
	if err != nil {
		t.Fatalf("ComputeDiff: %v", err)
	}
	if len(diff.NoteDiffs) != 1 || diff.NoteDiffs[0].Status != "conflict" {
		t.Fatalf("expected 1 conflict note diff, got %+v", diff.NoteDiffs)
	}
	if len(diff.ProjectDiffs) != 1 || diff.ProjectDiffs[0].Status != "new" {
		t.Fatalf("expected 1 new project diff, got %+v", diff.ProjectDiffs)
	}

	// Apply decisions
	summary, err := dstSvc.ApplyDecisions(ApplyRequest{
		Notes: []NoteDecision{{
			ServerID:      diff.NoteDiffs[0].ServerID,
			ContainerName: diff.NoteDiffs[0].ContainerName,
			Action:        "take_remote",
			RemoteRemark:  diff.NoteDiffs[0].RemoteRemark,
		}},
		Projects: []ProjectDecision{{
			ProjectName:   diff.ProjectDiffs[0].ProjectName,
			Action:        "merge_take_remote",
			RemoteProject: diff.ProjectDiffs[0].RemoteProject,
		}},
	})
	if err != nil {
		t.Fatalf("ApplyDecisions: %v", err)
	}
	if summary.AppliedNotes != 1 || summary.AppliedProjects != 1 || summary.AddedContainers != 1 || summary.AddedBookmarks != 1 {
		t.Fatalf("unexpected apply summary: %+v", summary)
	}

	// Verify local server secret was untouched
	srvAfter, _ := dstStore.GetServer(d1)
	if srvAfter.EncryptedSecret != "MY_OWN_SECRET" {
		t.Fatalf("local server secret was unexpectedly altered")
	}
}
