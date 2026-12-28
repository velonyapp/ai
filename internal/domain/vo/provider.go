package vo

import "errors"

var (
	ErrProviderInvalid = errors.New("invalid provider")
)

type Provider string

const (
	ProviderOpenAICompatible Provider = "OPENAI_COMPATIBLE"
	ProviderOpenAIResponses  Provider = "OPENAI_RESPONSES"
	ProviderAnthropic        Provider = "ANTHROPIC"
	ProviderGemini           Provider = "GEMINI"
)

func NewProvider(value string) (Provider, error) {
	provider := Provider(value)

	switch provider {
	case ProviderOpenAICompatible,
		ProviderOpenAIResponses,
		ProviderAnthropic,
		ProviderGemini:
		return provider, nil
	default:
		return "", ErrProviderInvalid
	}
}

func (p Provider) String() string {
	return string(p)
}

func (p Provider) Equal(other Provider) bool {
	return p == other
}
