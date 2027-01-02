package common

import "time"

type ModelResult struct {
	ID          string
	UserID      string
	DisplayName string
	Description string
	Provider    string
	BaseURL     string
	BaseModel   string
	APIKeySet   bool
	Visibility  string
	CreateTime  time.Time
	UpdateTime  time.Time
}

type AgentResult struct {
	ID                   string
	UserID               string
	Alias                string
	Description          string
	InternalSystemPrompt string
	ExternalSystemPrompt string
	Visibility           string
	CreateTime           time.Time
	UpdateTime           time.Time
}

type UserModelResult struct {
	ID         string
	UserID     string
	ModelID    string
	CreateTime time.Time
	UpdateTime time.Time
}

type UserAgentResult struct {
	ID         string
	UserID     string
	AgentID    string
	CreateTime time.Time
	UpdateTime time.Time
}
