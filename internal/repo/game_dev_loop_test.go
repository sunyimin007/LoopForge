package repo

import (
	"agentflow/internal/domain"
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

func gameDevTemplate(t *testing.T) GenericTemplate {
	t.Helper()
	raw, err := os.ReadFile("../../migrations/057_game_dev_loop.sql")
	if err != nil {
		t.Fatal(err)
	}
	pattern := regexp.MustCompile(`^INSERT IGNORE INTO generic_templates .*VALUES \('([^']*)','[^']*','(.*)',UTC_TIMESTAMP\(\)\);$`)
	for _, line := range strings.Split(string(raw), "\n") {
		match := pattern.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		var template GenericTemplate
		payload := strings.NewReplacer(`\\`, `\`, `''`, `'`).Replace(match[2])
		if err := json.Unmarshal([]byte(payload), &template); err != nil {
			t.Fatal(err)
		}
		if match[1] != template.Workflow.ID {
			t.Fatalf("row id %q does not match workflow id %q", match[1], template.Workflow.ID)
		}
		return template
	}
	t.Fatal("game dev template row missing")
	return GenericTemplate{}
}

func TestGameDevLoopTemplateIsValid(t *testing.T) {
	template := gameDevTemplate(t)
	wf := template.Workflow
	for name, err := range map[string]error{
		"dag":         domain.ValidateWorkflowDAG(wf),
		"reject":      domain.ValidateWorkflowRejectTargets(wf),
		"preparation": domain.ValidateWorkflowPreparation(wf),
		"metrics":     domain.ValidateWorkflowMetricStages(wf),
		"approvers":   domain.ValidateWorkflowApprovers(wf),
	} {
		if err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	agents := map[string]domain.AgentDefinition{}
	for _, agent := range template.Agents {
		agents[agent.ID] = agent
		if !strings.Contains(agent.Prompt, "{{input}}") {
			t.Errorf("role %s drops the run input", agent.ID)
		}
		for _, rule := range agent.Rules {
			found := false
			for _, r := range template.Rules {
				found = found || r.ID == rule
			}
			if !found {
				t.Errorf("role %s references rule %s missing from the template", agent.ID, rule)
			}
		}
	}
	approvals := 0
	for _, node := range wf.Nodes {
		switch node.Type {
		case "approval":
			approvals++
			if node.RejectTo == "" {
				t.Errorf("approval %s has no rework target", node.ID)
			}
		case "agent":
			if _, ok := agents[node.AgentID]; !ok {
				t.Errorf("node %s references missing role %s", node.ID, node.AgentID)
			}
			if len(node.ArtifactOutputs) != 1 || !node.ArtifactOutputs[0].Required {
				t.Errorf("node %s must publish one required artifact", node.ID)
			}
		}
	}
	if approvals != 3 {
		t.Errorf("want 3 human gates (concept, plan, playtest), got %d", approvals)
	}
}
