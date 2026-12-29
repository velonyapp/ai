package service

import (
	"context"
	"errors"

	v1 "github.com/velonyapp/ai/gen/api/v1"
	"github.com/velonyapp/ai/internal/application/command"
	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/application/query"

	kjwt "github.com/go-kratos/kratos/contrib/middleware/jwt/v3"
	"go.einride.tech/aip/filtering"
	"go.einride.tech/aip/resourcename"
	expr "google.golang.org/genproto/googleapis/api/expr/v1alpha1"
	"google.golang.org/protobuf/types/known/emptypb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

var (
	ErrInvalidModelResourceName = errors.New("invalid model resource name")
	ErrInvalidModelBatchSize    = errors.New("cannot fetch more than 100 models at once")

	ErrInvalidAgentResourceName = errors.New("invalid agent resource name")
	ErrInvalidAgentBatchSize    = errors.New("cannot fetch more than 100 agents at once")

	ErrInvalidUserModelResourceName = errors.New("invalid user model resource name")
	ErrInvalidUserModelBatchSize    = errors.New("cannot fetch more than 100 user models at once")

	ErrInvalidUserAgentResourceName = errors.New("invalid user agent resource name")
	ErrInvalidUserAgentBatchSize    = errors.New("cannot fetch more than 100 user agents at once")

	ErrInvalidUserResourceName = errors.New("invalid user resource name")

	ErrInvalidUpdateMaskPath = errors.New("invalid update mask path")
	ErrInvalidPageSize       = errors.New("invalid page size")
	ErrInvalidFilter         = errors.New("invalid filter")
	ErrUnauthenticated       = errors.New("unauthenticated")
	ErrForbidden             = errors.New("unauthorized")
)

var (
	userModelFilterDeclarations = mustNewFilterDeclarations(
		filtering.DeclareIdent("model", filtering.TypeString),
		filtering.DeclareFunction(
			filtering.FunctionEquals,
			filtering.NewFunctionOverload(
				filtering.FunctionOverloadEqualsString,
				filtering.TypeBool,
				filtering.TypeString,
				filtering.TypeString,
			),
		),
	)

	userAgentFilterDeclarations = mustNewFilterDeclarations(
		filtering.DeclareIdent("agent", filtering.TypeString),
		filtering.DeclareFunction(
			filtering.FunctionEquals,
			filtering.NewFunctionOverload(
				filtering.FunctionOverloadEqualsString,
				filtering.TypeBool,
				filtering.TypeString,
				filtering.TypeString,
			),
		),
	)
)

const (
	modelResourcePattern  = "models/{model}"
	modelMaximumBatchSize = 100

	agentResourcePattern  = "agents/{agent}"
	agentMaximumBatchSize = 100

	userModelResourcePattern  = "users/{user}/models/{user_model}"
	userModelDefaultPageSize  = 20
	userModelMaximumPageSize  = 100
	userModelMaximumBatchSize = 100

	userAgentResourcePattern  = "users/{user}/agents/{user_agent}"
	userAgentDefaultPageSize  = 20
	userAgentMaximumPageSize  = 100
	userAgentMaximumBatchSize = 100

	userResourcePattern = "users/{user}"
)

type API struct {
	v1.UnimplementedAIServiceServer

	commandBus *command.Bus
	queryBus   *query.Bus
}

func NewAPI(
	commandBus *command.Bus,
	queryBus *query.Bus,
) *API {
	return &API{
		commandBus: commandBus,
		queryBus:   queryBus,
	}
}

func (s *API) GetModel(ctx context.Context, req *v1.GetModelRequest) (*v1.Model, error) {
	modelID, err := parseModelName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.GetModel{
		ModelID: modelID,
	})
	if err != nil {
		return nil, err
	}

	return formatModelAPIV1(result.Model), nil
}

func (s *API) BatchGetModels(ctx context.Context, req *v1.BatchGetModelsRequest) (*v1.BatchGetModelsResponse, error) {
	if len(req.Names) > modelMaximumBatchSize {
		return nil, ErrInvalidModelBatchSize
	}

	modelIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		modelID, err := parseModelName(name)
		if err != nil {
			return nil, err
		}

		modelIDs[i] = modelID
	}

	result, err := query.Send(ctx, s.queryBus, query.BatchGetModels{
		ModelIDs: modelIDs,
	})
	if err != nil {
		return nil, err
	}

	models := make([]*v1.Model, len(result.Models))
	for i, model := range result.Models {
		models[i] = formatModelAPIV1(model)
	}

	return &v1.BatchGetModelsResponse{
		Models: models,
	}, nil
}

