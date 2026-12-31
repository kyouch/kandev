package orchestrator

import (
	"context"
	"errors"

	"go.uber.org/zap"

	"github.com/kandev/kandev/internal/orchestrator/messagequeue"
	"github.com/kandev/kandev/internal/steptelemetry"
	"github.com/kandev/kandev/internal/task/models"
	"github.com/kandev/kandev/internal/task/repository"
	wfmodels "github.com/kandev/kandev/internal/workflow/models"
)

// stopTurnEndOnReworkHold leaves a task that waits for a person in its step when
// a turn ends, and settles that turn so it is not evaluated again. A failed read
// does not release the task: the move's own transaction checks the hold again.
func (s *Service) stopTurnEndOnReworkHold(
	ctx context.Context, task *models.Task, session *models.TaskSession, step *wfmodels.WorkflowStep, cause turnCompletionCause,
) bool {
	repo, ok := s.repo.(repository.ReworkHoldRepository)
	if !ok {
		return false
	}
	hold, err := repo.GetReworkHold(ctx, task.ID)
	if err != nil {
		s.logger.Warn("failed to read rework hold", zap.String("task_id", task.ID), zap.Error(err))
		return false
	}
	if hold == nil {
		return false
	}
	if cause != turnCompletionCauseUserCancellation {
		guarded := s.withStepCompletionEntryGuard(ctx, task.ID, session, step, cause)
		s.markStepCompletionBlocked(guarded, task.ID, step.ID, session.ID, models.StepCompletionReasonReworkHold)
		effect := workflowEffectFromContext(withWorkflowPolicy(ctx, task, step.UpdatedAt))
		s.recordDeliveryWorkflowNoOp(ctx, task, effect, models.DeliveryWorkflowOutcomeNoAutomaticTransition)
	}
	s.setSessionWaitingForInput(ctx, task.ID, session.ID, session)
	return true
}

// recordReworkRefusal keeps the findings of a return that its own transaction
// refused and refreshes the task, so the hold and its reason are visible.
func (s *Service) recordReworkRefusal(ctx context.Context, refused models.ReworkReturn, moveErr error) {
	if !errors.Is(moveErr, wfmodels.ErrReworkLimitReached) {
		return
	}
	repo, ok := s.repo.(repository.ReworkHoldRepository)
	if !ok {
		return
	}
	if err := repo.HoldTaskForRework(ctx, refused); err != nil && !wfmodels.IsReworkRefusal(err) {
		s.logger.Error("failed to hold task after its rework limit",
			zap.String("task_id", refused.TaskID), zap.String("target_step_id", refused.TargetStepID), zap.Error(err))
		return
	}
	s.logger.Info("task waits for a person: rework limit reached",
		zap.String("task_id", refused.TaskID),
		zap.String("from_step_id", refused.FromStepID),
		zap.String("target_step_id", refused.TargetStepID))
	task, err := s.repo.GetTask(ctx, refused.TaskID)
	if err != nil {
		s.logger.Warn("failed to load held task for its update event", zap.String("task_id", refused.TaskID), zap.Error(err))
		return
	}
	s.publishTaskUpdated(ctx, task)
}

// reworkFindings is what a completion signal hands to the step it returns to.
func reworkFindings(signal *models.PendingStepCompletionSignal) string {
	if signal == nil {
		return ""
	}
	if signal.Handoff != "" {
		return signal.Handoff
	}
	return signal.Summary
}

// withQueuedMessageAuthor marks ctx when a person wrote the queued message, so a
// step move it causes counts as that person's decision. Move instructions are
// queued under the user's name but come from whoever moved the task.
func withQueuedMessageAuthor(ctx context.Context, msg *messagequeue.QueuedMessage) context.Context {
	if messagequeue.IsReservedQueuedBy(msg.QueuedBy) {
		return ctx
	}
	if instructions, _ := msg.Metadata[metaKeyWorkflowMoveInstructions].(bool); instructions {
		return ctx
	}
	return steptelemetry.WithPersonMessage(ctx)
}
