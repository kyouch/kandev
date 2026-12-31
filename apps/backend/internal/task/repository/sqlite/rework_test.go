package sqlite

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/steptelemetry"
	"github.com/kandev/kandev/internal/task/models"
	wfmodels "github.com/kandev/kandev/internal/workflow/models"
	v1 "github.com/kandev/kandev/pkg/api/v1"
)

const (
	reworkBuild  = "rework-build"
	reworkReview = "rework-review"
	reworkTest   = "rework-test"
)

// @covers AC-TASKS-REWORK-LIMIT-001.1, AC-TASKS-REWORK-LIMIT-001.2, AC-TASKS-REWORK-LIMIT-001.3
// @covers AC-TASKS-REWORK-LIMIT-001.5, AC-TASKS-REWORK-LIMIT-001.6, AC-TASKS-REWORK-LIMIT-001.7
func TestReworkLimit(t *testing.T) {
	exerciseReworkLimit(t, newRepoForBuiltinWorkflowTests)
}

func TestPostgresReworkLimit(t *testing.T) {
	exerciseReworkLimit(t, openPostgresRepo)
}

func exerciseReworkLimit(t *testing.T, open func(*testing.T) *Repository) {
	agent := reworkActor(steptelemetry.TriggerMCPDeferredMove, steptelemetry.ActorAgent)
	engine := reworkActor(steptelemetry.TriggerEngineTransition, steptelemetry.ActorAgent)
	person := reworkActor(steptelemetry.TriggerManualMove, steptelemetry.ActorHuman)

	t.Run("returns from every step share one count and the first visit is free", func(t *testing.T) {
		repo, task := seedReworkTask(t, open(t), 2)
		moveRework(t, repo, engine, task, reworkReview)
		moveRework(t, repo, agent, task, reworkBuild)
		moveRework(t, repo, engine, task, reworkReview)
		moveRework(t, repo, engine, task, reworkTest)
		moveRework(t, repo, engine, task, reworkBuild)
		moveRework(t, repo, engine, task, reworkReview)

		before := reworkLedgerRows(t, repo, task)
		err := tryReworkMove(repo, agent, task, reworkBuild)
		var limit *wfmodels.ReworkLimitError
		require.ErrorAs(t, err, &limit)
		require.Equal(t, reworkBuild, limit.StepID)
		require.Equal(t, 2, limit.Limit)
		requireReworkStep(t, repo, task, reworkReview)
		require.Equal(t, before, reworkLedgerRows(t, repo, task))
	})

	t.Run("a step without a limit is never refused", func(t *testing.T) {
		repo, task := seedReworkTask(t, open(t), 0)
		for range 5 {
			moveRework(t, repo, engine, task, reworkReview)
			moveRework(t, repo, agent, task, reworkBuild)
		}
		var rows int
		require.NoError(t, repo.db.Get(&rows, repo.db.Rebind(`SELECT COUNT(*) FROM task_step_rework WHERE task_id = ?`), task))
		require.Zero(t, rows)
	})

	t.Run("a hold keeps the first findings and only a person ends it", func(t *testing.T) {
		repo, task := seedReworkTask(t, open(t), 1)
		moveRework(t, repo, engine, task, reworkReview)
		moveRework(t, repo, agent, task, reworkBuild)
		moveRework(t, repo, engine, task, reworkReview)

		refused := models.ReworkReturn{TaskID: task, FromStepID: reworkReview, TargetStepID: reworkBuild, Findings: "nil check missing"}
		require.ErrorIs(t, repo.HoldTaskForRework(t.Context(), refused), wfmodels.ErrReworkLimitReached)
		refused.Findings = "second try"
		require.ErrorIs(t, repo.HoldTaskForRework(t.Context(), refused), wfmodels.ErrTaskOnReworkHold)
		hold, err := repo.GetReworkHold(t.Context(), task)
		require.NoError(t, err)
		require.Equal(t, "nil check missing", hold.Findings)
		require.Equal(t, "Build", hold.TargetStep)
		require.Equal(t, reworkReview, hold.FromStepID)
		require.Equal(t, 1, hold.Limit)
		require.False(t, hold.HeldAt.IsZero())

		cancelled := reworkActor(steptelemetry.TriggerUserCancellation, steptelemetry.ActorHuman)
		plugin := reworkActor(steptelemetry.TriggerPluginMove, steptelemetry.ActorIntegration)
		for _, ctx := range []context.Context{agent, engine, cancelled, plugin} {
			require.ErrorIs(t, tryReworkMove(repo, ctx, task, reworkTest), wfmodels.ErrTaskOnReworkHold)
		}
		requireReworkStep(t, repo, task, reworkReview)

		moveRework(t, repo, person, task, reworkBuild)
		hold, err = repo.GetReworkHold(t.Context(), task)
		require.NoError(t, err)
		require.Nil(t, hold)
		moveRework(t, repo, engine, task, reworkReview)
		moveRework(t, repo, agent, task, reworkBuild)
	})

	t.Run("a person's message restarts the count although the engine moves the task", func(t *testing.T) {
		repo, task := seedReworkTask(t, open(t), 1)
		moveRework(t, repo, engine, task, reworkReview)
		moveRework(t, repo, agent, task, reworkBuild)
		moveRework(t, repo, engine, task, reworkReview)
		moveRework(t, repo, steptelemetry.WithPersonMessage(engine), task, reworkBuild)
		moveRework(t, repo, engine, task, reworkReview)
		moveRework(t, repo, agent, task, reworkBuild)
	})

	t.Run("nothing is held while the return is allowed or the task has moved on", func(t *testing.T) {
		repo, task := seedReworkTask(t, open(t), 1)
		moveRework(t, repo, engine, task, reworkReview)
		refused := models.ReworkReturn{TaskID: task, FromStepID: reworkReview, TargetStepID: reworkBuild}
		require.NoError(t, repo.HoldTaskForRework(t.Context(), refused))
		moveRework(t, repo, agent, task, reworkBuild)
		require.NoError(t, repo.HoldTaskForRework(t.Context(), refused))
		hold, err := repo.GetReworkHold(t.Context(), task)
		require.NoError(t, err)
		require.Nil(t, hold)
	})

	t.Run("a queue pull skips a held task without an error", func(t *testing.T) {
		repo, task := seedReworkTask(t, open(t), 1)
		moveRework(t, repo, engine, task, reworkReview)
		moveRework(t, repo, agent, task, reworkBuild)
		moveRework(t, repo, engine, task, reworkReview)
		require.ErrorIs(t, repo.HoldTaskForRework(t.Context(), models.ReworkReturn{
			TaskID: task, FromStepID: reworkReview, TargetStepID: reworkBuild,
		}), wfmodels.ErrReworkLimitReached)
		candidate, err := repo.GetTask(t.Context(), task)
		require.NoError(t, err)
		candidate.WorkflowStepID = reworkTest
		pull := reworkActor(steptelemetry.TriggerWIPPull, steptelemetry.ActorSystem)
		claimed, err := repo.PromoteQueuedTaskIfWorkflowStepHasCapacity(pull, candidate, reworkReview, reworkTest, 0)
		require.NoError(t, err)
		require.False(t, claimed)
		requireReworkStep(t, repo, task, reworkReview)
	})

	t.Run("a return that waits for a WIP slot counts once", func(t *testing.T) {
		repo, task := seedReworkTask(t, open(t), 2)
		moveRework(t, repo, engine, task, reworkReview)
		occupant := &models.Task{
			ID: "rework-occupant", WorkspaceID: "rework-ws", WorkflowID: "rework-wf", WorkflowStepID: reworkBuild,
			Title: "Occupant", State: v1.TaskStateInProgress, WIPAdmitted: true,
		}
		require.NoError(t, repo.CreateTask(t.Context(), occupant))
		returning, err := repo.GetTask(t.Context(), task)
		require.NoError(t, err)
		returning.WorkflowStepID = reworkBuild
		admitted, err := repo.UpdateTaskWithWorkflowStepAdmission(agent, returning, reworkReview, reworkBuild, 1)
		require.NoError(t, err)
		require.False(t, admitted)
		moveRework(t, repo, person, occupant.ID, "rework-done")

		queued, err := repo.GetTask(t.Context(), task)
		require.NoError(t, err)
		queued.WIPAdmitted, queued.QueuedForStepID, queued.QueuedAt = true, "", nil
		pull := reworkActor(steptelemetry.TriggerWIPPull, steptelemetry.ActorSystem)
		claimed, err := repo.PromoteQueuedTaskIfWorkflowStepHasCapacity(pull, queued, reworkBuild, reworkBuild, 1)
		require.NoError(t, err)
		require.True(t, claimed)
		var rounds int
		require.NoError(t, repo.db.Get(&rounds, repo.db.Rebind(`SELECT rounds FROM task_step_rework WHERE task_id = ?`), task))
		require.Equal(t, 1, rounds)
	})

	t.Run("schema replay keeps counts and holds", func(t *testing.T) {
		repo, task := seedReworkTask(t, open(t), 1)
		moveRework(t, repo, engine, task, reworkReview)
		moveRework(t, repo, agent, task, reworkBuild)
		moveRework(t, repo, engine, task, reworkReview)
		require.Error(t, repo.HoldTaskForRework(t.Context(), models.ReworkReturn{
			TaskID: task, FromStepID: reworkReview, TargetStepID: reworkBuild, Findings: "still broken",
		}))
		restarted, err := NewWithDB(repo.db, repo.ro, nil)
		require.NoError(t, err)
		hold, err := restarted.GetReworkHold(t.Context(), task)
		require.NoError(t, err)
		require.Equal(t, "still broken", hold.Findings)
		require.Equal(t, 1, hold.Rounds)
		require.ErrorIs(t, tryReworkMove(restarted, agent, task, reworkBuild), wfmodels.ErrTaskOnReworkHold)
	})
}