func (s *API) LookupModels(ctx context.Context, req *v1.LookupModelsRequest) (*v1.LookupModelsResponse, error) {
	if len(req.Names) > modelMaximumBatchSize {
		return nil, ErrInvalidModelBatchSize
	}

	modelIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		modelID, err := parseModelName(name)
		if err != nil {
			return nil, err
		}

		modelIDs[i] = modelID
	}

	result, err := query.Send(ctx, s.queryBus, query.LookupModels{
		ModelIDs: modelIDs,
	})
	if err != nil {
		return nil, err
	}

	models := make(map[string]*v1.Model, len(result.Models))
	for i, name := range req.Names {
		model, ok := result.Models[modelIDs[i]]
		if !ok {
			continue
		}

		models[name] = formatModelAPIV1(model)
	}

	return &v1.LookupModelsResponse{
		Models: models,
	}, nil
}

func (s *API) CreateModel(ctx context.Context, req *v1.CreateModelRequest) (*v1.Model, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.CreateModel{
		ActorID:     subject,
		DisplayName: req.Model.DisplayName,
		Description: req.Model.Description,
		Provider:    parseModelProviderAPIV1(req.Model.Provider),
		BaseURL:     req.Model.BaseUrl,
		BaseModel:   req.Model.BaseModel,
		APIKey:      req.Model.ApiKey,
	})
	if err != nil {
		return nil, err
	}

	return formatModelAPIV1(result.Model), nil
}

func (s *API) UpdateModel(ctx context.Context, req *v1.UpdateModelRequest) (*v1.Model, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	modelID, err := parseModelName(req.Model.Name)
	if err != nil {
		return nil, err
	}

	var (
		displayName  *string
		description  *string
		provider     *string
		baseURL      *string
		baseModel    *string
		updateAPIKey bool
		apiKey       *string
	)
	if req.UpdateMask == nil || len(req.UpdateMask.Paths) == 0 {
		if req.Model.DisplayName != "" {
			value := req.Model.DisplayName
			displayName = &value
		}
		if req.Model.Description != "" {
			value := req.Model.Description
			description = &value
		}
		if req.Model.Provider != v1.Model_PROVIDER_UNSPECIFIED {
			value := parseModelProviderAPIV1(req.Model.Provider)
			provider = &value
		}
		if req.Model.BaseUrl != "" {
			value := req.Model.BaseUrl
			baseURL = &value
		}
		if req.Model.BaseModel != "" {
			value := req.Model.BaseModel
			baseModel = &value
		}
		if req.Model.ApiKey != nil {
			updateAPIKey = true
			apiKey = req.Model.ApiKey
		}
	} else {
		for _, path := range req.UpdateMask.Paths {
			switch path {
			case "*":
				if len(req.UpdateMask.Paths) > 1 {
					return nil, ErrInvalidUpdateMaskPath
				}

				displayNameValue := req.Model.DisplayName
				displayName = &displayNameValue

				descriptionValue := req.Model.Description
				description = &descriptionValue

				providerValue := parseModelProviderAPIV1(req.Model.Provider)
				provider = &providerValue

				baseURLValue := req.Model.BaseUrl
				baseURL = &baseURLValue

				baseModelValue := req.Model.BaseModel
				baseModel = &baseModelValue

				updateAPIKey = true
				apiKey = req.Model.ApiKey

			case "display_name":
				value := req.Model.DisplayName
				displayName = &value

			case "description":
				value := req.Model.Description
				description = &value

			case "provider":
				value := parseModelProviderAPIV1(req.Model.Provider)
				provider = &value

			case "base_url":
				value := req.Model.BaseUrl
				baseURL = &value

			case "base_model":
				value := req.Model.BaseModel
				baseModel = &value

			case "api_key":
				updateAPIKey = true
				apiKey = req.Model.ApiKey

			default:
				return nil, ErrInvalidUpdateMaskPath
			}
		}
	}

	result, err := command.Send(ctx, s.commandBus, command.UpdateModel{
		ActorID:      subject,
		ModelID:      modelID,
		DisplayName:  displayName,
		Description:  description,
		Provider:     provider,
		BaseURL:      baseURL,
		BaseModel:    baseModel,
		UpdateAPIKey: updateAPIKey,
		APIKey:       apiKey,
	})
	if err != nil {
		return nil, err
	}

	return formatModelAPIV1(result.Model), nil
}

