package vo

import (
	"errors"

	"github.com/google/uuid"
)

type UserAgentID struct {
	value string
}

var (
	ErrUserAgentIDInvalid = errors.New("invalid user agent ID")
)

func NewUserAgentID(value string) (UserAgentID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return UserAgentID{}, ErrUserAgentIDInvalid
	}

	return UserAgentID{value: id.String()}, nil
}

func GenerateUserAgentID() UserAgentID {
	return UserAgentID{
		value: uuid.Must(uuid.NewV7()).String(),
	}
}

func (id UserAgentID) String() string {
	return id.value
}

func (id UserAgentID) Equal(other UserAgentID) bool {
	return id.value == other.value
}
