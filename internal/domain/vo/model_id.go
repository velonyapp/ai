package vo

import (
	"errors"

	"github.com/google/uuid"
)

type ModelID struct {
	value string
}

var (
	ErrModelIDInvalid = errors.New("invalid model ID")
)

func NewModelID(value string) (ModelID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return ModelID{}, ErrModelIDInvalid
	}

	return ModelID{value: id.String()}, nil
}

func GenerateModelID() ModelID {
	return ModelID{
		value: uuid.Must(uuid.NewV7()).String(),
	}
}

func (id ModelID) String() string {
	return id.value
}

func (id ModelID) Equal(other ModelID) bool {
	return id.value == other.value
}
