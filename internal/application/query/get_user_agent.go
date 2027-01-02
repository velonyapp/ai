package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type GetUserAgent struct {
	ActorID     string
	UserID      string
	UserAgentID string
}

type GetUserAgentResult struct {
	UserAgent common.UserAgentResult
}

func (GetUserAgent) resultType() GetUserAgentResult {
	return GetUserAgentResult{}
}

type GetUserAgentHandler Handler[GetUserAgent, GetUserAgentResult]

type getUserAgentHandler struct {
	userAgentQuery UserAgent
}

func NewGetUserAgentHandler(
	userAgentQuery UserAgent,
) GetUserAgentHandler {
	return &getUserAgentHandler{
		userAgentQuery: userAgentQuery,
	}
}

func (h *getUserAgentHandler) Handle(
	ctx context.Context,
	qry GetUserAgent,
) (GetUserAgentResult, error) {
	actorID := vo.NewUserID(qry.ActorID)
	userID := vo.NewUserID(qry.UserID)
	userAgentID, _ := vo.NewUserAgentID(qry.UserAgentID)

	userAgent, err := h.userAgentQuery.Find(ctx, userID, userAgentID, UserAgentScope{
		UserID: actorID,
	})
	if err != nil {
		return GetUserAgentResult{}, err
	}
	if userAgent == nil {
		return GetUserAgentResult{}, common.ErrUserAgentNotFound
	}

	return GetUserAgentResult{
		UserAgent: *userAgent,
	}, nil
}