func (s *API) DeleteModel(ctx context.Context, req *v1.DeleteModelRequest) (*emptypb.Empty, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	modelID, err := parseModelName(req.Name)
	if err != nil {
		return nil, err
	}

	if _, err := command.Send(ctx, s.commandBus, command.DeleteModel{
		ActorID: subject,
		ModelID: modelID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *API) GetAgent(ctx context.Context, req *v1.GetAgentRequest) (*v1.Agent, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	agentID, err := parseAgentName(req.Name)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.GetAgent{
		ActorID: subject,
		AgentID: agentID,
	})
	if err != nil {
		return nil, err
	}

	return formatAgentAPIV1(result.Agent), nil
}

func (s *API) BatchGetAgents(ctx context.Context, req *v1.BatchGetAgentsRequest) (*v1.BatchGetAgentsResponse, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	if len(req.Names) > agentMaximumBatchSize {
		return nil, ErrInvalidAgentBatchSize
	}

	agentIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		agentID, err := parseAgentName(name)
		if err != nil {
			return nil, err
		}

		agentIDs[i] = agentID
	}

	result, err := query.Send(ctx, s.queryBus, query.BatchGetAgents{
		ActorID:  subject,
		AgentIDs: agentIDs,
	})
	if err != nil {
		return nil, err
	}

	agents := make([]*v1.Agent, len(result.Agents))
	for i, agent := range result.Agents {
		agents[i] = formatAgentAPIV1(agent)
	}

	return &v1.BatchGetAgentsResponse{
		Agents: agents,
	}, nil
}

func (s *API) LookupAgents(ctx context.Context, req *v1.LookupAgentsRequest) (*v1.LookupAgentsResponse, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	if len(req.Names) > agentMaximumBatchSize {
		return nil, ErrInvalidAgentBatchSize
	}

	agentIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		agentID, err := parseAgentName(name)
		if err != nil {
			return nil, err
		}

		agentIDs[i] = agentID
	}

	result, err := query.Send(ctx, s.queryBus, query.LookupAgents{
		ActorID:  subject,
		AgentIDs: agentIDs,
	})
	if err != nil {
		return nil, err
	}

	agents := make(map[string]*v1.Agent, len(result.Agents))
	for i, name := range req.Names {
		agent, ok := result.Agents[agentIDs[i]]
		if !ok {
			continue
		}

		agents[name] = formatAgentAPIV1(agent)
	}

	return &v1.LookupAgentsResponse{
		Agents: agents,
	}, nil
}

func (s *API) CreateAgent(ctx context.Context, req *v1.CreateAgentRequest) (*v1.Agent, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	var internalSystemPrompt string
	if req.Agent.InternalSystemPrompt != nil {
		internalSystemPrompt = *req.Agent.InternalSystemPrompt
	}
	internalSystemPromptVisibility := "PRIVATE"
	if req.Agent.InternalSystemPromptVisibility != v1.Agent_PROMPT_VISIBILITY_UNSPECIFIED {
		internalSystemPromptVisibility = parseAgentPromptVisibilityAPIV1(req.Agent.InternalSystemPromptVisibility)
	}

	var externalSystemPrompt string
	if req.Agent.ExternalSystemPrompt != nil {
		externalSystemPrompt = *req.Agent.ExternalSystemPrompt
	}
	externalSystemPromptVisibility := "PRIVATE"
	if req.Agent.ExternalSystemPromptVisibility != v1.Agent_PROMPT_VISIBILITY_UNSPECIFIED {
		externalSystemPromptVisibility = parseAgentPromptVisibilityAPIV1(req.Agent.ExternalSystemPromptVisibility)
	}

	result, err := command.Send(ctx, s.commandBus, command.CreateAgent{
		ActorID:                        subject,
		Alias:                          req.Agent.Alias,
		Description:                    req.Agent.Description,
		InternalSystemPrompt:           internalSystemPrompt,
		InternalSystemPromptVisibility: internalSystemPromptVisibility,
		ExternalSystemPrompt:           externalSystemPrompt,
		ExternalSystemPromptVisibility: externalSystemPromptVisibility,
	})
	if err != nil {
		return nil, err
	}

	return formatAgentAPIV1(result.Agent), nil
}

