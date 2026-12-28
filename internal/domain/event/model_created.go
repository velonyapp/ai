package event

import (
	"time"

	"github.com/velonyapp/ai/internal/domain/vo"
)

var _ DomainEvent = (*ModelCreated)(nil)

type ModelCreated struct {
	BaseDomainEvent

	userID      vo.UserID
	displayName vo.ModelDisplayName
	description vo.ModelDescription
	provider    vo.ModelProvider
	baseURL     vo.ModelBaseURL
	baseModel   vo.ModelBaseModel
	apiKeySet   bool
	createTime  time.Time
	version     uint32
}

func NewModelCreated(
	modelID vo.ModelID,
	userID vo.UserID,
	displayName vo.ModelDisplayName,
	description vo.ModelDescription,
	provider vo.ModelProvider,
	baseURL vo.ModelBaseURL,
	baseModel vo.ModelBaseModel,
	apiKeySet bool,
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
		createTime:  createTime,
		version:     version,
	}
}

func (e ModelCreated) UserID() vo.UserID {
	return e.userID
}

func (e ModelCreated) DisplayName() vo.ModelDisplayName {
	return e.displayName
}

func (e ModelCreated) Description() vo.ModelDescription {
	return e.description
}

func (e ModelCreated) Provider() vo.ModelProvider {
	return e.provider
}

func (e ModelCreated) BaseURL() vo.ModelBaseURL {
	return e.baseURL
}

func (e ModelCreated) BaseModel() vo.ModelBaseModel {
	return e.baseModel
}

func (e ModelCreated) APIKeySet() bool {
	return e.apiKeySet
}

func (e ModelCreated) CreateTime() time.Time {
	return e.createTime
}

func (e ModelCreated) Version() uint32 {
	return e.version
}
