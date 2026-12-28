package vo

import "errors"

var (
	ErrPromptVisibilityInvalid = errors.New("invalid prompt visibility")
)

type PromptVisibility string

const (
	PromptVisibilityPrivate PromptVisibility = "PRIVATE"
	PromptVisibilityPublic  PromptVisibility = "PUBLIC"
)

func NewPromptVisibility(value string) (PromptVisibility, error) {
	visibility := PromptVisibility(value)

	switch visibility {
	case PromptVisibilityPrivate,
		PromptVisibilityPublic:
		return visibility, nil
	default:
		return "", ErrPromptVisibilityInvalid
	}
}

func (v PromptVisibility) String() string {
	return string(v)
}

func (v PromptVisibility) Equal(other PromptVisibility) bool {
	return v == other
}
