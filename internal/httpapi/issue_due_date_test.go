package httpapi

import (
	"net/http"
	"path/filepath"
	"testing"

	"agentflow/internal/domain"
	"agentflow/internal/engine"
	"agentflow/internal/repo"
	"agentflow/internal/runtime"
	"agentflow/internal/tracker"
)

func TestIssueDueDateIsKeptUntilExplicitlyChanged(t *testing.T) {
	st, err := repo.OpenTest()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(st.Close)
	if err := st.PutProject(domain.Project{ID: "due", Name: "Due", OwnerID: 1}); err != nil {
		t.Fatal(err)
	}
	h := New(st, engine.New(st, runtime.NewManager(filepath.Join(t.TempDir(), "workspaces"))), tracker.NewService(), "", "")
	created := requestJSON[domain.Issue](t, h, http.MethodPost, "/api/issues", map[string]any{"projectId": "due", "title": "关卡一", "dueDate": " 2027-01-15 "}, http.StatusOK)
	if created.DueDate != "2027-01-15" {
		t.Fatalf("due date not stored: %q", created.DueDate)
	}
	kept := requestJSON[domain.Issue](t, h, http.MethodPut, "/api/issues", map[string]any{"id": created.ID, "title": "关卡一（改）"}, http.StatusOK)
	if kept.DueDate != "2027-01-15" {
		t.Fatalf("an edit without dueDate dropped it: %q", kept.DueDate)
	}
	bad := requestJSON[map[string]string](t, h, http.MethodPut, "/api/issues", map[string]any{"id": created.ID, "dueDate": "2027/01/15"}, http.StatusBadRequest)
	if bad["error"] == "" {
		t.Fatal("malformed due date accepted")
	}
	cleared := requestJSON[domain.Issue](t, h, http.MethodPut, "/api/issues", map[string]any{"id": created.ID, "dueDate": ""}, http.StatusOK)
	if cleared.DueDate != "" {
		t.Fatalf("empty dueDate must clear it: %q", cleared.DueDate)
	}
}