func (s *API) UpdateAgent(ctx context.Context, req *v1.UpdateAgentRequest) (*v1.Agent, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	agentID, err := parseAgentName(req.Agent.Name)
	if err != nil {
		return nil, err
	}

	var (
		alias                          *string
		description                    *string
		internalSystemPrompt           *string
		internalSystemPromptVisibility *string
		externalSystemPrompt           *string
		externalSystemPromptVisibility *string
	)
	if req.UpdateMask == nil || len(req.UpdateMask.Paths) == 0 {
		if req.Agent.Alias != "" {
			value := req.Agent.Alias
			alias = &value
		}
		if req.Agent.Description != "" {
			value := req.Agent.Description
			description = &value
		}
		if req.Agent.InternalSystemPrompt != nil {
			value := *req.Agent.InternalSystemPrompt
			internalSystemPrompt = &value
		}
		if req.Agent.InternalSystemPromptVisibility != v1.Agent_PROMPT_VISIBILITY_UNSPECIFIED {
			value := parseAgentPromptVisibilityAPIV1(req.Agent.InternalSystemPromptVisibility)
			internalSystemPromptVisibility = &value
		}
		if req.Agent.ExternalSystemPrompt != nil {
			value := *req.Agent.ExternalSystemPrompt
			externalSystemPrompt = &value
		}
		if req.Agent.ExternalSystemPromptVisibility != v1.Agent_PROMPT_VISIBILITY_UNSPECIFIED {
			value := parseAgentPromptVisibilityAPIV1(req.Agent.ExternalSystemPromptVisibility)
			externalSystemPromptVisibility = &value
		}
	} else {
		for _, path := range req.UpdateMask.Paths {
			switch path {
			case "*":
				if len(req.UpdateMask.Paths) > 1 {
					return nil, ErrInvalidUpdateMaskPath
				}

				aliasValue := req.Agent.Alias
				alias = &aliasValue

				descriptionValue := req.Agent.Description
				description = &descriptionValue

				var internalValue string
				if req.Agent.InternalSystemPrompt != nil {
					internalValue = *req.Agent.InternalSystemPrompt
				}
				internalSystemPrompt = &internalValue

				internalVisibilityValue := "PRIVATE"
				if req.Agent.InternalSystemPromptVisibility != v1.Agent_PROMPT_VISIBILITY_UNSPECIFIED {
					internalVisibilityValue = parseAgentPromptVisibilityAPIV1(req.Agent.InternalSystemPromptVisibility)
				}
				internalSystemPromptVisibility = &internalVisibilityValue

				var externalValue string
				if req.Agent.ExternalSystemPrompt != nil {
					externalValue = *req.Agent.ExternalSystemPrompt
				}
				externalSystemPrompt = &externalValue

				externalVisibilityValue := "PRIVATE"
				if req.Agent.ExternalSystemPromptVisibility != v1.Agent_PROMPT_VISIBILITY_UNSPECIFIED {
					externalVisibilityValue = parseAgentPromptVisibilityAPIV1(req.Agent.ExternalSystemPromptVisibility)
				}
				externalSystemPromptVisibility = &externalVisibilityValue

			case "alias":
				value := req.Agent.Alias
				alias = &value

			case "description":
				value := req.Agent.Description
				description = &value

			case "internal_system_prompt":
				var value string
				if req.Agent.InternalSystemPrompt != nil {
					value = *req.Agent.InternalSystemPrompt
				}
				internalSystemPrompt = &value

			case "internal_system_prompt_visibility":
				value := parseAgentPromptVisibilityAPIV1(req.Agent.InternalSystemPromptVisibility)
				internalSystemPromptVisibility = &value

			case "external_system_prompt":
				var value string
				if req.Agent.ExternalSystemPrompt != nil {
					value = *req.Agent.ExternalSystemPrompt
				}
				externalSystemPrompt = &value

			case "external_system_prompt_visibility":
				value := parseAgentPromptVisibilityAPIV1(req.Agent.ExternalSystemPromptVisibility)
				externalSystemPromptVisibility = &value

			default:
				return nil, ErrInvalidUpdateMaskPath
			}
		}
	}

	result, err := command.Send(ctx, s.commandBus, command.UpdateAgent{
		ActorID:                        subject,
		AgentID:                        agentID,
		Alias:                          alias,
		Description:                    description,
		InternalSystemPrompt:           internalSystemPrompt,
		InternalSystemPromptVisibility: internalSystemPromptVisibility,
		ExternalSystemPrompt:           externalSystemPrompt,
		ExternalSystemPromptVisibility: externalSystemPromptVisibility,
	})
	if err != nil {
		return nil, err
	}

	return formatAgentAPIV1(result.Agent), nil
}

func (s *API) DeleteAgent(ctx context.Context, req *v1.DeleteAgentRequest) (*emptypb.Empty, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	agentID, err := parseAgentName(req.Name)
	if err != nil {
		return nil, err
	}

	if _, err := command.Send(ctx, s.commandBus, command.DeleteAgent{
		ActorID: subject,
		AgentID: agentID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *API) GetUserModel(ctx context.Context, req *v1.GetUserModelRequest) (*v1.UserModel, error) {
	userID, userModelID, err := parseUserModelName(req.Name)
	if err != nil {
		return nil, err
	}
	userID, err = resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.GetUserModel{
		UserID:      userID,
		UserModelID: userModelID,
	})
	if err != nil {
		return nil, err
	}

	return formatUserModelAPIV1(result.UserModel), nil
}

func (s *API) ListUserModels(ctx context.Context, req *v1.ListUserModelsRequest) (*v1.ListUserModelsResponse, error) {
	userID, err := parseUserName(req.Parent)
	if err != nil {
		return nil, err
	}
	userID, err = resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.PageSize < 0 {
		return nil, ErrInvalidPageSize
	}
	if req.PageSize == 0 {
		req.PageSize = userModelDefaultPageSize
	}
	req.PageSize = min(req.PageSize, userModelMaximumPageSize)

	modelID, err := parseUserModelFilter(req.Filter)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.ListUserModels{
		UserID:    userID,
		ModelID:   modelID,
		PageSize:  req.PageSize,
		PageToken: req.PageToken,
	})
	if err != nil {
		return nil, err
	}

	userModels := make([]*v1.UserModel, len(result.UserModels))
	for i, userModel := range result.UserModels {
		userModels[i] = formatUserModelAPIV1(userModel)
	}

	return &v1.ListUserModelsResponse{
		UserModels:    userModels,
		NextPageToken: result.NextPageToken,
	}, nil
}

