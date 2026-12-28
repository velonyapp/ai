package service

import (
	"errors"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrCannotAddUserModel    = errors.New("cannot add user model")
	ErrCannotRemoveUserModel = errors.New("cannot remove user model")
)

type UserModelPolicy struct{}

func NewUserModelPolicy() *UserModelPolicy {
	return &UserModelPolicy{}
}

func (p *UserModelPolicy) CanAdd(actorID, targetUserID vo.UserID) error {
	if actorID.Equal(targetUserID) {
		return nil
	}

	return ErrCannotAddUserModel
}

func (p *UserModelPolicy) CanRemove(actorID, targetUserID vo.UserID) error {
	if actorID.Equal(targetUserID) {
		return nil
	}

	return ErrCannotRemoveUserModel
}
