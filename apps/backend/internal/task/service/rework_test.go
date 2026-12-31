package service

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/kandev/kandev/internal/auth/authn"
	"github.com/kandev/kandev/internal/events"
	"github.com/kandev/kandev/internal/steptelemetry"
	"github.com/kandev/kandev/internal/task/models"
	wfmodels "github.com/kandev/kandev/internal/workflow/models"
	workflowmove "github.com/kandev/kandev/internal/workflow/move"
)

type reworkStepGetter struct {
	WorkflowStepGetter
	steps map[string]*wfmodels.WorkflowStep
}

func (g reworkStepGetter) GetStep(_ context.Context, id string) (*wfmodels.WorkflowStep, error) {
	if step := g.steps[id]; step != nil {
		return step, nil
	}
	return nil, wfmodels.ErrWorkflowStepNotFound
}

func (g reworkStepGetter) GetNextStepByPosition(context.Context, string, int) (*wfmodels.WorkflowStep, error) {
	return nil, nil
}

// @covers AC-TASKS-REWORK-LIMIT-001.4, AC-TASKS-REWORK-LIMIT-001.6, AC-TASKS-REWORK-LIMIT-002.3
func TestReworkHoldAndSendBack(t *testing.T) {
	svc, bus, repo := createTestService(t)
	setupStepStampTask(t, repo, "task", "build")
	_, err := repo.DB().Exec(`INSERT INTO workflow_steps (id, workflow_id, name, position, rework_limit)
		VALUES ('build', 'wf-stamp', 'Build', 0, 1), ('review', 'wf-stamp', 'Review', 1, 0)`)
	require.NoError(t, err)
	svc.SetWorkflowStepGetter(reworkStepGetter{steps: map[string]*wfmodels.WorkflowStep{
		"build": {ID: "build", WorkflowID: "wf-stamp", Name: "Build", ReworkLimit: 1, Events: wfmodels.StepEvents{
			OnEnter: []wfmodels.OnEnterAction{{Type: wfmodels.OnEnterAutoStartAgent}},
		}},
		"review": {ID: "review", WorkflowID: "wf-stamp", Name: "Review", Position: 1},
	}})
	agent := steptelemetry.WithAttribution(context.Background(), steptelemetry.Attribution{
		Trigger: steptelemetry.TriggerMCPMove, ActorKind: steptelemetry.ActorAgent, ActorID: "review-session",
	})
	person := authn.WithIdentity(context.Background(), authn.Identity{UserID: "user-1", Role: authn.RoleAdmin, Synthetic: true})
	move := func(ctx context.Context, stepID, findings string) error {
		opts := MoveTaskOptions{}
		if findings != "" {
			opts.EntryOptions = &workflowmove.EntryOptions{Instructions: findings}
		}
		_, err := svc.MoveTaskWithOptions(ctx, "task", "wf-stamp", stepID, 0, opts)
		return err
	}

	_, err = svc.GetReworkHold(person, "task")
	require.ErrorIs(t, err, ErrReworkHoldNotFound)
	require.NoError(t, move(agent, "review", ""))
	require.NoError(t, move(agent, "build", "first findings"))
	require.NoError(t, move(agent, "review", ""))
	bus.ClearEvents()
	require.ErrorIs(t, move(agent, "build", "second findings"), wfmodels.ErrReworkLimitReached)

	hold, err := svc.GetReworkHold(person, "task")
	require.NoError(t, err)
	require.Equal(t, "second findings", hold.Findings)
	require.Equal(t, "Build", hold.TargetStep)
	published := bus.GetPublishedEvents()
	require.Len(t, published, 1, "the board must learn about the hold once")
	require.Equal(t, events.TaskUpdated, published[0].Type)
	require.ErrorIs(t, move(agent, "build", "third"), wfmodels.ErrTaskOnReworkHold)

	result, err := svc.SendBackReworkHold(person, "task")
	require.NoError(t, err)
	require.Equal(t, "build", result.Task.WorkflowStepID)
	require.Equal(t, "second findings", result.EntryOptions.Instructions)
	_, err = svc.SendBackReworkHold(person, "task")
	require.ErrorIs(t, err, ErrReworkHoldNotFound)

	// The count starts again, so the agent has its one return back.
	require.NoError(t, move(agent, "review", ""))
	require.NoError(t, move(agent, "build", ""))
}

// @covers AC-TASKS-REWORK-LIMIT-002.3
func TestSendBackReworkHoldWithoutAgentOnTarget(t *testing.T) {
	svc, _, repo := createTestService(t)
	setupStepStampTask(t, repo, "task", "build")
	_, err := repo.DB().Exec(`INSERT INTO workflow_steps (id, workflow_id, name, position, rework_limit)
		VALUES ('build', 'wf-stamp', 'Build', 0, 1), ('review', 'wf-stamp', 'Review', 1, 0)`)
	require.NoError(t, err)
	svc.SetWorkflowStepGetter(reworkStepGetter{steps: map[string]*wfmodels.WorkflowStep{
		"build":  {ID: "build", WorkflowID: "wf-stamp", Name: "Build", ReworkLimit: 1},
		"review": {ID: "review", WorkflowID: "wf-stamp", Name: "Review", Position: 1},
	}})
	agent := steptelemetry.WithAttribution(context.Background(), steptelemetry.Attribution{
		Trigger: steptelemetry.TriggerPluginMove, ActorKind: steptelemetry.ActorIntegration,
	})
	for _, stepID := range []string{"review", "build", "review"} {
		_, err := svc.MoveTaskWithOptions(agent, "task", "wf-stamp", stepID, 0, MoveTaskOptions{})
		require.NoError(t, err)
	}
	require.ErrorIs(t, svc.RefuseReworkReturn(agent, models.ReworkReturn{
		TaskID: "task", FromStepID: "review", TargetStepID: "build", Findings: "  findings  ",
	}), wfmodels.ErrReworkLimitReached)
	person := authn.WithIdentity(context.Background(), authn.Identity{UserID: "user-1", Role: authn.RoleAdmin, Synthetic: true})
	result, err := svc.SendBackReworkHold(person, "task")
	require.NoError(t, err)
	require.Equal(t, "build", result.Task.WorkflowStepID)
	require.Nil(t, result.EntryOptions)
}
