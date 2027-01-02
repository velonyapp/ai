package integrationevent

import "time"

var _ IntegrationEvent = (*ModelUpdated)(nil)

type ModelUpdated struct {
	BaseIntegrationEvent

	displayName string
	description string
	provider    string
	baseURL     string
	baseModel   string
	apiKeySet   bool
	visibility  string
	version     uint32
}

func NewModelUpdated(
	aggregateID string,
	occurTime time.Time,
	displayName string,
	description string,
	provider string,
	baseURL string,
	baseModel string,
	apiKeySet bool,
	visibility string,
	version uint32,
) ModelUpdated {
	return ModelUpdated{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		displayName: displayName,
		description: description,
		provider:    provider,
		baseURL:     baseURL,
		baseModel:   baseModel,
		apiKeySet:   apiKeySet,
		visibility:  visibility,
		version:     version,
	}
}

func (e ModelUpdated) Type() string {
	return "ai.model.updated"
}

func (e ModelUpdated) AggregateType() string {
	return "model"
}

func (e ModelUpdated) DisplayName() string {
	return e.displayName
}

func (e ModelUpdated) Description() string {
	return e.description
}

func (e ModelUpdated) Provider() string {
	return e.provider
}

func (e ModelUpdated) BaseURL() string {
	return e.baseURL
}

func (e ModelUpdated) BaseModel() string {
	return e.baseModel
}

func (e ModelUpdated) APIKeySet() bool {
	return e.apiKeySet
}

func (e ModelUpdated) Visibility() string {
	return e.visibility
}

func (e ModelUpdated) Version() uint32 {
	return e.version
}