// @covers AC-TASKS-REWORK-LIMIT-001.1
func TestReworkSchemaUpgradesExistingDatabase(t *testing.T) {
	repo, task := seedReworkTask(t, newRepoForBuiltinWorkflowTests(t), 0)
	for _, statement := range []string{
		`DROP TABLE task_step_rework`,
		`ALTER TABLE workflow_steps DROP COLUMN rework_limit`,
	} {
		_, err := repo.db.Exec(statement)
		require.NoError(t, err)
	}
	upgraded, err := NewWithDB(repo.db, repo.ro, nil)
	require.NoError(t, err)
	var limits []int
	require.NoError(t, upgraded.db.Select(&limits, `SELECT DISTINCT rework_limit FROM workflow_steps`))
	require.Equal(t, []int{0}, limits)
	engine := reworkActor(steptelemetry.TriggerEngineTransition, steptelemetry.ActorAgent)
	for range 3 {
		moveRework(t, upgraded, engine, task, reworkReview)
		moveRework(t, upgraded, engine, task, reworkBuild)
	}
}

func reworkActor(trigger steptelemetry.Trigger, kind steptelemetry.ActorKind) context.Context {
	return steptelemetry.WithAttribution(context.Background(), steptelemetry.Attribution{Trigger: trigger, ActorKind: kind})
}

