package models

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	taskmodels "github.com/kandev/kandev/internal/task/models"
)

// @covers AC-TASKS-REWORK-LIMIT-002.4
func TestReworkLimitExportRoundTrip(t *testing.T) {
	workflow := &taskmodels.Workflow{ID: "flow", Name: "Board"}
	steps := []*WorkflowStep{
		{ID: "build", Name: "Build", ReworkLimit: 3, Events: StepEvents{OnEnter: []OnEnterAction{{
			Type: OnEnterSelectAgentProfile, Config: map[string]any{"rules": []AgentRule{{InitialAgentName: "codex", AgentProfileID: "p"}}},
		}}}},
		{ID: "review", Name: "Review", Position: 1},
	}
	profile := func(string) *AgentProfilePortable {
		return &AgentProfilePortable{AgentName: "claude", ProfileName: "Build"}
	}
	export, err := BuildWorkflowExportWithError([]*taskmodels.Workflow{workflow}, map[string][]*WorkflowStep{"flow": steps}, profile)
	require.NoError(t, err)
	require.Equal(t, ReworkLimitExportVersion, export.Version)

	encoded, err := json.Marshal(export)
	require.NoError(t, err)
	fromJSON := &WorkflowExport{}
	require.NoError(t, json.Unmarshal(encoded, fromJSON))
	encoded, err = yaml.Marshal(export)
	require.NoError(t, err)
	fromYAML := &WorkflowExport{}
	require.NoError(t, yaml.Unmarshal(encoded, fromYAML))
	for _, decoded := range []*WorkflowExport{fromJSON, fromYAML} {
		require.NoError(t, decoded.Validate())
		require.Equal(t, 3, decoded.Workflows[0].Steps[0].ReworkLimit)
		require.Zero(t, decoded.Workflows[0].Steps[1].ReworkLimit)
	}

	fromJSON.Version = AgentRulesExportVersion
	require.ErrorContains(t, fromJSON.Validate(), "rework_limit requires export version 6")
	fromYAML.Workflows[0].Steps[0].ReworkLimit = -1
	require.ErrorContains(t, fromYAML.Validate(), "rework_limit must be non-negative")
}

// @covers AC-TASKS-REWORK-LIMIT-001.1
func TestExportWithoutReworkLimitKeepsItsVersion(t *testing.T) {
	export, err := BuildWorkflowExportWithError(
		[]*taskmodels.Workflow{{ID: "flow", Name: "Board"}},
		map[string][]*WorkflowStep{"flow": {{ID: "build", Name: "Build"}}}, nil,
	)
	require.NoError(t, err)
	require.Equal(t, LegacyExportVersion, export.Version)
	encoded, err := json.Marshal(export)
	require.NoError(t, err)
	require.NotContains(t, string(encoded), "rework_limit")
}
