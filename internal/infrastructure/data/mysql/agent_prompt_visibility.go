package mysql

const (
	agentPromptVisibilityPrivate uint8 = 1
	agentPromptVisibilityPublic  uint8 = 2
)

func parseAgentPromptVisibility(visibility uint8) string {
	switch visibility {
	case agentPromptVisibilityPrivate:
		return "PRIVATE"
	case agentPromptVisibilityPublic:
		return "PUBLIC"
	default:
		return ""
	}
}

func formatAgentPromptVisibility(visibility string) uint8 {
	switch visibility {
	case "PRIVATE":
		return agentPromptVisibilityPrivate
	case "PUBLIC":
		return agentPromptVisibilityPublic
	default:
		return 0
	}
}
