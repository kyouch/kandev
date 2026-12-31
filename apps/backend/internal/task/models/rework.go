package models

import "time"

// ReworkHold is a task that waits for a person because its next automatic
// return would exceed the target step's rework limit.
type ReworkHold struct {
	TaskID       string    `json:"task_id"`
	WorkflowID   string    `json:"workflow_id"`
	FromStepID   string    `json:"from_step_id"`
	TargetStepID string    `json:"target_step_id"`
	TargetStep   string    `json:"target_step"`
	Rounds       int       `json:"rounds"`
	Limit        int       `json:"limit"`
	Findings     string    `json:"findings,omitempty"`
	HeldAt       time.Time `json:"held_at"`
}

// ReworkReturn is a refused automatic return, with the findings that were meant
// for the target step.
type ReworkReturn struct {
	TaskID       string
	FromStepID   string
	TargetStepID string
	Findings     string
}
