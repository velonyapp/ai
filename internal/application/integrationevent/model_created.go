package integrationevent

import "time"

var _ IntegrationEvent = (*ModelCreated)(nil)

type ModelCreated struct {
	BaseIntegrationEvent

	userID      string
	displayName string
	description string
	provider    string
	baseURL     string
	baseModel   string
	apiKeySet   bool
	visibility  string
	version     uint32
}

func NewModelCreated(
	aggregateID string,
	occurTime time.Time,
	userID string,
	displayName string,
	description string,
	provider string,
	baseURL string,
	baseModel string,
	apiKeySet bool,
	visibility string,
	version uint32,
) ModelCreated {
	return ModelCreated{
		BaseIntegrationEvent: NewBaseIntegrationEvent(aggregateID, occurTime),

		userID:      userID,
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

func (e ModelCreated) Type() string {
	return "ai.model.created"
}

func (e ModelCreated) AggregateType() string {
	return "model"
}

func (e ModelCreated) UserID() string {
	return e.userID
}

func (e ModelCreated) DisplayName() string {
	return e.displayName
}

func (e ModelCreated) Description() string {
	return e.description
}

func (e ModelCreated) Provider() string {
	return e.provider
}

func (e ModelCreated) BaseURL() string {
	return e.baseURL
}

func (e ModelCreated) BaseModel() string {
	return e.baseModel
}

func (e ModelCreated) APIKeySet() bool {
	return e.apiKeySet
}

func (e ModelCreated) Visibility() string {
	return e.visibility
}

func (e ModelCreated) Version() uint32 {
	return e.version
}
