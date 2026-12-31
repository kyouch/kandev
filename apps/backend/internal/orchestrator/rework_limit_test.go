package orchestrator

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/orchestrator/messagequeue"
	"github.com/kandev/kandev/internal/steptelemetry"
	"github.com/kandev/kandev/internal/task/models"
	sqliterepo "github.com/kandev/kandev/internal/task/repository/sqlite"
	wfmodels "github.com/kandev/kandev/internal/workflow/models"
	workflowmove "github.com/kandev/kandev/internal/workflow/move"
	v1 "github.com/kandev/kandev/pkg/api/v1"
)

// useUpReworkLimit leaves the task in review with every return to build spent.
func useUpReworkLimit(t *testing.T, repo *sqliterepo.Repository, taskID, reviewID, buildID string) {
	t.Helper()
	for position, step := range []struct {
		id    string
		limit int
	}{{buildID, 1}, {reviewID, 0}} {
		_, err := repo.DB().ExecContext(t.Context(), `
			INSERT INTO workflow_steps (id, workflow_id, name, position, rework_limit) VALUES (?, 'wf1', ?, ?, ?)
		`, step.id, step.id, position, step.limit)
		require.NoError(t, err)
	}
	ctx := steptelemetry.WithAttribution(t.Context(), steptelemetry.Attribution{
		Trigger: steptelemetry.TriggerEngineTransition, ActorKind: steptelemetry.ActorAgent,
	})
	for _, stepID := range []string{buildID, reviewID, buildID, reviewID} {
		task, err := repo.GetTask(ctx, taskID)
		require.NoError(t, err)
		from := task.WorkflowStepID
		task.WorkflowStepID = stepID
		_, err = repo.UpdateTaskWithWorkflowStepAdmission(ctx, task, from, stepID, 0)
		require.NoError(t, err)
	}
}

// @covers AC-TASKS-REWORK-LIMIT-001.4, AC-TASKS-REWORK-LIMIT-001.5
func TestReworkRefusalSettlesTheTurn(t *testing.T) {
	for name, alreadyHeld := range map[string]bool{"return refused": false, "already held": true} {
		t.Run(name, func(t *testing.T) {
			fixture := newDeliveryWorkflowOutcomeFixture(t, "rework-limit", "review")
			useUpReworkLimit(t, fixture.repo, fixture.taskID, "review", "build")
			stepTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
			_, err := fixture.repo.DB().ExecContext(fixture.ctx, `UPDATE workflow_steps SET updated_at = ?`, stepTime)
			require.NoError(t, err)
			if alreadyHeld {
				require.ErrorIs(t, fixture.repo.HoldTaskForRework(fixture.ctx, models.ReworkReturn{
					TaskID: fixture.taskID, FromStepID: "review", TargetStepID: "build",
				}), wfmodels.ErrReworkLimitReached)
			}
			require.NoError(t, fixture.repo.SetSessionMetadataKey(fixture.ctx, fixture.session.ID, "plan_mode", true))
			fixture.session = mustGetSession(t, fixture.repo, fixture.session.ID)
			fixture.setStep(t, &wfmodels.WorkflowStep{ID: "build", WorkflowID: "wf1", ReworkLimit: 1, UpdatedAt: stepTime})
			fixture.setStep(t, &wfmodels.WorkflowStep{
				ID: "review", WorkflowID: "wf1", Position: 1, UpdatedAt: stepTime,
				Events: wfmodels.StepEvents{
					OnExit: []wfmodels.OnExitAction{{Type: wfmodels.OnExitDisablePlanMode}},
					OnTurnComplete: []wfmodels.OnTurnCompleteAction{{
						Type: wfmodels.OnTurnCompleteMoveToStep, Config: map[string]interface{}{"step_id": "build"},
					}},
				},
			})

			fixture.run(t, models.DeliveryWorkflowOutcomeNoAutomaticTransition, turnCompletionCauseAgentTurn)

			requireReworkHold(t, fixture.repo, fixture.taskID, "review")
			session := mustGetSession(t, fixture.repo, fixture.session.ID)
			require.Equal(t, models.TaskSessionStateWaitingForInput, session.State)
			require.Equal(t, true, session.Metadata["plan_mode"], "a task that stays must not run its exit actions")
		})
	}
}

