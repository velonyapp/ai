package entity

import (
	"errors"
	"time"

	"github.com/velonyapp/ai/internal/domain/event"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrAgentDeleted = errors.New("agent is deleted")
)

type Agent struct {
	id                             vo.AgentID
	userID                         vo.UserID
	alias                          vo.AgentAlias
	description                    vo.AgentDescription
	internalSystemPrompt           vo.AgentInternalSystemPrompt
	internalSystemPromptVisibility vo.AgentPromptVisibility
	externalSystemPrompt           vo.AgentExternalSystemPrompt
	externalSystemPromptVisibility vo.AgentPromptVisibility
	createTime                     time.Time
	updateTime                     time.Time
	deleteTime                     *time.Time

	domainEvents []event.DomainEvent

	version uint32
	isNew   bool
	isDirty bool
}

func NewAgent(
	userID vo.UserID,
	alias vo.AgentAlias,
	description vo.AgentDescription,
	internalSystemPrompt vo.AgentInternalSystemPrompt,
	internalSystemPromptVisibility vo.AgentPromptVisibility,
	externalSystemPrompt vo.AgentExternalSystemPrompt,
	externalSystemPromptVisibility vo.AgentPromptVisibility,
	now time.Time,
) *Agent {
	a := &Agent{
		id:                             vo.GenerateAgentID(),
		userID:                         userID,
		alias:                          alias,
		description:                    description,
		internalSystemPrompt:           internalSystemPrompt,
		internalSystemPromptVisibility: internalSystemPromptVisibility,
		externalSystemPrompt:           externalSystemPrompt,
		externalSystemPromptVisibility: externalSystemPromptVisibility,
		createTime:                     now,
		updateTime:                     now,

		version: 0,
		isNew:   true,
		isDirty: true,
	}

	a.recordEvent(
		event.NewAgentCreated(
			a.id,
			a.userID,
			a.alias,
			a.description,
			a.internalSystemPrompt,
			a.externalSystemPrompt,
			a.createTime,
			a.version,
		),
	)

	return a
}

func ReconstituteAgent(
	id vo.AgentID,
	userID vo.UserID,
	alias vo.AgentAlias,
	description vo.AgentDescription,
	internalSystemPrompt vo.AgentInternalSystemPrompt,
	internalSystemPromptVisibility vo.AgentPromptVisibility,
	externalSystemPrompt vo.AgentExternalSystemPrompt,
	externalSystemPromptVisibility vo.AgentPromptVisibility,
	createTime time.Time,
	updateTime time.Time,
	deleteTime *time.Time,
	version uint32,
) *Agent {
	a := &Agent{
		id:                             id,
		userID:                         userID,
		alias:                          alias,
		description:                    description,
		internalSystemPrompt:           internalSystemPrompt,
		internalSystemPromptVisibility: internalSystemPromptVisibility,
		externalSystemPrompt:           externalSystemPrompt,
		externalSystemPromptVisibility: externalSystemPromptVisibility,
		createTime:                     createTime,
		updateTime:                     updateTime,
		version:                        version,
	}
	if deleteTime != nil {
		value := *deleteTime
		a.deleteTime = &value
	}

	return a
}

func (a *Agent) ID() vo.AgentID {
	return a.id
}

func (a *Agent) UserID() vo.UserID {
	return a.userID
}

func (a *Agent) Alias() vo.AgentAlias {
	return a.alias
}

func (a *Agent) Description() vo.AgentDescription {
	return a.description
}

func (a *Agent) InternalSystemPrompt() vo.AgentInternalSystemPrompt {
	return a.internalSystemPrompt
}

func (a *Agent) InternalSystemPromptVisibility() vo.AgentPromptVisibility {
	return a.internalSystemPromptVisibility
}

func (a *Agent) ExternalSystemPrompt() vo.AgentExternalSystemPrompt {
	return a.externalSystemPrompt
}

func (a *Agent) ExternalSystemPromptVisibility() vo.AgentPromptVisibility {
	return a.externalSystemPromptVisibility
}

func (a *Agent) CreateTime() time.Time {
	return a.createTime
}

func (a *Agent) UpdateTime() time.Time {
	return a.updateTime
}

