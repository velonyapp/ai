package entity

import (
	"errors"
	"time"

	"github.com/velonyapp/ai/internal/domain/event"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrModelDeleted = errors.New("model is deleted")
)

type Model struct {
	id          vo.ModelID
	userID      vo.UserID
	displayName vo.DisplayName
	description vo.Description
	provider    vo.Provider
	baseURL     vo.BaseURL
	baseModel   vo.BaseModel
	apiKey      *vo.EncryptedAPIKey
	visibility  vo.Visibility
	createTime  time.Time
	updateTime  time.Time
	deleteTime  *time.Time

	domainEvents []event.DomainEvent

	version uint32
	isNew   bool
	isDirty bool
}

func NewModel(
	userID vo.UserID,
	displayName vo.DisplayName,
	description vo.Description,
	provider vo.Provider,
	baseURL vo.BaseURL,
	baseModel vo.BaseModel,
	apiKey *vo.EncryptedAPIKey,
	visibility vo.Visibility,
	now time.Time,
) *Model {
	m := &Model{
		id:          vo.GenerateModelID(),
		userID:      userID,
		displayName: displayName,
		description: description,
		provider:    provider,
		baseURL:     baseURL,
		baseModel:   baseModel,
		visibility:  visibility,
		createTime:  now,
		updateTime:  now,

		version: 0,
		isNew:   true,
		isDirty: true,
	}
	if apiKey != nil {
		value := *apiKey
		m.apiKey = &value
	}

	m.recordEvent(
		event.NewModelCreated(
			m.id,
			m.userID,
			m.displayName,
			m.description,
			m.provider,
			m.baseURL,
			m.baseModel,
			m.APIKeySet(),
			m.visibility,
			m.createTime,
			m.version,
		),
	)

	return m
}

func ReconstituteModel(
	id vo.ModelID,
	userID vo.UserID,
	displayName vo.DisplayName,
	description vo.Description,
	provider vo.Provider,
	baseURL vo.BaseURL,
	baseModel vo.BaseModel,
	apiKey *vo.EncryptedAPIKey,
	visibility vo.Visibility,
	createTime time.Time,
	updateTime time.Time,
	deleteTime *time.Time,
	version uint32,
) *Model {
	m := &Model{
		id:          id,
		userID:      userID,
		displayName: displayName,
		description: description,
		provider:    provider,
		baseURL:     baseURL,
		baseModel:   baseModel,
		visibility:  visibility,
		createTime:  createTime,
		updateTime:  updateTime,
		version:     version,
	}
	if apiKey != nil {
		value := *apiKey
		m.apiKey = &value
	}
	if deleteTime != nil {
		value := *deleteTime
		m.deleteTime = &value
	}

	return m
}

func (m *Model) ID() vo.ModelID {
	return m.id
}

func (m *Model) UserID() vo.UserID {
	return m.userID
}

func (m *Model) DisplayName() vo.DisplayName {
	return m.displayName
}

func (m *Model) Description() vo.Description {
	return m.description
}

func (m *Model) Provider() vo.Provider {
	return m.provider
}

func (m *Model) BaseURL() vo.BaseURL {
	return m.baseURL
}

func (m *Model) BaseModel() vo.BaseModel {
	return m.baseModel
}

func (m *Model) APIKey() *vo.EncryptedAPIKey {
	if m.apiKey == nil {
		return nil
	}

	value := *m.apiKey
	return &value
}

func (m *Model) APIKeySet() bool {
	return m.apiKey != nil
}

func (m *Model) Visibility() vo.Visibility {
	return m.visibility
}

func (m *Model) CreateTime() time.Time {
	return m.createTime
}

func (m *Model) UpdateTime() time.Time {
	return m.updateTime
}

func (m *Model) DeleteTime() *time.Time {
	if m.deleteTime == nil {
		return nil
	}

	value := *m.deleteTime
	return &value
}

func (m *Model) IsDeleted() bool {
	return m.deleteTime != nil
}

func (m *Model) ChangeDisplayName(newDisplayName vo.DisplayName, now time.Time) error {
	if m.IsDeleted() {
		return ErrModelDeleted
	}
	if newDisplayName.Equal(m.displayName) {
		return nil
	}

	m.displayName = newDisplayName
	m.updateTime = now

	m.markDirty()

	m.recordUpdatedEvent()

	return nil
}

