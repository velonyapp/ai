package query

import (
	"context"

	"github.com/velonyapp/ai/internal/application/common"
	"github.com/velonyapp/ai/internal/domain/vo"
)

type LookupModels struct {
	ActorID  string
	ModelIDs []string
}

type LookupModelsResult struct {
	Models map[string]common.ModelResult
}

func (LookupModels) resultType() LookupModelsResult {
	return LookupModelsResult{}
}

type LookupModelsHandler Handler[LookupModels, LookupModelsResult]

type lookupModelsHandler struct {
	modelQuery Model
}

func NewLookupModelsHandler(
	modelQuery Model,
) LookupModelsHandler {
	return &lookupModelsHandler{
		modelQuery: modelQuery,
	}
}

func (h *lookupModelsHandler) Handle(
	ctx context.Context,
	qry LookupModels,
) (LookupModelsResult, error) {
	actorID := vo.NewUserID(qry.ActorID)

	modelIDs := make([]vo.ModelID, len(qry.ModelIDs))
	for i, modelID := range qry.ModelIDs {
		modelIDs[i], _ = vo.NewModelID(modelID)
	}

	models, err := h.modelQuery.BatchFind(ctx, modelIDs, ModelScope{
		UserID: actorID,
	})
	if err != nil {
		return LookupModelsResult{}, err
	}

	modelResults := make(map[string]common.ModelResult, len(models))
	for i, modelID := range modelIDs {
		model, ok := models[modelID]
		if !ok {
			continue
		}

		modelResults[qry.ModelIDs[i]] = model
	}

	return LookupModelsResult{
		Models: modelResults,
	}, nil
}