func (a *Agent) DeleteTime() *time.Time {
	if a.deleteTime == nil {
		return nil
	}

	value := *a.deleteTime
	return &value
}

func (a *Agent) IsDeleted() bool {
	return a.deleteTime != nil
}

func (a *Agent) ChangeAlias(newAlias vo.AgentAlias, now time.Time) error {
	if a.IsDeleted() {
		return ErrAgentDeleted
	}
	if newAlias.Equal(a.alias) {
		return nil
	}

	a.alias = newAlias
	a.updateTime = now

	a.markDirty()

	a.recordUpdatedEvent()

	return nil
}

func (a *Agent) ChangeDescription(newDescription vo.AgentDescription, now time.Time) error {
	if a.IsDeleted() {
		return ErrAgentDeleted
	}
	if newDescription.Equal(a.description) {
		return nil
	}

	a.description = newDescription
	a.updateTime = now

	a.markDirty()

	a.recordUpdatedEvent()

	return nil
}

func (a *Agent) ChangeInternalSystemPrompt(newPrompt vo.AgentInternalSystemPrompt, now time.Time) error {
	if a.IsDeleted() {
		return ErrAgentDeleted
	}
	if newPrompt.Equal(a.internalSystemPrompt) {
		return nil
	}

	a.internalSystemPrompt = newPrompt
	a.updateTime = now

	a.markDirty()

	a.recordUpdatedEvent()

	return nil
}

func (a *Agent) ChangeInternalSystemPromptVisibility(newVisibility vo.AgentPromptVisibility, now time.Time) error {
	if a.IsDeleted() {
		return ErrAgentDeleted
	}
	if newVisibility.Equal(a.internalSystemPromptVisibility) {
		return nil
	}

	a.internalSystemPromptVisibility = newVisibility
	a.updateTime = now

	a.markDirty()

	return nil
}

func (a *Agent) ChangeExternalSystemPrompt(newPrompt vo.AgentExternalSystemPrompt, now time.Time) error {
	if a.IsDeleted() {
		return ErrAgentDeleted
	}
	if newPrompt.Equal(a.externalSystemPrompt) {
		return nil
	}

	a.externalSystemPrompt = newPrompt
	a.updateTime = now

	a.markDirty()

	a.recordUpdatedEvent()

	return nil
}

func (a *Agent) ChangeExternalSystemPromptVisibility(newVisibility vo.AgentPromptVisibility, now time.Time) error {
	if a.IsDeleted() {
		return ErrAgentDeleted
	}
	if newVisibility.Equal(a.externalSystemPromptVisibility) {
		return nil
	}

	a.externalSystemPromptVisibility = newVisibility
	a.updateTime = now

	a.markDirty()

	return nil
}

func (a *Agent) Delete(now time.Time) error {
	if a.IsDeleted() {
		return nil
	}

	a.deleteTime = &now

	a.markDirty()

	a.recordEvent(
		event.NewAgentDeleted(
			a.id,
			*a.deleteTime,
			a.version,
		),
	)

	return nil
}

func (a *Agent) recordUpdatedEvent() {
	updatedEvent := event.NewAgentUpdated(
		a.id,
		a.alias,
		a.description,
		a.internalSystemPrompt,
		a.externalSystemPrompt,
		a.updateTime,
		a.version,
	)

	if n := len(a.domainEvents); n > 0 {
		if _, ok := a.domainEvents[n-1].(event.AgentUpdated); ok {
			a.domainEvents[n-1] = updatedEvent
			return
		}
	}

	a.recordEvent(updatedEvent)
}

func (a *Agent) PullEvents() []event.DomainEvent {
	pulled := a.domainEvents
	a.domainEvents = nil
	return pulled
}

func (a *Agent) recordEvent(domainEvent event.DomainEvent) {
	a.domainEvents = append(a.domainEvents, domainEvent)
}

func (a *Agent) Version() uint32 {
	return a.version
}

func (a *Agent) IsNew() bool {
	return a.isNew
}

func (a *Agent) IsDirty() bool {
	return a.isDirty
}

func (a *Agent) markDirty() {
	if a.isDirty {
		return
	}

	a.isDirty = true
	a.version++
}

func (a *Agent) MarkPersisted() {
	a.isNew = false
	a.isDirty = false
}
