package statussummary

import (
	"context"
	"fmt"
	"time"

	"github.com/kandev/kandev/internal/events"
	"github.com/kandev/kandev/internal/task/models"
)

const maxReworkHoldStepBytes = 256

// ReworkHoldSummary is the bounded task-list view of a task that waits for a
// person after a rework limit. The findings stay behind the task API.
type ReworkHoldSummary struct {
	TargetStepID string    `json:"target_step_id"`
	TargetStep   string    `json:"target_step,omitempty"`
	Rounds       int       `json:"rounds"`
	HeldAt       time.Time `json:"held_at"`
}

// ReworkHoldLoader reads the current rework hold of one task.
type ReworkHoldLoader func(context.Context, string) (*ReworkHoldSummary, error)

// ReworkHoldSummaryFromHold maps a stored hold to its task-list projection.
func ReworkHoldSummaryFromHold(hold *models.ReworkHold) *ReworkHoldSummary {
	if hold == nil {
		return nil
	}
	return &ReworkHoldSummary{
		TargetStepID: hold.TargetStepID,
		TargetStep:   truncateString(hold.TargetStep, maxReworkHoldStepBytes),
		Rounds:       hold.Rounds,
		HeldAt:       hold.HeldAt.UTC(),
	}
}

func validateReworkHold(hold *ReworkHoldSummary) error {
	if hold == nil {
		return nil
	}
	if hold.TargetStepID == "" || hold.Rounds <= 0 || hold.HeldAt.IsZero() {
		return fmt.Errorf("rework hold requires a target step, its rounds and a time")
	}
	if err := validateUTF8Bytes("rework hold step id", hold.TargetStepID, maxReworkHoldStepBytes); err != nil {
		return err
	}
	return validateUTF8Bytes("rework hold step", hold.TargetStep, maxReworkHoldStepBytes)
}

func cloneReworkHold(hold *ReworkHoldSummary) *ReworkHoldSummary {
	if hold == nil {
		return nil
	}
	copy := *hold
	return &copy
}

func equalReworkHold(left, right *ReworkHoldSummary) bool {
	if left == nil || right == nil {
		return left == right
	}
	return left.TargetStepID == right.TargetStepID && left.TargetStep == right.TargetStep &&
		left.Rounds == right.Rounds && left.HeldAt.Equal(right.HeldAt)
}

// refreshReworkHoldLocked re-reads the hold after an event that can place or
// clear one and reports whether the projection changed.
func (p *Projector) refreshReworkHoldLocked(
	ctx context.Context, taskID string, state *projectionState, eventType string,
) (bool, error) {
	if p.loadReworkHold == nil || (state.reworkHoldObserved && !isReworkHoldRefreshEvent(eventType)) {
		return false, nil
	}
	next, err := p.loadReworkHold(ctx, taskID)
	if err != nil {
		return false, fmt.Errorf("load rework hold for task status summary %q: %w", taskID, err)
	}
	changed := state.current == nil || !state.reworkHoldObserved ||
		!equalReworkHold(state.reworkHold, next) || !equalReworkHold(state.current.ReworkHold, next)
	state.reworkHold = cloneReworkHold(next)
	state.reworkHoldObserved = true
	return changed, nil
}

func (p *Projector) restoreReworkHold(ctx context.Context, taskID string, state *projectionState) error {
	if p.loadReworkHold == nil {
		return nil
	}
	hold, err := p.loadReworkHold(ctx, taskID)
	if err != nil {
		return fmt.Errorf("load rework hold for task status summary %q: %w", taskID, err)
	}
	state.reworkHold = cloneReworkHold(hold)
	state.reworkHoldObserved = true
	return nil
}

func isReworkHoldRefreshEvent(eventType string) bool {
	switch eventType {
	case events.TaskCreated, events.TaskUpdated, events.TaskStateChanged:
		return true
	default:
		return false
	}
}
