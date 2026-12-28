package vo

import "errors"

var (
	ErrModelProviderInvalid = errors.New("invalid model provider")
)

type ModelProvider string

const (
	ModelProviderOpenAICompatible ModelProvider = "OPENAI_COMPATIBLE"
	ModelProviderOpenAIResponses  ModelProvider = "OPENAI_RESPONSES"
	ModelProviderAnthropic        ModelProvider = "ANTHROPIC"
	ModelProviderGemini           ModelProvider = "GEMINI"
)

func NewModelProvider(value string) (ModelProvider, error) {
	provider := ModelProvider(value)

	switch provider {
	case ModelProviderOpenAICompatible,
		ModelProviderOpenAIResponses,
		ModelProviderAnthropic,
		ModelProviderGemini:
		return provider, nil
	default:
		return "", ErrModelProviderInvalid
	}
}

func (p ModelProvider) String() string {
	return string(p)
}

func (p ModelProvider) Equal(other ModelProvider) bool {
	return p == other
}
