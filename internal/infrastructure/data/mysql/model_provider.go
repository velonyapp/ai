package mysql

const (
	modelProviderOpenAICompatible uint8 = 1
	modelProviderOpenAIResponses  uint8 = 2
	modelProviderAnthropic        uint8 = 3
	modelProviderGemini           uint8 = 4
)

func parseModelProvider(provider uint8) string {
	switch provider {
	case modelProviderOpenAICompatible:
		return "OPENAI_COMPATIBLE"
	case modelProviderOpenAIResponses:
		return "OPENAI_RESPONSES"
	case modelProviderAnthropic:
		return "ANTHROPIC"
	case modelProviderGemini:
		return "GEMINI"
	default:
		return ""
	}
}

func formatModelProvider(provider string) uint8 {
	switch provider {
	case "OPENAI_COMPATIBLE":
		return modelProviderOpenAICompatible
	case "OPENAI_RESPONSES":
		return modelProviderOpenAIResponses
	case "ANTHROPIC":
		return modelProviderAnthropic
	case "GEMINI":
		return modelProviderGemini
	default:
		return 0
	}
}
