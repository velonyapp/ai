package common

import "errors"

var (
	ErrVersionConflict                  = errors.New("version conflict")
	ErrForbidden                        = errors.New("forbidden")
	ErrUserNotFound                     = errors.New("user not found")
	ErrModelNotFound                    = errors.New("model not found")
	ErrAgentNotFound                    = errors.New("agent not found")
	ErrUserModelNotFound                = errors.New("user model not found")
	ErrUserAgentNotFound                = errors.New("user agent not found")
	ErrInvalidPageToken                 = errors.New("invalid page token")
	ErrInvalidModelDisplayName          = errors.New("invalid model display name")
	ErrInvalidModelDescription          = errors.New("invalid model description")
	ErrInvalidModelProvider             = errors.New("invalid model provider")
	ErrInvalidModelBaseURL              = errors.New("invalid model base URL")
	ErrInvalidModelBaseModel            = errors.New("invalid model base model")
	ErrInvalidModelAPIKey               = errors.New("invalid model API key")
	ErrInvalidModelVisibility           = errors.New("invalid model visibility")
	ErrInvalidAgentAlias                = errors.New("invalid agent alias")
	ErrInvalidAgentDescription          = errors.New("invalid agent description")
	ErrInvalidAgentInternalSystemPrompt = errors.New("invalid agent internal system prompt")
	ErrInvalidAgentExternalSystemPrompt = errors.New("invalid agent external system prompt")
	ErrInvalidAgentVisibility           = errors.New("invalid agent visibility")
	ErrCannotRemoveOwnedModel           = errors.New("cannot remove owned model")
	ErrCannotRemoveOwnedAgent           = errors.New("cannot remove owned agent")
)
