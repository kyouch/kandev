package steptelemetry

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"
)

// @covers AC-TASKS-REWORK-LIMIT-001.6
func TestMovedByPerson(t *testing.T) {
	for _, tc := range []struct {
		name    string
		trigger Trigger
		actor   ActorKind
		message bool
		want    bool
	}{
		{name: "board move", trigger: TriggerManualMove, actor: ActorHuman, want: true},
		{name: "bulk move", trigger: TriggerBulkMove, actor: ActorHuman, want: true},
		{name: "edit", trigger: TriggerTaskUpdate, actor: ActorHuman, want: true},
		{name: "transfer", trigger: TriggerTaskTransfer, actor: ActorHuman, want: true},
		{name: "message", trigger: TriggerEngineTransition, actor: ActorAgent, message: true, want: true},
		{name: "engine", trigger: TriggerEngineTransition, actor: ActorAgent},
		{name: "agent tool", trigger: TriggerMCPMove, actor: ActorAgent},
		{name: "stopped turn", trigger: TriggerUserCancellation, actor: ActorHuman},
		{name: "agent transfer", trigger: TriggerTaskTransfer, actor: ActorAgent},
		{name: "internal move", trigger: TriggerManualMove, actor: ActorSystem},
		{name: "undeclared"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := WithAttribution(context.Background(), Attribution{Trigger: tc.trigger, ActorKind: tc.actor})
			if tc.message {
				ctx = WithPersonMessage(ctx)
			}
			require.Equal(t, tc.want, MovedByPerson(ctx))
		})
	}
}
