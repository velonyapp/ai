package vo

import "errors"

var (
	ErrVisibilityInvalid = errors.New("invalid visibility")
)

type Visibility string

const (
	VisibilityPrivate Visibility = "PRIVATE"
	VisibilityPublic  Visibility = "PUBLIC"
)

func NewVisibility(value string) (Visibility, error) {
	visibility := Visibility(value)

	switch visibility {
	case VisibilityPrivate,
		VisibilityPublic:
		return visibility, nil
	default:
		return "", ErrVisibilityInvalid
	}
}

func (v Visibility) String() string {
	return string(v)
}

func (v Visibility) Equal(other Visibility) bool {
	return v == other
}
