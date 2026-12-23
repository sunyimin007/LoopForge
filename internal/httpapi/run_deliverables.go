package httpapi

import (
	"strconv"
	"strings"
	"time"

	"agentflow/internal/domain"

	"github.com/gin-gonic/gin"
)

// deliverableRunWindow caps how many recent runs the deliverables library
// scans, so the page stays fast on long-lived installs.
const deliverableRunWindow = 300

type deliverableItem struct {
	ID           string    `json:"id"`
	RunID        string    `json:"runId"`
	NodeID       string    `json:"nodeId"`
	Attempt      int       `json:"attempt"`
	Name         string    `json:"name"`
	Path         string    `json:"path"`
	MediaType    string    `json:"mediaType"`
	Size         int64     `json:"size"`
	CreatedAt    time.Time `json:"createdAt"`
	RunStatus    string    `json:"runStatus"`
	WorkflowID   string    `json:"workflowId,omitempty"`
	WorkflowName string    `json:"workflowName,omitempty"`
	ProjectID    string    `json:"projectId,omitempty"`
	IssueID      string    `json:"issueId,omitempty"`
	IssueTitle   string    `json:"issueTitle,omitempty"`
}

// deliverables lists the files LOOP runs produced, across runs, for the
// deliverables library page. Visibility follows the runs list.
func (h *runsHandlers) deliverables(c *gin.Context) {
	projectID := strings.TrimSpace(c.Query("projectId"))
	runs, err := h.repo.RunSummariesFor(domain.AnalyticsFilter{ProjectID: projectID}, "")
	if err != nil {
		respond(c, err)
		return
	}
	issues := map[string]domain.Issue{}
	for _, issue := range h.repo.Issues() {
		issues[issue.ID] = issue
	}
	runs = h.visibleRunSummaries(c.Request, runs)
	byID := map[string]domain.Run{}
	ids := make([]string, 0, min(len(runs), deliverableRunWindow))
	for _, run := range runs {
		if run.IsPersonalWorkspace() {
			continue
		}
		pid := domain.RunProjectID(run, issues[run.ExecutionContext.IssueID].ProjectID)
		if projectID != "" && pid != projectID {
			continue
		}
		byID[run.ID] = run
		ids = append(ids, run.ID)
		if len(ids) >= deliverableRunWindow {
			break
		}
	}
	limit, _ := strconv.Atoi(c.Query("limit"))
	arts, err := h.repo.DeliverableArtifacts(ids, limit)
	if err != nil {
		respond(c, err)
		return
	}
	out := make([]deliverableItem, 0, len(arts))
	for _, a := range arts {
		run := byID[a.RunID]
		issue := issues[run.ExecutionContext.IssueID]
		out = append(out, deliverableItem{
			ID: a.ID, RunID: a.RunID, NodeID: a.NodeID, Attempt: a.Attempt,
			Name: a.Name, Path: a.Path, MediaType: a.MediaType, Size: a.Size, CreatedAt: a.CreatedAt,
			RunStatus: run.Status, WorkflowID: run.WorkflowID, WorkflowName: run.WorkflowSnapshot.Name,
			ProjectID: domain.RunProjectID(run, issue.ProjectID), IssueID: issue.ID, IssueTitle: issue.Title,
		})
	}
	c.JSON(200, out)
}
