package service

import (
	"errors"

	"github.com/velonyapp/ai/internal/domain/entity"
)

var (
	ErrCannotUpdateModel      = errors.New("cannot update model")
	ErrCannotDeleteModel      = errors.New("cannot delete model")
	ErrCannotRemoveOwnedModel = errors.New("cannot remove owned model")
	ErrCannotUpdateAgent      = errors.New("cannot update agent")
	ErrCannotDeleteAgent      = errors.New("cannot delete agent")
	ErrCannotRemoveOwnedAgent = errors.New("cannot remove owned agent")
)

type UserPolicy struct{}

func NewUserPolicy() *UserPolicy {
	return &UserPolicy{}
}

func (p *UserPolicy) CanCreateModel(user *entity.User) error {
	return nil
}

func (p *UserPolicy) CanUpdateModel(user *entity.User, model *entity.Model) error {
	if model.UserID().Equal(user.ID()) {
		return nil
	}

	return ErrCannotUpdateModel
}

func (p *UserPolicy) CanDeleteModel(user *entity.User, model *entity.Model) error {
	if model.UserID().Equal(user.ID()) {
		return nil
	}

	return ErrCannotDeleteModel
}

func (p *UserPolicy) CanAddModel(user *entity.User, model *entity.Model) error {
	return nil
}

func (p *UserPolicy) CanRemoveModel(user *entity.User, model *entity.Model) error {
	if model.UserID().Equal(user.ID()) {
		return ErrCannotRemoveOwnedModel
	}

	return nil
}

func (p *UserPolicy) CanCreateAgent(user *entity.User) error {
	return nil
}

func (p *UserPolicy) CanUpdateAgent(user *entity.User, agent *entity.Agent) error {
	if agent.UserID().Equal(user.ID()) {
		return nil
	}

	return ErrCannotUpdateAgent
}

func (p *UserPolicy) CanDeleteAgent(user *entity.User, agent *entity.Agent) error {
	if agent.UserID().Equal(user.ID()) {
		return nil
	}

	return ErrCannotDeleteAgent
}

func (p *UserPolicy) CanAddAgent(user *entity.User, agent *entity.Agent) error {
	return nil
}

func (p *UserPolicy) CanRemoveAgent(user *entity.User, agent *entity.Agent) error {
	if agent.UserID().Equal(user.ID()) {
		return ErrCannotRemoveOwnedAgent
	}

	return nil
}
