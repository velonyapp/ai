package service

import (
	"errors"

	"github.com/velonyapp/ai/internal/domain/entity"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrCannotUpdateModel = errors.New("cannot update model")
	ErrCannotDeleteModel = errors.New("cannot delete model")
)

type ModelPolicy struct{}

func NewModelPolicy() *ModelPolicy {
	return &ModelPolicy{}
}

func (p *ModelPolicy) CanUpdate(actorID vo.UserID, model *entity.Model) error {
	if model.UserID().Equal(actorID) {
		return nil
	}

	return ErrCannotUpdateModel
}

func (p *ModelPolicy) CanDelete(actorID vo.UserID, model *entity.Model) error {
	if model.UserID().Equal(actorID) {
		return nil
	}

	return ErrCannotDeleteModel
}

