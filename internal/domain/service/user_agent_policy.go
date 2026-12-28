package service

import (
	"errors"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrCannotAddUserAgent    = errors.New("cannot add user agent")
	ErrCannotRemoveUserAgent = errors.New("cannot remove user agent")
)

type UserAgentPolicy struct{}

func NewUserAgentPolicy() *UserAgentPolicy {
	return &UserAgentPolicy{}
}

func (p *UserAgentPolicy) CanAdd(actorID, targetUserID vo.UserID) error {
	if actorID.Equal(targetUserID) {
		return nil
	}

	return ErrCannotAddUserAgent
}

func (p *UserAgentPolicy) CanRemove(actorID, targetUserID vo.UserID) error {
	if actorID.Equal(targetUserID) {
		return nil
	}

	return ErrCannotRemoveUserAgent
}
