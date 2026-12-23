package httpapi

import (
	"testing"

	"agentflow/internal/domain"
)

func botLoginFixture(t *testing.T) (*assistantHandlers, domain.User, domain.Runner) {
	t.Helper()
	h, owner := workbenchFixture(t)
	if err := h.repo.PutUser(domain.User{LoginName: "subscription-only"}); err != nil {
		t.Fatal(err)
	}
	user, _ := h.repo.UserByLoginName("subscription-only")
	project, _ := h.repo.Project("workbench")
	project.Members = append(project.Members, domain.ProjectMember{UserID: user.ID, Role: domain.ProjectRoleMember})
	if err := h.repo.PutProject(project); err != nil {
		t.Fatal(err)
	}
	_ = owner
	runner := domain.Runner{ID: "mac", OwnerUserID: user.ID, Status: domain.RunnerStatusOnline, RunnerVersion: domain.RunnerVersionCLISettings,
		Runtimes: []domain.RunnerRuntime{{Provider: "claude-code", AuthMode: domain.RuntimeAuthLocal}}}
	if err := h.repo.PutRunner(runner); err != nil {
		t.Fatal(err)
	}
	h.runnerControls = quietRunnerHub()
	return h, user, runner
}

func TestBotReplyUsesSendersOwnMachineLogin(t *testing.T) {
	h, user, runner := botLoginFixture(t)
	bot := domain.NotificationBot{ProjectID: "workbench"}
	model, got, err := h.botReplyModel(user, bot)
	if err != nil || got.ID != runner.ID || model != "claude-code:default" {
		t.Fatalf("want claude-code on %s, got model=%q runner=%q err=%v", runner.ID, model, got.ID, err)
	}
	bot.Model = "claude-code:sonnet"
	if model, got, err = h.botReplyModel(user, bot); err != nil || got.ID != runner.ID || model != "claude-code:sonnet" {
		t.Fatalf("pinned model lost: model=%q runner=%q err=%v", model, got.ID, err)
	}
}

func TestBotReplyMachineLoginStaysWithItsOwner(t *testing.T) {
	h, user, runner := botLoginFixture(t)
	bot := domain.NotificationBot{ProjectID: "workbench"}
	cases := map[string]func(*domain.Runner){
		"other owner": func(r *domain.Runner) { r.OwnerUserID = user.ID + 100 },
		"offline":     func(r *domain.Runner) { r.Status = domain.RunnerStatusOffline },
		"api key mode": func(r *domain.Runner) {
			r.Runtimes = []domain.RunnerRuntime{{Provider: "claude-code", AuthMode: domain.RuntimeAuthPersonal}}
		},
		"old runner": func(r *domain.Runner) { r.RunnerVersion = "0.0.1" },
	}
	for name, mutate := range cases {
		row := runner
		row.Runtimes = append([]domain.RunnerRuntime(nil), runner.Runtimes...)
		mutate(&row)
		if err := h.repo.PutRunner(row); err != nil {
			t.Fatal(err)
		}
		if _, got, err := h.botReplyModel(user, bot); err == nil || got.ID != "" {
			t.Errorf("%s: reply must not use the machine, got runner=%q err=%v", name, got.ID, err)
		}
	}
	if err := h.repo.PutRunner(runner); err != nil {
		t.Fatal(err)
	}
	bot.Model = "codex:default"
	if _, got, err := h.botReplyModel(user, bot); err == nil || got.ID != "" {
		t.Fatalf("a Bot pinned to Codex must not borrow the Claude login: runner=%q err=%v", got.ID, err)
	}
}

func TestBotReplyPrefersPersonalKey(t *testing.T) {
	h, user, _ := botLoginFixture(t)
	user.ClaudeCodeAPIKey = "test-only"
	model, got, err := h.botReplyModel(user, domain.NotificationBot{ProjectID: "workbench", Model: "claude-code:default"})
	if err != nil || got.ID != "" || model == "" {
		t.Fatalf("personal key should keep the platform execution path: model=%q runner=%q err=%v", model, got.ID, err)
	}
}
