package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/kandev/kandev/internal/steptelemetry"
	"github.com/kandev/kandev/internal/task/models"
	wfmodels "github.com/kandev/kandev/internal/workflow/models"
)

// task_step_rework counts the automatic returns of a task to a step since a
// person last moved it. held_step_id names the step the task waits in after a
// return to workflow_step_id was refused; it is empty while the task is free.
const reworkSchemaDDL = `
	CREATE TABLE IF NOT EXISTS task_step_rework (
		task_id TEXT NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
		workflow_step_id TEXT NOT NULL,
		rounds INTEGER NOT NULL DEFAULT 0,
		held_step_id TEXT NOT NULL DEFAULT '',
		held_limit INTEGER NOT NULL DEFAULT 0,
		findings TEXT NOT NULL DEFAULT '',
		held_at TIMESTAMP,
		updated_at TIMESTAMP NOT NULL,
		PRIMARY KEY (task_id, workflow_step_id)
	);
`

func (r *Repository) initReworkSchema() error {
	if _, err := r.db.ExecContext(r.migrationContext(), reworkSchemaDDL); err != nil {
		return fmt.Errorf("init rework schema: %w", err)
	}
	return nil
}

// countsAsReworkRound reports whether a move that no person decided can use up a
// rework limit. Queue pulls only carry out an earlier decision, and attaching,
// transferring or restoring a task is not a return.
func countsAsReworkRound(ctx context.Context) bool {
	switch steptelemetry.FromContext(ctx).Trigger {
	case steptelemetry.TriggerTaskTransfer, steptelemetry.TriggerWIPPull, steptelemetry.TriggerUnarchiveRestore,
		steptelemetry.TriggerWorkflowAttached, steptelemetry.TriggerWorkflowDetached:
		return false
	default:
		return true
	}
}

// admitReworkMoveTx applies the rework limit to a step change in the move's own
// transaction. A person's move restarts every count of the task. Any other move
// fails while the task waits for a person, and otherwise counts when it returns
// the task to a limited step.
func (r *Repository) admitReworkMoveTx(ctx context.Context, tx stepTransitionTx, taskID, targetStepID string) error {
	if steptelemetry.MovedByPerson(ctx) {
		if _, err := tx.ExecContext(ctx, r.db.Rebind(`DELETE FROM task_step_rework WHERE task_id = ?`), taskID); err != nil {
			return fmt.Errorf("restart rework count: %w", err)
		}
		return nil
	}
	held, err := r.reworkHeldTx(ctx, tx, taskID)
	if err != nil {
		return err
	}
	if held {
		return wfmodels.ErrTaskOnReworkHold
	}
	if targetStepID == "" || !countsAsReworkRound(ctx) {
		return nil
	}
	return r.countReworkRoundTx(ctx, tx, taskID, targetStepID)
}

func (r *Repository) countReworkRoundTx(ctx context.Context, tx stepTransitionTx, taskID, targetStepID string) error {
	limit, err := r.stepReworkLimitTx(ctx, tx, targetStepID)
	if err != nil || limit <= 0 {
		return err
	}
	var visited bool
	if err := tx.QueryRowContext(ctx, r.db.Rebind(`
		SELECT EXISTS (SELECT 1 FROM task_step_transitions WHERE task_id = ? AND to_workflow_step_id = ?)
	`), taskID, targetStepID).Scan(&visited); err != nil {
		return fmt.Errorf("read earlier visits to rework step: %w", err)
	}
	if !visited {
		return nil
	}
	rounds, err := r.reworkRoundsTx(ctx, tx, taskID, targetStepID)
	if err != nil {
		return err
	}
	if rounds >= limit {
		return &wfmodels.ReworkLimitError{StepID: targetStepID, Limit: limit}
	}
	if _, err := tx.ExecContext(ctx, r.db.Rebind(`
		INSERT INTO task_step_rework (task_id, workflow_step_id, rounds, updated_at)
		VALUES (?, ?, 1, ?)
		ON CONFLICT (task_id, workflow_step_id)
		DO UPDATE SET rounds = task_step_rework.rounds + 1, updated_at = excluded.updated_at
	`), taskID, targetStepID, r.nowUTC()); err != nil {
		return fmt.Errorf("count rework round: %w", err)
	}
	return nil
}

