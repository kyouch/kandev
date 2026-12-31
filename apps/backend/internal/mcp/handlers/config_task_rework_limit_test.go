package handlers

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/steptelemetry"
	workflowmodels "github.com/kandev/kandev/internal/workflow/models"
	ws "github.com/kandev/kandev/pkg/websocket"
)

// @covers AC-TASKS-REWORK-LIMIT-001.4
func TestDeferMoveTaskAnswersReworkLimitAtOnce(t *testing.T) {
	svc, repo, wfCtrl, wfRepo := newTestTaskServiceWithWorkflow(t)
	ctx := context.Background()
	seedRunningTask(t, repo, "ws-rework", "wf-rework", "task-rework", "sess-rework", "review-rework")
	now := time.Now().UTC()
	for position, step := range []workflowmodels.WorkflowStep{
		{ID: "build-rework", Name: "Build", ReworkLimit: 1, Events: workflowmodels.StepEvents{
			OnEnter: []workflowmodels.OnEnterAction{{Type: workflowmodels.OnEnterAutoStartAgent}},
		}},
		{ID: "review-rework", Name: "Review", AutoAdvanceRequiresSignal: true, Events: workflowmodels.StepEvents{
			OnTurnComplete: []workflowmodels.OnTurnCompleteAction{{Type: workflowmodels.OnTurnCompleteMoveToNext}},
		}},
	} {
		step.WorkflowID, step.Position, step.CreatedAt, step.UpdatedAt = "wf-rework", position, now, now
		require.NoError(t, wfRepo.CreateStep(ctx, &step))
	}
	agentCtx := steptelemetry.WithAttribution(ctx, steptelemetry.Attribution{
		Trigger: steptelemetry.TriggerEngineTransition, ActorKind: steptelemetry.ActorAgent,
	})
	for _, stepID := range []string{"build-rework", "review-rework", "build-rework", "review-rework"} {
		task, err := repo.GetTask(ctx, "task-rework")
		require.NoError(t, err)
		from := task.WorkflowStepID
		task.WorkflowStepID = stepID
		_, err = repo.UpdateTaskWithWorkflowStepAdmission(agentCtx, task, from, stepID, 0)
		require.NoError(t, err)
	}
	queue := &pendingMoveRecordingQueuer{}
	h := &Handlers{taskSvc: svc, taskRepo: repo, workflowCtrl: wfCtrl, messageQueue: queue, logger: testLogger(t).WithFields()}
	move := func(stepID string) ws.ErrorPayload {
		resp, err := h.handleMoveTask(ctx, makeWSMessage(t, ws.ActionMCPMoveTask, map[string]interface{}{
			"task_id": "task-rework", "workflow_id": "wf-rework", "workflow_step_id": stepID,
			"prompt": "the race is still there", "sender_session_id": "sess-rework",
		}))
		require.NoError(t, err)
		require.Equal(t, ws.MessageTypeError, resp.Type)
		var payload ws.ErrorPayload
		require.NoError(t, json.Unmarshal(resp.Payload, &payload))
		return payload
	}

	first := move("build-rework")
	require.Equal(t, ws.ErrorCodeConflict, first.Code)
	require.Contains(t, first.Message, "rework limit of 1 is reached")
	require.Contains(t, first.Message, "Do not signal step completion")
	require.Contains(t, move("build-rework").Message, "on hold")
	require.Empty(t, queue.pendingMoves)
	hold, err := repo.GetReworkHold(ctx, "task-rework")
	require.NoError(t, err)
	require.Equal(t, "the race is still there", hold.Findings)

	completion := newStepCompleteHandler(t, svc, repo, &mcpRecordingEventBus{})
	completion.workflowCtrl = wfCtrl
	answer := sendStepComplete(t, completion, "task-rework", "sess-rework", "review done", "")
	require.Equal(t, false, answer["advances"])
	require.Contains(t, answer["note"], "waits for a person")
	require.Equal(t, map[string]interface{}{"status": "blocked", "reason": "rework_hold"}, answer["outcome"])
}
