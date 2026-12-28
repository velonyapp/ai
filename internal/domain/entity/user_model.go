package entity

import (
	"errors"
	"time"

	"github.com/velonyapp/ai/internal/domain/event"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrUserModelRemoved = errors.New("user model is removed")
)

type UserModel struct {
	id         vo.UserModelID
	userID     vo.UserID
	modelID    vo.ModelID
	createTime time.Time
	updateTime time.Time
	removeTime *time.Time

	domainEvents []event.DomainEvent

	version uint32
	isNew   bool
	isDirty bool
}

func NewUserModel(
	userID vo.UserID,
	modelID vo.ModelID,
	now time.Time,
) *UserModel {
	um := &UserModel{
		id:         vo.GenerateUserModelID(),
		userID:     userID,
		modelID:    modelID,
		createTime: now,
		updateTime: now,

		version: 0,
		isNew:   true,
		isDirty: true,
	}

	um.recordEvent(
		event.NewUserModelAdded(
			um.id,
			um.userID,
			um.modelID,
			um.createTime,
			um.version,
		),
	)

	return um
}

func ReconstituteUserModel(
	id vo.UserModelID,
	userID vo.UserID,
	modelID vo.ModelID,
	createTime time.Time,
	updateTime time.Time,
	removeTime *time.Time,
	version uint32,
) *UserModel {
	um := &UserModel{
		id:         id,
		userID:     userID,
		modelID:    modelID,
		createTime: createTime,
		updateTime: updateTime,
		version:    version,
	}
	if removeTime != nil {
		value := *removeTime
		um.removeTime = &value
	}

	return um
}

func (um *UserModel) ID() vo.UserModelID {
	return um.id
}

func (um *UserModel) UserID() vo.UserID {
	return um.userID
}

func (um *UserModel) ModelID() vo.ModelID {
	return um.modelID
}

func (um *UserModel) CreateTime() time.Time {
	return um.createTime
}

func (um *UserModel) UpdateTime() time.Time {
	return um.updateTime
}

func (um *UserModel) RemoveTime() *time.Time {
	if um.removeTime == nil {
		return nil
	}

	value := *um.removeTime
	return &value
}

func (um *UserModel) IsRemoved() bool {
	return um.removeTime != nil
}

func (um *UserModel) Remove(now time.Time) error {
	if um.IsRemoved() {
		return nil
	}

	um.removeTime = &now
	um.updateTime = now

	um.markDirty()

	um.recordEvent(
		event.NewUserModelRemoved(
			um.id,
			um.userID,
			um.modelID,
			*um.removeTime,
		),
	)

	return nil
}

func (um *UserModel) PullEvents() []event.DomainEvent {
	pulled := um.domainEvents
	um.domainEvents = nil
	return pulled
}

func (um *UserModel) recordEvent(domainEvent event.DomainEvent) {
	um.domainEvents = append(um.domainEvents, domainEvent)
}

func (um *UserModel) Version() uint32 {
	return um.version
}

func (um *UserModel) IsNew() bool {
	return um.isNew
}

func (um *UserModel) IsDirty() bool {
	return um.isDirty
}

func (um *UserModel) markDirty() {
	if um.isDirty {
		return
	}

	um.isDirty = true
	um.version++
}

func (um *UserModel) MarkPersisted() {
	um.isNew = false
	um.isDirty = false
}
