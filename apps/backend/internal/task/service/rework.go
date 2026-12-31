package service

import (
	"context"
	"errors"
	"strings"

	"go.uber.org/zap"

	"github.com/kandev/kandev/internal/authz"
	"github.com/kandev/kandev/internal/events"
	"github.com/kandev/kandev/internal/task/models"
	"github.com/kandev/kandev/internal/task/repository"
	wfmodels "github.com/kandev/kandev/internal/workflow/models"
	workflowmove "github.com/kandev/kandev/internal/workflow/move"
)

// ErrReworkHoldNotFound reports that the task does not wait for a person after
// a rework limit.
var ErrReworkHoldNotFound = errors.New("task has no rework hold")

// RefuseReworkReturn puts the task on hold when an automatic return would exceed
// the target step's rework limit. It returns nil when the move may go ahead.
func (s *Service) RefuseReworkReturn(ctx context.Context, refused models.ReworkReturn) error {
	repo, ok := s.tasks.(repository.ReworkHoldRepository)
	if !ok {
		return nil
	}
	refused.Findings = strings.TrimSpace(refused.Findings)
	err := repo.HoldTaskForRework(ctx, refused)
	if !errors.Is(err, wfmodels.ErrReworkLimitReached) {
		return err
	}
	s.logger.Info("task waits for a person: rework limit reached",
		zap.String("task_id", refused.TaskID),
		zap.String("from_step_id", refused.FromStepID),
		zap.String("target_step_id", refused.TargetStepID))
	task, loadErr := s.tasks.GetTask(ctx, refused.TaskID)
	if loadErr != nil {
		s.logger.Warn("failed to load held task for its update event",
			zap.String("task_id", refused.TaskID), zap.Error(loadErr))
		return err
	}
	s.publishTaskEvent(ctx, events.TaskUpdated, task, nil)
	return err
}

// holdRefusedReworkMove records the hold behind a move that its own transaction
// refused, so the findings of the refused return are kept.
func (s *Service) holdRefusedReworkMove(
	ctx context.Context, taskID, fromStepID, targetStepID string, options *workflowmove.EntryOptions, moveErr error,
) {
	if !errors.Is(moveErr, wfmodels.ErrReworkLimitReached) {
		return
	}
	refused := models.ReworkReturn{TaskID: taskID, FromStepID: fromStepID, TargetStepID: targetStepID}
	if options != nil {
		refused.Findings = options.Instructions
	}
	if err := s.RefuseReworkReturn(ctx, refused); err != nil && !wfmodels.IsReworkRefusal(err) {
		s.logger.Error("failed to hold task after its rework limit",
			zap.String("task_id", taskID), zap.String("target_step_id", targetStepID), zap.Error(err))
	}
}

// GetReworkHold returns why the task waits for a person after a rework limit.
func (s *Service) GetReworkHold(ctx context.Context, taskID string) (*models.ReworkHold, error) {
	if err := s.authorizeTaskScope(ctx, taskID, authz.ScopeWorkspaceRead); err != nil {
		return nil, err
	}
	repo, ok := s.tasks.(repository.ReworkHoldRepository)
	if !ok {
		return nil, ErrReworkHoldNotFound
	}
	hold, err := repo.GetReworkHold(ctx, taskID)
	if err != nil {
		return nil, err
	}
	if hold == nil {
		return nil, ErrReworkHoldNotFound
	}
	return hold, nil
}

// SendBackReworkHold carries out the refused return as a person's move. The
// target step receives the saved findings and its count starts again.
func (s *Service) SendBackReworkHold(ctx context.Context, taskID string) (*MoveTaskResult, error) {
	hold, err := s.GetReworkHold(ctx, taskID)
	if err != nil {
		return nil, err
	}
	opts := MoveTaskOptions{
		AllowActivePrimarySession: true,
		StepHistoryActor:          wfmodels.StepTransitionActorHuman,
		ExpectedStepID:            hold.FromStepID,
	}
	if hold.Findings != "" {
		opts.EntryOptions = &workflowmove.EntryOptions{Instructions: hold.Findings}
	}
	result, err := s.MoveTaskWithOptions(ctx, taskID, hold.WorkflowID, hold.TargetStepID, 0, opts)
	if errors.Is(err, workflowmove.ErrEntryTargetUnavailable) {
		// A step without an agent has no one to hand the findings to.
		opts.EntryOptions = nil
		return s.MoveTaskWithOptions(ctx, taskID, hold.WorkflowID, hold.TargetStepID, 0, opts)
	}
	return result, err
}