func (r *Repository) stepReworkLimitTx(ctx context.Context, tx stepTransitionTx, stepID string) (int, error) {
	var limit int
	err := tx.QueryRowContext(ctx, r.db.Rebind(`SELECT rework_limit FROM workflow_steps WHERE id = ?`), stepID).Scan(&limit)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read rework limit: %w", err)
	}
	return limit, nil
}

func (r *Repository) reworkRoundsTx(ctx context.Context, tx stepTransitionTx, taskID, stepID string) (int, error) {
	var rounds int
	err := tx.QueryRowContext(ctx, r.db.Rebind(`
		SELECT rounds FROM task_step_rework WHERE task_id = ? AND workflow_step_id = ?
	`), taskID, stepID).Scan(&rounds)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read rework rounds: %w", err)
	}
	return rounds, nil
}

func (r *Repository) reworkHeldTx(ctx context.Context, tx stepTransitionTx, taskID string) (bool, error) {
	var held bool
	if err := tx.QueryRowContext(ctx, r.db.Rebind(`
		SELECT EXISTS (SELECT 1 FROM task_step_rework WHERE task_id = ? AND held_step_id <> '')
	`), taskID).Scan(&held); err != nil {
		return false, fmt.Errorf("read rework hold: %w", err)
	}
	return held, nil
}

// HoldTaskForRework refuses an automatic return that would exceed the target
// step's rework limit and keeps its findings on the hold. It returns nil when
// the return is still allowed or the task has left the source step, and
// ErrTaskOnReworkHold without changing the first hold when one exists.
func (r *Repository) HoldTaskForRework(ctx context.Context, refused models.ReworkReturn) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	_, stepID, found, err := r.readTaskStepInTx(ctx, tx, refused.TaskID)
	if err != nil || !found || stepID != refused.FromStepID {
		return err
	}
	held, err := r.reworkHeldTx(ctx, tx, refused.TaskID)
	if err != nil {
		return err
	}
	if held {
		return wfmodels.ErrTaskOnReworkHold
	}
	limit, err := r.stepReworkLimitTx(ctx, tx, refused.TargetStepID)
	if err != nil || limit <= 0 {
		return err
	}
	rounds, err := r.reworkRoundsTx(ctx, tx, refused.TaskID, refused.TargetStepID)
	if err != nil || rounds < limit {
		return err
	}
	now := r.nowUTC()
	if _, err := tx.ExecContext(ctx, r.db.Rebind(`
		UPDATE task_step_rework
		SET held_step_id = ?, held_limit = ?, findings = ?, held_at = ?, updated_at = ?
		WHERE task_id = ? AND workflow_step_id = ?
	`), refused.FromStepID, limit, refused.Findings, now, now, refused.TaskID, refused.TargetStepID); err != nil {
		return fmt.Errorf("hold task for rework: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return &wfmodels.ReworkLimitError{StepID: refused.TargetStepID, Limit: limit}
}

// GetReworkHold returns the task's current hold, or nil when it has none.
func (r *Repository) GetReworkHold(ctx context.Context, taskID string) (*models.ReworkHold, error) {
	hold := models.ReworkHold{TaskID: taskID}
	var workflowID, stepName sql.NullString
	err := r.ro.QueryRowContext(ctx, r.ro.Rebind(`
		SELECT h.held_step_id, h.workflow_step_id, h.rounds, h.held_limit, h.findings, h.held_at,
			s.workflow_id, s.name
		FROM task_step_rework h
		LEFT JOIN workflow_steps s ON s.id = h.workflow_step_id
		WHERE h.task_id = ? AND h.held_step_id <> ''
	`), taskID).Scan(&hold.FromStepID, &hold.TargetStepID, &hold.Rounds, &hold.Limit, &hold.Findings, &hold.HeldAt,
		&workflowID, &stepName)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read rework hold: %w", err)
	}
	hold.WorkflowID, hold.TargetStep = workflowID.String, stepName.String
	return &hold, nil
}