func (s *API) BatchGetUserModels(ctx context.Context, req *v1.BatchGetUserModelsRequest) (*v1.BatchGetUserModelsResponse, error) {
	if len(req.Names) > userModelMaximumBatchSize {
		return nil, ErrInvalidUserModelBatchSize
	}

	userID, err := parseUserName(req.Parent)
	if err != nil {
		return nil, err
	}
	userID, err = resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	userModelIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		nameUserID, userModelID, err := parseUserModelName(name)
		if err != nil {
			return nil, err
		}
		nameUserID, err = resolveUserID(ctx, nameUserID)
		if err != nil {
			return nil, err
		}
		if nameUserID != userID {
			return nil, ErrInvalidUserModelResourceName
		}

		userModelIDs[i] = userModelID
	}

	result, err := query.Send(ctx, s.queryBus, query.BatchGetUserModels{
		UserID:       userID,
		UserModelIDs: userModelIDs,
	})
	if err != nil {
		return nil, err
	}

	userModels := make([]*v1.UserModel, len(result.UserModels))
	for i, userModel := range result.UserModels {
		userModels[i] = formatUserModelAPIV1(userModel)
	}

	return &v1.BatchGetUserModelsResponse{
		UserModels: userModels,
	}, nil
}

func (s *API) LookupUserModels(ctx context.Context, req *v1.LookupUserModelsRequest) (*v1.LookupUserModelsResponse, error) {
	if len(req.Names) > userModelMaximumBatchSize {
		return nil, ErrInvalidUserModelBatchSize
	}

	userID, err := parseUserName(req.Parent)
	if err != nil {
		return nil, err
	}
	userID, err = resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	userModelIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		nameUserID, userModelID, err := parseUserModelName(name)
		if err != nil {
			return nil, err
		}
		nameUserID, err = resolveUserID(ctx, nameUserID)
		if err != nil {
			return nil, err
		}
		if nameUserID != userID {
			return nil, ErrInvalidUserModelResourceName
		}

		userModelIDs[i] = userModelID
	}

	result, err := query.Send(ctx, s.queryBus, query.LookupUserModels{
		UserID:       userID,
		UserModelIDs: userModelIDs,
	})
	if err != nil {
		return nil, err
	}

	userModels := make(map[string]*v1.UserModel, len(result.UserModels))
	for i, name := range req.Names {
		userModel, ok := result.UserModels[userModelIDs[i]]
		if !ok {
			continue
		}

		userModels[name] = formatUserModelAPIV1(userModel)
	}

	return &v1.LookupUserModelsResponse{
		UserModels: userModels,
	}, nil
}

func (s *API) CreateUserModel(ctx context.Context, req *v1.CreateUserModelRequest) (*v1.UserModel, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	userID, err := parseUserName(req.Parent)
	if err != nil {
		return nil, err
	}
	if isSelf(userID) {
		userID = subject
	}
	if userID != subject {
		return nil, ErrForbidden
	}

	modelID, err := parseModelName(req.UserModel.Model)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.AddUserModel{
		ActorID: subject,
		ModelID: modelID,
	})
	if err != nil {
		return nil, err
	}

	return formatUserModelAPIV1(result.UserModel), nil
}