func requireReworkHold(t *testing.T, repo *sqliterepo.Repository, taskID, stepID string) *models.ReworkHold {
	t.Helper()
	task, err := repo.GetTask(t.Context(), taskID)
	require.NoError(t, err)
	require.Equal(t, stepID, task.WorkflowStepID)
	hold, err := repo.GetReworkHold(t.Context(), taskID)
	require.NoError(t, err)
	require.NotNil(t, hold)
	require.Equal(t, stepID, hold.FromStepID)
	return hold
}

// @covers AC-TASKS-REWORK-LIMIT-001.4
func TestPendingMoveStopsAtReworkLimit(t *testing.T) {
	sc := buildPendingMoveScenario(t)
	useUpReworkLimit(t, sc.repo, "task-1", stepInReviewID, stepInProgressID)
	session, err := sc.repo.GetTaskSession(sc.ctx, sc.reviewSessionID)
	require.NoError(t, err)
	move := &messagequeue.PendingMove{
		SessionIncarnationID: session.QueueIncarnationID, TaskID: "task-1", WorkflowID: "wf1",
		WorkflowStepID: stepInProgressID, SenderSessionID: sc.reviewSessionID,
		EntryOptions: &workflowmove.EntryOptions{Instructions: "fibonacci(0) is still wrong"},
	}
	require.NoError(t, sc.svc.messageQueue.SetPendingMove(sc.ctx, sc.reviewSessionID, move))

	sc.svc.applyPendingMove(sc.ctx, "task-1", sc.reviewSessionID, session, move)

	hold := requireReworkHold(t, sc.repo, "task-1", stepInReviewID)
	require.Equal(t, "fibonacci(0) is still wrong", hold.Findings)
	_, pending := sc.svc.messageQueue.GetPendingMove(sc.ctx, sc.reviewSessionID)
	require.False(t, pending, "a refused move must not stay armed")
}

type reworkTurnFixture struct {
	repo    *sqliterepo.Repository
	service *Service
	task    *models.Task
	session *models.TaskSession
}

// newReworkTurnFixture is a review step whose turns end with a move to targetID
// and whose incoming messages move the task to build.
func newReworkTurnFixture(t *testing.T, targetID string, engine bool) reworkTurnFixture {
	t.Helper()
	repo := setupTestRepo(t)
	seedSession(t, repo, "task", "session", "review")
	useUpReworkLimit(t, repo, "task", "review", "build")
	getter := newMockStepGetter()
	getter.steps["build"] = &wfmodels.WorkflowStep{ID: "build", WorkflowID: "wf1", Name: "Build", ReworkLimit: 1}
	getter.steps["done"] = &wfmodels.WorkflowStep{ID: "done", WorkflowID: "wf1", Name: "Done", Position: 2}
	getter.steps["review"] = &wfmodels.WorkflowStep{
		ID: "review", WorkflowID: "wf1", Name: "Review", Position: 1,
		Events: wfmodels.StepEvents{
			OnTurnStart: []wfmodels.OnTurnStartAction{{
				Type: wfmodels.OnTurnStartMoveToStep, Config: map[string]interface{}{"step_id": "build"},
			}},
			OnTurnComplete: []wfmodels.OnTurnCompleteAction{{
				Type: wfmodels.OnTurnCompleteMoveToStep, Config: map[string]interface{}{"step_id": targetID},
			}},
		},
	}
	taskRepo := newMockTaskRepo()
	taskRepo.tasks["task"] = &v1.Task{ID: "task", State: v1.TaskStateInProgress}
	service := createTestService(repo, getter, taskRepo)
	if engine {
		service = createEngineServiceWithTaskRepo(t, repo, getter, taskRepo, &mockAgentManager{})
	}
	task, err := repo.GetTask(t.Context(), "task")
	require.NoError(t, err)
	return reworkTurnFixture{repo: repo, service: service, task: task, session: mustGetSession(t, repo, "session")}
}

