package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type GetModel struct {
	ActorID string
	ModelID string
}

type GetModelResult struct {
	Model common.ModelResult
}

func (GetModel) resultType() GetModelResult {
	return GetModelResult{}
}

type GetModelHandler Handler[GetModel, GetModelResult]

type getModelHandler struct {
	modelQuery Model
}

func NewGetModelHandler(
	modelQuery Model,
) GetModelHandler {
	return &getModelHandler{
		modelQuery: modelQuery,
	}
}

func (h *getModelHandler) Handle(
	ctx context.Context,
	qry GetModel,
) (GetModelResult, error) {
	actorID := vo.NewUserID(qry.ActorID)
	modelID, _ := vo.NewModelID(qry.ModelID)

	model, err := h.modelQuery.Find(ctx, modelID, ModelScope{
		UserID: actorID,
	})
	if err != nil {
		return GetModelResult{}, err
	}
	if model == nil {
		return GetModelResult{}, common.ErrModelNotFound
	}

	return GetModelResult{
		Model: *model,
	}, nil
}