func (s *API) DeleteUserModel(ctx context.Context, req *v1.DeleteUserModelRequest) (*emptypb.Empty, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	userID, userModelID, err := parseUserModelName(req.Name)
	if err != nil {
		return nil, err
	}
	if isSelf(userID) {
		userID = subject
	}
	if userID != subject {
		return nil, ErrForbidden
	}

	if _, err := command.Send(ctx, s.commandBus, command.RemoveUserModel{
		ActorID:     subject,
		UserModelID: userModelID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func (s *API) GetUserAgent(ctx context.Context, req *v1.GetUserAgentRequest) (*v1.UserAgent, error) {
	userID, userAgentID, err := parseUserAgentName(req.Name)
	if err != nil {
		return nil, err
	}
	userID, err = resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.GetUserAgent{
		UserID:      userID,
		UserAgentID: userAgentID,
	})
	if err != nil {
		return nil, err
	}

	return formatUserAgentAPIV1(result.UserAgent), nil
}

func (s *API) ListUserAgents(ctx context.Context, req *v1.ListUserAgentsRequest) (*v1.ListUserAgentsResponse, error) {
	userID, err := parseUserName(req.Parent)
	if err != nil {
		return nil, err
	}
	userID, err = resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if req.PageSize < 0 {
		return nil, ErrInvalidPageSize
	}
	if req.PageSize == 0 {
		req.PageSize = userAgentDefaultPageSize
	}
	req.PageSize = min(req.PageSize, userAgentMaximumPageSize)

	agentID, err := parseUserAgentFilter(req.Filter)
	if err != nil {
		return nil, err
	}

	result, err := query.Send(ctx, s.queryBus, query.ListUserAgents{
		UserID:    userID,
		AgentID:   agentID,
		PageSize:  req.PageSize,
		PageToken: req.PageToken,
	})
	if err != nil {
		return nil, err
	}

	userAgents := make([]*v1.UserAgent, len(result.UserAgents))
	for i, userAgent := range result.UserAgents {
		userAgents[i] = formatUserAgentAPIV1(userAgent)
	}

	return &v1.ListUserAgentsResponse{
		UserAgents:    userAgents,
		NextPageToken: result.NextPageToken,
	}, nil
}

func (s *API) BatchGetUserAgents(ctx context.Context, req *v1.BatchGetUserAgentsRequest) (*v1.BatchGetUserAgentsResponse, error) {
	if len(req.Names) > userAgentMaximumBatchSize {
		return nil, ErrInvalidUserAgentBatchSize
	}

	userID, err := parseUserName(req.Parent)
	if err != nil {
		return nil, err
	}
	userID, err = resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	userAgentIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		nameUserID, userAgentID, err := parseUserAgentName(name)
		if err != nil {
			return nil, err
		}
		nameUserID, err = resolveUserID(ctx, nameUserID)
		if err != nil {
			return nil, err
		}
		if nameUserID != userID {
			return nil, ErrInvalidUserAgentResourceName
		}

		userAgentIDs[i] = userAgentID
	}

	result, err := query.Send(ctx, s.queryBus, query.BatchGetUserAgents{
		UserID:       userID,
		UserAgentIDs: userAgentIDs,
	})
	if err != nil {
		return nil, err
	}

	userAgents := make([]*v1.UserAgent, len(result.UserAgents))
	for i, userAgent := range result.UserAgents {
		userAgents[i] = formatUserAgentAPIV1(userAgent)
	}

	return &v1.BatchGetUserAgentsResponse{
		UserAgents: userAgents,
	}, nil
}

func (s *API) LookupUserAgents(ctx context.Context, req *v1.LookupUserAgentsRequest) (*v1.LookupUserAgentsResponse, error) {
	if len(req.Names) > userAgentMaximumBatchSize {
		return nil, ErrInvalidUserAgentBatchSize
	}

	userID, err := parseUserName(req.Parent)
	if err != nil {
		return nil, err
	}
	userID, err = resolveUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	userAgentIDs := make([]string, len(req.Names))
	for i, name := range req.Names {
		nameUserID, userAgentID, err := parseUserAgentName(name)
		if err != nil {
			return nil, err
		}
		nameUserID, err = resolveUserID(ctx, nameUserID)
		if err != nil {
			return nil, err
		}
		if nameUserID != userID {
			return nil, ErrInvalidUserAgentResourceName
		}

		userAgentIDs[i] = userAgentID
	}

	result, err := query.Send(ctx, s.queryBus, query.LookupUserAgents{
		UserID:       userID,
		UserAgentIDs: userAgentIDs,
	})
	if err != nil {
		return nil, err
	}

	userAgents := make(map[string]*v1.UserAgent, len(result.UserAgents))
	for i, name := range req.Names {
		userAgent, ok := result.UserAgents[userAgentIDs[i]]
		if !ok {
			continue
		}

		userAgents[name] = formatUserAgentAPIV1(userAgent)
	}

	return &v1.LookupUserAgentsResponse{
		UserAgents: userAgents,
	}, nil
}

func (s *API) CreateUserAgent(ctx context.Context, req *v1.CreateUserAgentRequest) (*v1.UserAgent, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	userID, err := parseUserName(req.Parent)
	if err != nil {
		return nil, err
	}
	if isSelf(userID) {
		userID = subject
	}
	if userID != subject {
		return nil, ErrForbidden
	}

	agentID, err := parseAgentName(req.UserAgent.Agent)
	if err != nil {
		return nil, err
	}

	result, err := command.Send(ctx, s.commandBus, command.AddUserAgent{
		ActorID: subject,
		AgentID: agentID,
	})
	if err != nil {
		return nil, err
	}

	return formatUserAgentAPIV1(result.UserAgent), nil
}

func (s *API) DeleteUserAgent(ctx context.Context, req *v1.DeleteUserAgentRequest) (*emptypb.Empty, error) {
	subject, err := parseSubject(ctx)
	if err != nil {
		return nil, err
	}

	userID, userAgentID, err := parseUserAgentName(req.Name)
	if err != nil {
		return nil, err
	}
	if isSelf(userID) {
		userID = subject
	}
	if userID != subject {
		return nil, ErrForbidden
	}

	if _, err := command.Send(ctx, s.commandBus, command.RemoveUserAgent{
		ActorID:     subject,
		UserAgentID: userAgentID,
	}); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}

func formatModelAPIV1(model common.ModelResult) *v1.Model {
	return &v1.Model{
		Name:        formatModelName(model.ID),
		User:        formatUserName(model.UserID),
		DisplayName: model.DisplayName,
		Description: model.Description,
		Provider:    formatModelProviderAPIV1(model.Provider),
		BaseUrl:     model.BaseURL,
		BaseModel:   model.BaseModel,
		ApiKeySet:   model.APIKeySet,
		CreateTime:  timestamppb.New(model.CreateTime),
		UpdateTime:  timestamppb.New(model.UpdateTime),
	}
}

func formatAgentAPIV1(agent common.AgentResult) *v1.Agent {
	return &v1.Agent{
		Name:                           formatAgentName(agent.ID),
		User:                           formatUserName(agent.UserID),
		Alias:                          agent.Alias,
		Description:                    agent.Description,
		InternalSystemPrompt:           agent.InternalSystemPrompt,
		InternalSystemPromptVisibility: formatAgentPromptVisibilityAPIV1(agent.InternalSystemPromptVisibility),
		ExternalSystemPrompt:           agent.ExternalSystemPrompt,
		ExternalSystemPromptVisibility: formatAgentPromptVisibilityAPIV1(agent.ExternalSystemPromptVisibility),
		CreateTime:                     timestamppb.New(agent.CreateTime),
		UpdateTime:                     timestamppb.New(agent.UpdateTime),
	}
}

func formatUserModelAPIV1(userModel common.UserModelResult) *v1.UserModel {
	return &v1.UserModel{
		Name:       formatUserModelName(userModel.UserID, userModel.ID),
		Model:      formatModelName(userModel.ModelID),
		CreateTime: timestamppb.New(userModel.CreateTime),
		UpdateTime: timestamppb.New(userModel.UpdateTime),
	}
}

func formatUserAgentAPIV1(userAgent common.UserAgentResult) *v1.UserAgent {
	return &v1.UserAgent{
		Name:       formatUserAgentName(userAgent.UserID, userAgent.ID),
		Agent:      formatAgentName(userAgent.AgentID),
		CreateTime: timestamppb.New(userAgent.CreateTime),
		UpdateTime: timestamppb.New(userAgent.UpdateTime),
	}
}

func formatModelProviderAPIV1(provider string) v1.Model_Provider {
	switch provider {
	case "OPENAI_COMPATIBLE":
		return v1.Model_OPENAI_COMPATIBLE
	case "OPENAI_RESPONSES":
		return v1.Model_OPENAI_RESPONSES
	case "ANTHROPIC":
		return v1.Model_ANTHROPIC
	case "GEMINI":
		return v1.Model_GEMINI
	default:
		return v1.Model_PROVIDER_UNSPECIFIED
	}
}

func parseModelProviderAPIV1(provider v1.Model_Provider) string {
	switch provider {
	case v1.Model_OPENAI_COMPATIBLE:
		return "OPENAI_COMPATIBLE"
	case v1.Model_OPENAI_RESPONSES:
		return "OPENAI_RESPONSES"
	case v1.Model_ANTHROPIC:
		return "ANTHROPIC"
	case v1.Model_GEMINI:
		return "GEMINI"
	default:
		return ""
	}
}

func formatAgentPromptVisibilityAPIV1(visibility string) v1.Agent_PromptVisibility {
	switch visibility {
	case "PRIVATE":
		return v1.Agent_PRIVATE
	case "PUBLIC":
		return v1.Agent_PUBLIC
	default:
		return v1.Agent_PROMPT_VISIBILITY_UNSPECIFIED
	}
}

func parseAgentPromptVisibilityAPIV1(visibility v1.Agent_PromptVisibility) string {
	switch visibility {
	case v1.Agent_PRIVATE:
		return "PRIVATE"
	case v1.Agent_PUBLIC:
		return "PUBLIC"
	default:
		return ""
	}
}

func parseSubject(ctx context.Context) (string, error) {
	claims, ok := kjwt.FromContext(ctx)
	if !ok {
		return "", ErrUnauthenticated
	}

	subject, err := claims.GetSubject()
	if err != nil || subject == "" {
		return "", ErrUnauthenticated
	}

	return subject, nil
}

func parseModelName(name string) (string, error) {
	var modelID string
	if err := resourcename.Sscan(name, modelResourcePattern, &modelID); err != nil {
		return "", ErrInvalidModelResourceName
	}

	return modelID, nil
}

func formatModelName(modelID string) string {
	return resourcename.Sprint(modelResourcePattern, modelID)
}

func parseAgentName(name string) (string, error) {
	var agentID string
	if err := resourcename.Sscan(name, agentResourcePattern, &agentID); err != nil {
		return "", ErrInvalidAgentResourceName
	}

	return agentID, nil
}

func formatAgentName(agentID string) string {
	return resourcename.Sprint(agentResourcePattern, agentID)
}

func formatUserName(userID string) string {
	return resourcename.Sprint(userResourcePattern, userID)
}

func parseUserName(name string) (string, error) {
	var userID string
	if err := resourcename.Sscan(name, userResourcePattern, &userID); err != nil {
		return "", ErrInvalidUserResourceName
	}

	return userID, nil
}

func parseUserModelName(name string) (string, string, error) {
	var userID, userModelID string
	if err := resourcename.Sscan(name, userModelResourcePattern, &userID, &userModelID); err != nil {
		return "", "", ErrInvalidUserModelResourceName
	}

	return userID, userModelID, nil
}

func formatUserModelName(userID string, userModelID string) string {
	return resourcename.Sprint(userModelResourcePattern, userID, userModelID)
}

func parseUserAgentName(name string) (string, string, error) {
	var userID, userAgentID string
	if err := resourcename.Sscan(name, userAgentResourcePattern, &userID, &userAgentID); err != nil {
		return "", "", ErrInvalidUserAgentResourceName
	}

	return userID, userAgentID, nil
}

func formatUserAgentName(userID string, userAgentID string) string {
	return resourcename.Sprint(userAgentResourcePattern, userID, userAgentID)
}

func isSelf(userID string) bool {
	return userID == "me"
}

func resolveUserID(ctx context.Context, userID string) (string, error) {
	if !isSelf(userID) {
		return userID, nil
	}

	return parseSubject(ctx)
}

func mustNewFilterDeclarations(opts ...filtering.DeclarationOption) *filtering.Declarations {
	declarations, err := filtering.NewDeclarations(opts...)
	if err != nil {
		panic(err)
	}

	return declarations
}

func parseUserModelFilter(filterString string) (*string, error) {
	modelName, err := parseEqualityStringFilter(filterString, userModelFilterDeclarations, "model")
	if err != nil || modelName == nil {
		return nil, err
	}

	modelID, err := parseModelName(*modelName)
	if err != nil {
		return nil, ErrInvalidFilter
	}

	return &modelID, nil
}

func parseUserAgentFilter(filterString string) (*string, error) {
	agentName, err := parseEqualityStringFilter(filterString, userAgentFilterDeclarations, "agent")
	if err != nil || agentName == nil {
		return nil, err
	}

	agentID, err := parseAgentName(*agentName)
	if err != nil {
		return nil, ErrInvalidFilter
	}

	return &agentID, nil
}

func parseEqualityStringFilter(filterString string, declarations *filtering.Declarations, field string) (*string, error) {
	if filterString == "" {
		return nil, nil
	}

	filter, err := filtering.ParseFilterString(filterString, declarations)
	if err != nil {
		return nil, ErrInvalidFilter
	}
	if filter.CheckedExpr == nil {
		return nil, nil
	}

	callExpr := filter.CheckedExpr.GetExpr().GetCallExpr()
	if callExpr == nil || callExpr.GetFunction() != filtering.FunctionEquals || len(callExpr.GetArgs()) != 2 {
		return nil, ErrInvalidFilter
	}

	lhs, rhs := callExpr.GetArgs()[0], callExpr.GetArgs()[1]
	if lhs.GetIdentExpr().GetName() == field {
		if strVal, ok := rhs.GetConstExpr().GetConstantKind().(*expr.Constant_StringValue); ok {
			value := strVal.StringValue
			return &value, nil
		}
	}
	if rhs.GetIdentExpr().GetName() == field {
		if strVal, ok := lhs.GetConstExpr().GetConstantKind().(*expr.Constant_StringValue); ok {
			value := strVal.StringValue
			return &value, nil
		}
	}

	return nil, ErrInvalidFilter
}
