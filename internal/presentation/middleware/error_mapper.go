package middleware

import (
	"context"
	"errors"

	apiv1 "github.com/velonyapp/ai/gen/api/v1"
	applicationcommon "github.com/velonyapp/ai/internal/application/common"
	presentationservice "github.com/velonyapp/ai/internal/presentation/service"

	kerrors "github.com/go-kratos/kratos/v3/errors"
	"github.com/go-kratos/kratos/v3/middleware"
)

type ErrorMapper middleware.Middleware

func NewErrorMapper() ErrorMapper {
	return ErrorMapper(
		func(next middleware.Handler) middleware.Handler {
			return func(ctx context.Context, req any) (any, error) {
				reply, err := next(ctx, req)
				if err == nil {
					return reply, nil
				}

				var kratosErr *kerrors.Error
				if errors.As(err, &kratosErr) && kratosErr.Code < 500 {
					return reply, err
				}

				switch {
				// Presentation Service
				case errors.Is(err, presentationservice.ErrInvalidModelResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidModelResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidModelBatchSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidModelBatchSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidAgentResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidAgentResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidAgentBatchSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidAgentBatchSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidUserModelResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidUserModelResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidUserModelBatchSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidUserModelBatchSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidUserAgentResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidUserAgentResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidUserAgentBatchSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidUserAgentBatchSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidUserResourceName):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidUserResourceName.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidUpdateMaskPath):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidUpdateMaskPath.Error(),
					)
				case errors.Is(err, presentationservice.ErrInvalidPageSize):
					return reply, kerrors.BadRequest("",
						presentationservice.ErrInvalidPageSize.Error(),
					)
				case errors.Is(err, presentationservice.ErrUnauthenticated):
					return reply, kerrors.Unauthorized("",
						presentationservice.ErrUnauthenticated.Error(),
					)
				case errors.Is(err, presentationservice.ErrForbidden):
					return reply, kerrors.Forbidden("",
						presentationservice.ErrForbidden.Error(),
					)

				// Application Common
				case errors.Is(err, applicationcommon.ErrVersionConflict):
					return reply, kerrors.Conflict(apiv1.ErrorReason_VERSION_CONFLICT.String(),
						applicationcommon.ErrVersionConflict.Error(),
					)
				case errors.Is(err, applicationcommon.ErrForbidden):
					return reply, kerrors.Forbidden("",
						applicationcommon.ErrForbidden.Error(),
					)
				case errors.Is(err, applicationcommon.ErrUserNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrUserNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrModelNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrModelNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrAgentNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrAgentNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrUserModelNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrUserModelNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrUserAgentNotFound):
					return reply, kerrors.NotFound("",
						applicationcommon.ErrUserAgentNotFound.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidPageToken):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrInvalidPageToken.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidModelDisplayName):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_MODEL_DISPLAY_NAME_INVALID.String(),
						applicationcommon.ErrInvalidModelDisplayName.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidModelDescription):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_MODEL_DESCRIPTION_INVALID.String(),
						applicationcommon.ErrInvalidModelDescription.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidModelProvider):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrInvalidModelProvider.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidModelBaseURL):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_MODEL_BASE_URL_INVALID.String(),
						applicationcommon.ErrInvalidModelBaseURL.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidModelBaseModel):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_MODEL_BASE_MODEL_INVALID.String(),
						applicationcommon.ErrInvalidModelBaseModel.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidModelAPIKey):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_MODEL_API_KEY_INVALID.String(),
						applicationcommon.ErrInvalidModelAPIKey.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidModelVisibility):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrInvalidModelVisibility.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidAgentAlias):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_AGENT_ALIAS_INVALID.String(),
						applicationcommon.ErrInvalidAgentAlias.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidAgentDescription):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_AGENT_DESCRIPTION_INVALID.String(),
						applicationcommon.ErrInvalidAgentDescription.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidAgentInternalSystemPrompt):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_AGENT_INTERNAL_SYSTEM_PROMPT_INVALID.String(),
						applicationcommon.ErrInvalidAgentInternalSystemPrompt.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidAgentExternalSystemPrompt):
					return reply, kerrors.BadRequest(apiv1.ErrorReason_AGENT_EXTERNAL_SYSTEM_PROMPT_INVALID.String(),
						applicationcommon.ErrInvalidAgentExternalSystemPrompt.Error(),
					)
				case errors.Is(err, applicationcommon.ErrInvalidAgentVisibility):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrInvalidAgentVisibility.Error(),
					)
				case errors.Is(err, applicationcommon.ErrCannotRemoveOwnedModel):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrCannotRemoveOwnedModel.Error(),
					)
				case errors.Is(err, applicationcommon.ErrCannotRemoveOwnedAgent):
					return reply, kerrors.BadRequest("",
						applicationcommon.ErrCannotRemoveOwnedAgent.Error(),
					)

				default:
					return reply, kerrors.InternalServer("",
						"internal server error",
					).WithCause(err)
				}
			}
		},
	)
}

func (m ErrorMapper) Middleware() middleware.Middleware {
	return middleware.Middleware(m)
}
