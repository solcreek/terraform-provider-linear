package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types/basetypes"
)

func TestStripRecurringLastRecurredAt(t *testing.T) {
	input := map[string]any{
		"title": "Verify payouts",
		"schedule": map[string]any{
			"interval":       float64(1),
			"type":           "months",
			"startAt":        "2025-07-07",
			"lastRecurredAt": "2026-12-07",
		},
	}

	stripped := stripRecurringLastRecurredAt(input).(map[string]any)
	strippedSched := stripped["schedule"].(map[string]any)
	if _, ok := strippedSched["lastRecurredAt"]; ok {
		t.Fatalf("expected lastRecurredAt to be stripped")
	}
	if strippedSched["interval"] != float64(1) || strippedSched["startAt"] != "2025-07-07" {
		t.Fatalf("unexpected stripped schedule: %#v", strippedSched)
	}
	// Original map must not be mutated.
	origSched := input["schedule"].(map[string]any)
	if origSched["lastRecurredAt"] != "2026-12-07" {
		t.Fatalf("original map was mutated: %#v", origSched)
	}
}

func TestExtractRecurringLastRecurredAt(t *testing.T) {
	rawObj := json.RawMessage(`{"title":"Verify","schedule":{"interval":1,"lastRecurredAt":"2026-12-07"}}`)
	got, ok := extractRecurringLastRecurredAt(rawObj)
	if !ok || got != "2026-12-07" {
		t.Fatalf("expected (2026-12-07, true), got (%v, %v)", got, ok)
	}

	// Linear wire format encodes templateData as a JSON string inside JSON.
	rawWire, err := json.Marshal(string(rawObj))
	if err != nil {
		t.Fatal(err)
	}
	got, ok = extractRecurringLastRecurredAt(rawWire)
	if !ok || got != "2026-12-07" {
		t.Fatalf("expected (2026-12-07, true) from wire string, got (%v, %v)", got, ok)
	}

	noSchedule := json.RawMessage(`{"title":"Plain issue"}`)
	if val, ok := extractRecurringLastRecurredAt(noSchedule); ok {
		t.Fatalf("expected false for non-recurring payload, got (%v, true)", val)
	}
}

func TestDecodeTemplateDataForType(t *testing.T) {
	rawWire, err := json.Marshal(`{"title":"Verify","schedule":{"interval":1,"type":"months","startAt":"2025-07-07","lastRecurredAt":"2026-12-07"}}`)
	if err != nil {
		t.Fatal(err)
	}

	recVal, err := decodeTemplateDataForType(rawWire, "recurringIssue")
	if err != nil {
		t.Fatalf("decode recurringIssue: %v", err)
	}
	var recMap map[string]any
	if err := json.Unmarshal([]byte(recVal.ValueString()), &recMap); err != nil {
		t.Fatal(err)
	}
	if _, ok := recMap["schedule"].(map[string]any)["lastRecurredAt"]; ok {
		t.Fatalf("expected decodeTemplateDataForType to strip lastRecurredAt for recurringIssue")
	}

	// Semantic equals must ignore both key order and schedule.lastRecurredAt.
	other := templateDataJSONValue{
		StringValue: basetypes.NewStringValue(`{"schedule":{"type":"months","interval":1,"startAt":"2025-07-07"},"title":"Verify"}`),
	}
	eq, diags := recVal.StringSemanticEquals(context.Background(), other)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	if !eq {
		t.Fatalf("expected semantic equality ignoring lastRecurredAt and key ordering")
	}

	withWatermark := templateDataJSONValue{
		StringValue: basetypes.NewStringValue(`{"title":"Verify","schedule":{"interval":1,"type":"months","startAt":"2025-07-07","lastRecurredAt":"2027-01-07"}}`),
	}
	eq, diags = other.StringSemanticEquals(context.Background(), withWatermark)
	if diags.HasError() || !eq {
		t.Fatalf("expected semantic equality when only lastRecurredAt differs, eq=%v diags=%v", eq, diags)
	}
}

func TestApplyLiveRecurringLastRecurredAt(t *testing.T) {
	liveWithCursor := json.RawMessage(`{"title":"Verify","schedule":{"interval":1,"lastRecurredAt":"2026-12-07"}}`)
	liveWithoutCursor := json.RawMessage(`{"title":"Verify","schedule":{"interval":1}}`)
	liveWithNullCursor := json.RawMessage(`{"title":"Verify","schedule":{"interval":1,"lastRecurredAt":null}}`)

	t.Run("omitted configured cursor adopts live cursor", func(t *testing.T) {
		sched := map[string]any{"interval": float64(1)}
		applyLiveRecurringLastRecurredAt(sched, liveWithCursor)
		if sched["lastRecurredAt"] != "2026-12-07" {
			t.Fatalf("expected live cursor %q, got %v", "2026-12-07", sched["lastRecurredAt"])
		}
	})

	t.Run("stale configured cursor replaced by live cursor", func(t *testing.T) {
		sched := map[string]any{"interval": float64(1), "lastRecurredAt": "2025-07-07"}
		applyLiveRecurringLastRecurredAt(sched, liveWithCursor)
		if sched["lastRecurredAt"] != "2026-12-07" {
			t.Fatalf("expected live cursor %q, got %v", "2026-12-07", sched["lastRecurredAt"])
		}
	})

	t.Run("null configured cursor replaced by live cursor", func(t *testing.T) {
		sched := map[string]any{"interval": float64(1), "lastRecurredAt": nil}
		applyLiveRecurringLastRecurredAt(sched, liveWithCursor)
		if sched["lastRecurredAt"] != "2026-12-07" {
			t.Fatalf("expected live cursor %q, got %v", "2026-12-07", sched["lastRecurredAt"])
		}
	})

	t.Run("stale configured cursor deleted when live has no cursor", func(t *testing.T) {
		sched := map[string]any{"interval": float64(1), "lastRecurredAt": "2025-07-07"}
		applyLiveRecurringLastRecurredAt(sched, liveWithoutCursor)
		if _, ok := sched["lastRecurredAt"]; ok {
			t.Fatalf("expected lastRecurredAt to be deleted, got %v", sched["lastRecurredAt"])
		}
	})

	t.Run("null configured cursor deleted when live cursor is null", func(t *testing.T) {
		sched := map[string]any{"interval": float64(1), "lastRecurredAt": nil}
		applyLiveRecurringLastRecurredAt(sched, liveWithNullCursor)
		if _, ok := sched["lastRecurredAt"]; ok {
			t.Fatalf("expected lastRecurredAt to be deleted, got %v", sched["lastRecurredAt"])
		}
	})
}
