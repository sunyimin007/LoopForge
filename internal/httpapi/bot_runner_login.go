package httpapi

import (
	"agentflow/internal/domain"
	"errors"
	"strings"
)

// botRunnerLoginEngines lists the CLIs a Bot reply may run with the sender's
// own machine login, in the order tried when the Bot does not pin a CLI.
var botRunnerLoginEngines = []string{assistantEngineClaude, assistantEngineCodex}

// botLoginRunner returns the sender's own online execution machine that
// reports engine and runs it with its local login. Only the machine's owner may use that login,
// matching personal conversations; shared machines never lend it out.
func (h *assistantHandlers) botLoginRunner(user domain.User, projectID, engine string) domain.Runner {
	if h == nil || h.repo == nil || h.runnerControls == nil || user.ID == 0 || !assistantSupportsRunnerLogin(engine) {
		return domain.Runner{}
	}
	for _, runner := range h.repo.Runners() {
		if runner.OwnerUserID != user.ID || runner.Status != domain.RunnerStatusOnline {
			continue
		}
		if !runner.SupportsConversationCLI() || !runner.SupportsCLISettings() || !runner.SupportsProvider(engine) || !runnerUsesLocalLogin(runner, engine) {
			continue
		}
		if !h.canUseBoundRunner(runner, projectID, user.ID, false) {
			continue
		}
		return runner
	}
	return domain.Runner{}
}

// botReplyModel resolves the model for a Bot reply. Personal keys keep their
// existing behaviour. Without a key for the selected CLI, the reply runs on the
// sender's own machine when it is online and logged in to that CLI, so a
// subscription login works in IM chats as it does in the web conversation.
func (h *assistantHandlers) botReplyModel(user domain.User, bot domain.NotificationBot) (string, domain.Runner, error) {
	model, err := resolveFeatureModel(user, bot.Model)
	if err == nil || errors.Is(err, errFeatureModel) {
		return model, domain.Runner{}, err
	}
	requested, normErr := normalizeFeatureModel(bot.Model)
	if normErr != nil {
		return "", domain.Runner{}, err
	}
	engines := botRunnerLoginEngines
	id := assistantDefaultModel
	if requested != assistantDefaultModel {
		var engine string
		engine, id = assistantModelEngine(requested)
		engines = []string{engine}
	} else if preferred := strings.TrimSpace(user.AssistantDefaults.Executor); assistantSupportsRunnerLogin(preferred) {
		engines = append([]string{preferred}, engines...)
	}
	for _, engine := range engines {
		runner := h.botLoginRunner(user, bot.ProjectID, engine)
		if runner.ID == "" {
			continue
		}
		if id == "" || id == assistantDefaultModel {
			if defaults := user.AssistantDefaults; defaults.Executor == engine && strings.TrimSpace(defaults.Model) != "" {
				id = strings.TrimSpace(defaults.Model)
			} else {
				id = assistantDefaultModel
			}
		}
		return engine + ":" + id, runner, nil
	}
	return "", domain.Runner{}, err
}