func (f reworkTurnFixture) completeTurn(ctx context.Context, engine bool) bool {
	if engine {
		return f.service.processOnTurnCompleteViaEngine(ctx, "task", f.session)
	}
	return f.service.processOnTurnComplete(ctx, f.task, f.session)
}

// @covers AC-TASKS-REWORK-LIMIT-001.4, AC-TASKS-REWORK-LIMIT-001.5
func TestTurnEndRespectsReworkLimit(t *testing.T) {
	for name, engine := range map[string]bool{"legacy": false, "engine": true} {
		t.Run(name+" return over the limit is held", func(t *testing.T) {
			f := newReworkTurnFixture(t, "build", engine)
			require.False(t, f.completeTurn(t.Context(), engine))
			require.Equal(t, "build", requireReworkHold(t, f.repo, "task", "review").TargetStepID)
		})
		t.Run(name+" completion cannot leave a held step", func(t *testing.T) {
			f := newReworkTurnFixture(t, "done", engine)
			require.ErrorIs(t, f.repo.HoldTaskForRework(t.Context(), models.ReworkReturn{
				TaskID: "task", FromStepID: "review", TargetStepID: "build", Findings: "tests fail",
			}), wfmodels.ErrReworkLimitReached)
			require.False(t, f.completeTurn(t.Context(), engine))
			require.Equal(t, "tests fail", requireReworkHold(t, f.repo, "task", "review").Findings)
			require.Equal(t, models.TaskSessionStateWaitingForInput, mustGetSession(t, f.repo, "session").State)
		})
	}
}

// @covers AC-TASKS-REWORK-LIMIT-001.6
func TestOnlyAPersonsMessageMovesAHeldTask(t *testing.T) {
	f := newReworkTurnFixture(t, "done", true)
	require.Error(t, f.repo.HoldTaskForRework(t.Context(), models.ReworkReturn{
		TaskID: "task", FromStepID: "review", TargetStepID: "build",
	}))
	require.False(t, f.service.processOnTurnStartViaEngine(t.Context(), "task", f.session))
	requireReworkHold(t, f.repo, "task", "review")

	require.True(t, f.service.processOnTurnStartViaEngine(steptelemetry.WithPersonMessage(t.Context()), "task", f.session))
	task, err := f.repo.GetTask(t.Context(), "task")
	require.NoError(t, err)
	require.Equal(t, "build", task.WorkflowStepID)
	hold, err := f.repo.GetReworkHold(t.Context(), "task")
	require.NoError(t, err)
	require.Nil(t, hold)
}

// @covers AC-TASKS-REWORK-LIMIT-001.6
func TestWithQueuedMessageAuthor(t *testing.T) {
	for _, tc := range []struct {
		name string
		msg  messagequeue.QueuedMessage
		want bool
	}{
		{name: "user", msg: messagequeue.QueuedMessage{QueuedBy: messagequeue.QueuedByUser}, want: true},
		{name: "named user", msg: messagequeue.QueuedMessage{QueuedBy: "user-7"}, want: true},
		{name: "agent", msg: messagequeue.QueuedMessage{QueuedBy: messagequeue.QueuedByAgent}},
		{name: "workflow", msg: messagequeue.QueuedMessage{QueuedBy: messagequeue.QueuedByWorkflow}},
		{name: "move instructions", msg: messagequeue.QueuedMessage{
			QueuedBy: messagequeue.QueuedByUser, Metadata: map[string]interface{}{metaKeyWorkflowMoveInstructions: true},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, steptelemetry.MovedByPerson(withQueuedMessageAuthor(t.Context(), &tc.msg)))
		})
	}
}
