package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*ModelUpdated)(nil)

type ModelUpdated struct {
	BaseDomainEvent

	displayName vo.ModelDisplayName
	description vo.ModelDescription
	provider    vo.ModelProvider
	baseURL     vo.ModelBaseURL
	baseModel   vo.ModelBaseModel
	apiKeySet   bool
	updateTime  time.Time
	version     uint32
}

func NewModelUpdated(
	modelID vo.ModelID,
	displayName vo.ModelDisplayName,
	description vo.ModelDescription,
	provider vo.ModelProvider,
	baseURL vo.ModelBaseURL,
	baseModel vo.ModelBaseModel,
	apiKeySet bool,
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
		updateTime:  updateTime,
		version:     version,
	}
}

func (e ModelUpdated) DisplayName() vo.ModelDisplayName {
	return e.displayName
}

func (e ModelUpdated) Description() vo.ModelDescription {
	return e.description
}

func (e ModelUpdated) Provider() vo.ModelProvider {
	return e.provider
}

func (e ModelUpdated) BaseURL() vo.ModelBaseURL {
	return e.baseURL
}

func (e ModelUpdated) BaseModel() vo.ModelBaseModel {
	return e.baseModel
}

func (e ModelUpdated) APIKeySet() bool {
	return e.apiKeySet
}

func (e ModelUpdated) UpdateTime() time.Time {
	return e.updateTime
}

func (e ModelUpdated) Version() uint32 {
	return e.version
}
