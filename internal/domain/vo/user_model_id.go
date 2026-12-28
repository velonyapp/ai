package vo

import (
	"errors"

	"github.com/google/uuid"
)

type UserModelID struct {
	value string
}

var (
	ErrUserModelIDInvalid = errors.New("invalid user model ID")
)

func NewUserModelID(value string) (UserModelID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return UserModelID{}, ErrUserModelIDInvalid
	}

	return UserModelID{value: id.String()}, nil
}

func GenerateUserModelID() UserModelID {
	return UserModelID{
		value: uuid.Must(uuid.NewV7()).String(),
	}
}

func (id UserModelID) String() string {
	return id.value
}

func (id UserModelID) Equal(other UserModelID) bool {
	return id.value == other.value
}
