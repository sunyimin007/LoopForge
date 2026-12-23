package httpapi

import (
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"agentflow/internal/domain"
	"agentflow/internal/engine"
	"agentflow/internal/repo"
	"agentflow/internal/runtime"
	"agentflow/internal/tracker"
)

func TestDeliverablesListLatestAttemptPerFile(t *testing.T) {
	st, err := repo.OpenTest()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	for _, p := range []string{"game", "other"} {
		if err := st.PutProject(domain.Project{ID: p, Name: p, OwnerID: 1}); err != nil {
			t.Fatal(err)
		}
	}
	h := New(st, engine.New(st, runtime.NewManager(filepath.Join(t.TempDir(), "workspaces"))), tracker.NewService(), "", "")
	issue := requestJSON[domain.Issue](t, h, http.MethodPost, "/api/issues", map[string]any{"projectId": "game", "title": "跳跃小游戏"}, http.StatusOK)
	now := time.Now().UTC()
	put := func(id, project, issueID string, arts []domain.Artifact) {
		t.Helper()
		if err := st.PutRun(domain.Run{
			ID: id, Status: "completed", WorkflowID: "game-dev",
			WorkflowSnapshot: domain.WorkflowDefinition{ID: "game-dev", Name: "游戏开发 LOOP"},
			ExecutionContext: domain.TelemetryContext{ProjectID: project, IssueID: issueID},
			Nodes:            map[string]*domain.NodeRun{"concept": {NodeID: "concept", Status: "completed"}},
			Artifacts:        arts,
		}); err != nil {
			t.Fatal(err)
		}
	}
	put("run-game", "game", issue.ID, []domain.Artifact{
		{ID: "a1", RunID: "run-game", NodeID: "concept", Attempt: 1, Name: "gdd.md", Path: "gdd.md", Content: "v1", CreatedAt: now.Add(-time.Minute)},
		{ID: "a2", RunID: "run-game", NodeID: "concept", Attempt: 2, Name: "gdd.md", Path: "gdd.md", Content: "v2", CreatedAt: now},
		{ID: "a3", RunID: "run-game", NodeID: "qa", Attempt: 1, Name: "test-report.md", Path: "test-report.md", Content: "ok", CreatedAt: now},
	})
	put("run-other", "other", "", []domain.Artifact{{ID: "b1", RunID: "run-other", NodeID: "x", Attempt: 1, Name: "notes.md", Path: "notes.md", Content: "x", CreatedAt: now}})

	list := requestJSON[[]deliverableItem](t, h, http.MethodGet, "/api/deliverables?projectId=game", nil, http.StatusOK)
	if len(list) != 2 {
		t.Fatalf("want 2 deliverables (latest gdd + test report), got %d: %+v", len(list), list)
	}
	byPath := map[string]deliverableItem{}
	for _, d := range list {
		byPath[d.Path] = d
	}
	gdd, ok := byPath["gdd.md"]
	if !ok || gdd.ID != "a2" || gdd.Attempt != 2 {
		t.Fatalf("gdd must be the reworked attempt: %+v", gdd)
	}
	if gdd.IssueTitle != "跳跃小游戏" || gdd.WorkflowName != "游戏开发 LOOP" || gdd.ProjectID != "game" {
		t.Fatalf("missing context on deliverable: %+v", gdd)
	}
	all := requestJSON[[]deliverableItem](t, h, http.MethodGet, "/api/deliverables", nil, http.StatusOK)
	if len(all) != 3 {
		t.Fatalf("unfiltered list should hold both projects' files, got %d", len(all))
	}
}
