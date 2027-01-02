package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*ModelCreated)(nil)

type ModelCreated struct {
	BaseDomainEvent

	userID      vo.UserID
	displayName vo.DisplayName
	description vo.Description
	provider    vo.Provider
	baseURL     vo.BaseURL
	baseModel   vo.BaseModel
	apiKeySet   bool
	visibility  vo.Visibility
	createTime  time.Time
	version     uint32
}

func NewModelCreated(
	modelID vo.ModelID,
	userID vo.UserID,
	displayName vo.DisplayName,
	description vo.Description,
	provider vo.Provider,
	baseURL vo.BaseURL,
	baseModel vo.BaseModel,
	apiKeySet bool,
	visibility vo.Visibility,
	createTime time.Time,
	version uint32,
) ModelCreated {
	return ModelCreated{
		BaseDomainEvent: NewBaseDomainEvent(modelID.String()),

		userID:      userID,
		displayName: displayName,
		description: description,
		provider:    provider,
		baseURL:     baseURL,
		baseModel:   baseModel,
		apiKeySet:   apiKeySet,
		visibility:  visibility,
		createTime:  createTime,
		version:     version,
	}
}

func (e ModelCreated) UserID() vo.UserID {
	return e.userID
}

func (e ModelCreated) DisplayName() vo.DisplayName {
	return e.displayName
}

func (e ModelCreated) Description() vo.Description {
	return e.description
}

func (e ModelCreated) Provider() vo.Provider {
	return e.provider
}

func (e ModelCreated) BaseURL() vo.BaseURL {
	return e.baseURL
}

func (e ModelCreated) BaseModel() vo.BaseModel {
	return e.baseModel
}

func (e ModelCreated) APIKeySet() bool {
	return e.apiKeySet
}

func (e ModelCreated) Visibility() vo.Visibility {
	return e.visibility
}

func (e ModelCreated) CreateTime() time.Time {
	return e.createTime
}

func (e ModelCreated) Version() uint32 {
	return e.version
}