func (m *Model) ChangeDescription(newDescription vo.Description, now time.Time) error {
	if m.IsDeleted() {
		return ErrModelDeleted
	}
	if newDescription.Equal(m.description) {
		return nil
	}

	m.description = newDescription
	m.updateTime = now

	m.markDirty()

	m.recordUpdatedEvent()

	return nil
}

func (m *Model) ChangeProvider(newProvider vo.Provider, now time.Time) error {
	if m.IsDeleted() {
		return ErrModelDeleted
	}
	if newProvider.Equal(m.provider) {
		return nil
	}

	m.provider = newProvider
	m.updateTime = now

	m.markDirty()

	m.recordUpdatedEvent()

	return nil
}

func (m *Model) ChangeBaseURL(newBaseURL vo.BaseURL, now time.Time) error {
	if m.IsDeleted() {
		return ErrModelDeleted
	}
	if newBaseURL.Equal(m.baseURL) {
		return nil
	}

	m.baseURL = newBaseURL
	m.updateTime = now

	m.markDirty()

	m.recordUpdatedEvent()

	return nil
}

func (m *Model) ChangeBaseModel(newBaseModel vo.BaseModel, now time.Time) error {
	if m.IsDeleted() {
		return ErrModelDeleted
	}
	if newBaseModel.Equal(m.baseModel) {
		return nil
	}

	m.baseModel = newBaseModel
	m.updateTime = now

	m.markDirty()

	m.recordUpdatedEvent()

	return nil
}

func (m *Model) ChangeAPIKey(newAPIKey *vo.EncryptedAPIKey, now time.Time) error {
	if m.IsDeleted() {
		return ErrModelDeleted
	}
	if m.apiKey == nil && newAPIKey == nil {
		return nil
	}
	if m.apiKey != nil && newAPIKey != nil && m.apiKey.Equal(*newAPIKey) {
		return nil
	}

	if newAPIKey == nil {
		m.apiKey = nil
	} else {
		value := *newAPIKey
		m.apiKey = &value
	}
	m.updateTime = now

	m.markDirty()

	m.recordUpdatedEvent()

	return nil
}

func (m *Model) ChangeVisibility(newVisibility vo.Visibility, now time.Time) error {
	if m.IsDeleted() {
		return ErrModelDeleted
	}
	if newVisibility.Equal(m.visibility) {
		return nil
	}

	m.visibility = newVisibility
	m.updateTime = now

	m.markDirty()

	m.recordUpdatedEvent()

	return nil
}

func (m *Model) Delete(now time.Time) error {
	if m.IsDeleted() {
		return nil
	}

	m.deleteTime = &now

	m.markDirty()

	m.recordEvent(
		event.NewModelDeleted(
			m.id,
			*m.deleteTime,
			m.version,
		),
	)

	return nil
}

func (m *Model) recordUpdatedEvent() {
	updatedEvent := event.NewModelUpdated(
		m.id,
		m.displayName,
		m.description,
		m.provider,
		m.baseURL,
		m.baseModel,
		m.APIKeySet(),
		m.visibility,
		m.updateTime,
		m.version,
	)

	if n := len(m.domainEvents); n > 0 {
		if _, ok := m.domainEvents[n-1].(event.ModelUpdated); ok {
			m.domainEvents[n-1] = updatedEvent
			return
		}
	}

	m.recordEvent(updatedEvent)
}

func (m *Model) PullEvents() []event.DomainEvent {
	pulled := m.domainEvents
	m.domainEvents = nil
	return pulled
}

func (m *Model) recordEvent(domainEvent event.DomainEvent) {
	m.domainEvents = append(m.domainEvents, domainEvent)
}

func (m *Model) Version() uint32 {
	return m.version
}

func (m *Model) IsNew() bool {
	return m.isNew
}

func (m *Model) IsDirty() bool {
	return m.isDirty
}

func (m *Model) markDirty() {
	if m.isDirty {
		return
	}

	m.isDirty = true
	m.version++
}

func (m *Model) MarkPersisted() {
	m.isNew = false
	m.isDirty = false
}
