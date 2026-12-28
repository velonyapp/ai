package entity

import (
	"errors"
	"time"

	"github.com/velonyapp/ai/internal/domain/event"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrUserAgentRemoved = errors.New("user agent is removed")
)

type UserAgent struct {
	id         vo.UserAgentID
	userID     vo.UserID
	agentID    vo.AgentID
	createTime time.Time
	updateTime time.Time
	removeTime *time.Time

	domainEvents []event.DomainEvent

	version uint32
	isNew   bool
	isDirty bool
}

func NewUserAgent(
	userID vo.UserID,
	agentID vo.AgentID,
	now time.Time,
) *UserAgent {
	ua := &UserAgent{
		id:         vo.GenerateUserAgentID(),
		userID:     userID,
		agentID:    agentID,
		createTime: now,
		updateTime: now,

		version: 0,
		isNew:   true,
		isDirty: true,
	}

	ua.recordEvent(
		event.NewUserAgentAdded(
			ua.id,
			ua.userID,
			ua.agentID,
			ua.createTime,
			ua.version,
		),
	)

	return ua
}

func ReconstituteUserAgent(
	id vo.UserAgentID,
	userID vo.UserID,
	agentID vo.AgentID,
	createTime time.Time,
	updateTime time.Time,
	removeTime *time.Time,
	version uint32,
) *UserAgent {
	ua := &UserAgent{
		id:         id,
		userID:     userID,
		agentID:    agentID,
		createTime: createTime,
		updateTime: updateTime,
		version:    version,
	}
	if removeTime != nil {
		value := *removeTime
		ua.removeTime = &value
	}

	return ua
}

func (ua *UserAgent) ID() vo.UserAgentID {
	return ua.id
}

func (ua *UserAgent) UserID() vo.UserID {
	return ua.userID
}

func (ua *UserAgent) AgentID() vo.AgentID {
	return ua.agentID
}

func (ua *UserAgent) CreateTime() time.Time {
	return ua.createTime
}

func (ua *UserAgent) UpdateTime() time.Time {
	return ua.updateTime
}

func (ua *UserAgent) RemoveTime() *time.Time {
	if ua.removeTime == nil {
		return nil
	}

	value := *ua.removeTime
	return &value
}

func (ua *UserAgent) IsRemoved() bool {
	return ua.removeTime != nil
}

func (ua *UserAgent) Remove(now time.Time) error {
	if ua.IsRemoved() {
		return nil
	}

	ua.removeTime = &now
	ua.updateTime = now

	ua.markDirty()

	ua.recordEvent(
		event.NewUserAgentRemoved(
			ua.id,
			ua.userID,
			ua.agentID,
			*ua.removeTime,
		),
	)

	return nil
}

func (ua *UserAgent) PullEvents() []event.DomainEvent {
	pulled := ua.domainEvents
	ua.domainEvents = nil
	return pulled
}

func (ua *UserAgent) recordEvent(domainEvent event.DomainEvent) {
	ua.domainEvents = append(ua.domainEvents, domainEvent)
}

func (ua *UserAgent) Version() uint32 {
	return ua.version
}

func (ua *UserAgent) IsNew() bool {
	return ua.isNew
}

func (ua *UserAgent) IsDirty() bool {
	return ua.isDirty
}

func (ua *UserAgent) markDirty() {
	if ua.isDirty {
		return
	}

	ua.isDirty = true
	ua.version++
}

func (ua *UserAgent) MarkPersisted() {
	ua.isNew = false
	ua.isDirty = false
}
