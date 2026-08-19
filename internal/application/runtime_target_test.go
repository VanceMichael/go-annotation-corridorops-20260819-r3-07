package application

import (
	"context"
	"testing"
	"time"

	"corridorops/internal/policy"
)

func TestDecisionReplayDoesNotDuplicateSideEffects(t *testing.T) {
	coordinator, _, _, now := newRuntimeCoordinator(t)
	request := DecisionRequest{Rule: "InspectionWindowIsSafe", Actor: "planner", RequestID: "request-replay-decision", Context: policy.Context{TenantID: "tenant-a", StartsAt: now.Add(time.Hour), EndsAt: now.Add(2 * time.Hour), Confidence: 90, GasPPM: 10, WaterLevelCM: 100}}
	first, err := coordinator.Evaluate(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	second, err := coordinator.Evaluate(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	if first.AuditID != second.AuditID || first.OutboxID != second.OutboxID {
		t.Fatalf("replay changed IDs: first=%+v second=%+v", first, second)
	}
	overview, _ := coordinator.Overview(context.Background(), "tenant-a")
	if overview["audit_events"] != 1 || overview["outbox_jobs"] != 1 {
		t.Fatalf("replay duplicated effects: %+v", overview)
	}
}
