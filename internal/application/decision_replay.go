package application

import (
	"context"
	"encoding/json"

	"corridorops/internal/fault"
	"corridorops/internal/policy"
	"corridorops/internal/store"
)

func decodeDecisionReplay(stored store.StoredDecision) (DecisionResponse, error) {
	var result policy.Result
	if err := json.Unmarshal(stored.Result, &result); err != nil {
		return DecisionResponse{}, fault.Wrap(
			fault.CodeInternal,
			"coordinator.evaluate",
			"decode replayed result",
			err,
		)
	}
	return DecisionResponse{
		Rule:     stored.Rule,
		Result:   result,
		AuditID:  stored.AuditID,
		OutboxID: stored.OutboxID,
	}, nil
}

func loadDecisionReplay(ctx context.Context, repository *store.DecisionRepository, request DecisionRequest) (DecisionResponse, bool, error) {
	stored, ok, err := repository.Find(ctx, request.Context.TenantID, request.RequestID)
	if err != nil {
		return DecisionResponse{}, false, err
	}
	if !ok {
		return DecisionResponse{}, false, nil
	}
	response, err := decodeDecisionReplay(stored)
	if err != nil {
		return DecisionResponse{}, false, err
	}
	return response, true, nil
}
