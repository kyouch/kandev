package statussummary

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/events"
	"github.com/kandev/kandev/internal/task/models"
)

// @covers AC-TASKS-REWORK-LIMIT-002.1
func TestReworkHoldSummary(t *testing.T) {
	held := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	summary := ReworkHoldSummaryFromHold(&models.ReworkHold{
		TargetStepID: "build", TargetStep: strings.Repeat("界", 200), Rounds: 3, Limit: 3, HeldAt: held, Findings: "not in the summary",
	})
	require.NoError(t, validateReworkHold(summary))
	require.LessOrEqual(t, len(summary.TargetStep), maxReworkHoldStepBytes)
	encoded, err := (TaskStatusSummary{ReworkHold: summary}).SemanticJSON()
	require.NoError(t, err)
	require.Contains(t, string(encoded), `"rework_hold"`)
	require.NotContains(t, string(encoded), "not in the summary")
	require.Nil(t, ReworkHoldSummaryFromHold(nil))
	require.Error(t, validateReworkHold(&ReworkHoldSummary{TargetStepID: "build", HeldAt: held}))
}

func TestReworkHoldRefresh(t *testing.T) {
	hold := &ReworkHoldSummary{TargetStepID: "build", Rounds: 3, HeldAt: time.Unix(1, 0).UTC()}
	next := hold
	reads := 0
	projector := &Projector{loadReworkHold: func(context.Context, string) (*ReworkHoldSummary, error) {
		reads++
		return next, nil
	}}
	state := &projectionState{current: &TaskStatusSummary{}}

	changed, err := projector.refreshReworkHoldLocked(t.Context(), "task", state, events.MessageAdded)
	require.NoError(t, err)
	require.True(t, changed, "the first event reads a hold placed before this process started")
	state.current.ReworkHold = cloneReworkHold(state.reworkHold)

	changed, err = projector.refreshReworkHoldLocked(t.Context(), "task", state, events.MessageAdded)
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, 1, reads, "a chat message cannot change the hold")

	next = nil
	changed, err = projector.refreshReworkHoldLocked(t.Context(), "task", state, events.TaskUpdated)
	require.NoError(t, err)
	require.True(t, changed)
	require.Nil(t, state.reworkHold)
}