func seedReworkTask(t *testing.T, repo *Repository, buildLimit int) (*Repository, string) {
	t.Helper()
	ctx := t.Context()
	require.NoError(t, repo.CreateWorkspace(ctx, &models.Workspace{ID: "rework-ws", Name: "Rework"}))
	require.NoError(t, repo.CreateWorkflow(ctx, &models.Workflow{ID: "rework-wf", WorkspaceID: "rework-ws", Name: "Board"}))
	for position, step := range []struct {
		id, name string
		limit    int
	}{{reworkBuild, "Build", buildLimit}, {reworkReview, "Review", 0}, {reworkTest, "Test", 0}, {"rework-done", "Done", 0}} {
		_, err := repo.db.Exec(repo.db.Rebind(`
			INSERT INTO workflow_steps (id, workflow_id, name, position, rework_limit) VALUES (?, 'rework-wf', ?, ?, ?)
		`), step.id, step.name, position, step.limit)
		require.NoError(t, err)
	}
	task := &models.Task{
		ID: "rework-task", WorkspaceID: "rework-ws", WorkflowID: "rework-wf", WorkflowStepID: reworkBuild,
		Title: "Rework", State: v1.TaskStateInProgress, WIPAdmitted: true,
	}
	require.NoError(t, repo.CreateTask(ctx, task))
	return repo, task.ID
}

func tryReworkMove(repo *Repository, ctx context.Context, taskID, stepID string) error {
	task, err := repo.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	from := task.WorkflowStepID
	task.WorkflowStepID = stepID
	_, err = repo.UpdateTaskWithWorkflowStepAdmission(ctx, task, from, stepID, 0)
	return err
}

func moveRework(t *testing.T, repo *Repository, ctx context.Context, taskID, stepID string) {
	t.Helper()
	require.NoError(t, tryReworkMove(repo, ctx, taskID, stepID))
	requireReworkStep(t, repo, taskID, stepID)
}

func requireReworkStep(t *testing.T, repo *Repository, taskID, stepID string) {
	t.Helper()
	task, err := repo.GetTask(t.Context(), taskID)
	require.NoError(t, err)
	require.Equal(t, stepID, task.WorkflowStepID)
}

func reworkLedgerRows(t *testing.T, repo *Repository, taskID string) int {
	t.Helper()
	var rows int
	require.NoError(t, repo.db.Get(&rows, repo.db.Rebind(`SELECT COUNT(*) FROM task_step_transitions WHERE task_id = ?`), taskID))
	return rows
}
