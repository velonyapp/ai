package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type BatchGetModels struct {
	ActorID  string
	ModelIDs []string
}

type BatchGetModelsResult struct {
	Models []common.ModelResult
}

func (BatchGetModels) resultType() BatchGetModelsResult {
	return BatchGetModelsResult{}
}

type BatchGetModelsHandler Handler[BatchGetModels, BatchGetModelsResult]

type batchGetModelsHandler struct {
	modelQuery Model
}

func NewBatchGetModelsHandler(
	modelQuery Model,
) BatchGetModelsHandler {
	return &batchGetModelsHandler{
		modelQuery: modelQuery,
	}
}

func (h *batchGetModelsHandler) Handle(
	ctx context.Context,
	qry BatchGetModels,
) (BatchGetModelsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	modelIDs := make([]vo.ModelID, len(qry.ModelIDs))
	for i, modelID := range qry.ModelIDs {
		modelIDs[i], _ = vo.NewModelID(modelID)
	}

	models, err := h.modelQuery.BatchFind(ctx, modelIDs, ModelScope{
		UserID: actorID,
	})
	if err != nil {
		return BatchGetModelsResult{}, err
	}

	modelResults := make([]common.ModelResult, len(modelIDs))
	for i, modelID := range modelIDs {
		model, ok := models[modelID]
		if !ok {
			return BatchGetModelsResult{}, common.ErrModelNotFound
		}

		modelResults[i] = model
	}

	return BatchGetModelsResult{
		Models: modelResults,
	}, nil
}
