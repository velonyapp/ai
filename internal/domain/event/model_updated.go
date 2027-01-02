package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*ModelUpdated)(nil)

type ModelUpdated struct {
	BaseDomainEvent

	displayName vo.DisplayName
	description vo.Description
	provider    vo.Provider
	baseURL     vo.BaseURL
	baseModel   vo.BaseModel
	apiKeySet   bool
	visibility  vo.Visibility
	updateTime  time.Time
	version     uint32
}

func NewModelUpdated(
	modelID vo.ModelID,
	displayName vo.DisplayName,
	description vo.Description,
	provider vo.Provider,
	baseURL vo.BaseURL,
	baseModel vo.BaseModel,
	apiKeySet bool,
	visibility vo.Visibility,
	updateTime time.Time,
	version uint32,
) ModelUpdated {
	return ModelUpdated{
		BaseDomainEvent: NewBaseDomainEvent(modelID.String()),

		displayName: displayName,
		description: description,
		provider:    provider,
		baseURL:     baseURL,
		baseModel:   baseModel,
		apiKeySet:   apiKeySet,
		visibility:  visibility,
		updateTime:  updateTime,
		version:     version,
	}
}

func (e ModelUpdated) DisplayName() vo.DisplayName {
	return e.displayName
}

func (e ModelUpdated) Description() vo.Description {
	return e.description
}

func (e ModelUpdated) Provider() vo.Provider {
	return e.provider
}

func (e ModelUpdated) BaseURL() vo.BaseURL {
	return e.baseURL
}

func (e ModelUpdated) BaseModel() vo.BaseModel {
	return e.baseModel
}

func (e ModelUpdated) APIKeySet() bool {
	return e.apiKeySet
}

func (e ModelUpdated) Visibility() vo.Visibility {
	return e.visibility
}

func (e ModelUpdated) UpdateTime() time.Time {
	return e.updateTime
}

func (e ModelUpdated) Version() uint32 {
	return e.version
}
