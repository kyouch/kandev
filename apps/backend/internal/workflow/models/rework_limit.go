package models

import (
	"errors"
	"fmt"
)

var (
	// ErrReworkLimitReached identifies an automatic return that would exceed the
	// target step's rework limit.
	ErrReworkLimitReached = errors.New("workflow step rework limit reached")
	// ErrTaskOnReworkHold identifies an automatic move of a task that waits for
	// a person after its rework limit was reached.
	ErrTaskOnReworkHold = errors.New("task waits for a person after its rework limit was reached")
)

// ReworkLimitError names the step and limit behind ErrReworkLimitReached.
type ReworkLimitError struct {
	StepID string
	Limit  int
}

func (e *ReworkLimitError) Error() string {
	return fmt.Sprintf("workflow step %s rework limit of %d reached", e.StepID, e.Limit)
}

func (e *ReworkLimitError) Unwrap() error {
	return ErrReworkLimitReached
}

// IsReworkRefusal reports whether err refused an automatic move because of a
// rework limit, either now or by an earlier hold.
func IsReworkRefusal(err error) bool {
	return errors.Is(err, ErrReworkLimitReached) || errors.Is(err, ErrTaskOnReworkHold)
}

// ValidateReworkLimit rejects a negative limit.
func ValidateReworkLimit(limit int) error {
	if limit < 0 {
		return errors.New("rework_limit must be non-negative")
	}
	return nil
}

func validatePortableReworkLimit(step StepPortable, version int) error {
	if step.ReworkLimit != 0 && version < ReworkLimitExportVersion {
		return fmt.Errorf("rework_limit requires export version %d", ReworkLimitExportVersion)
	}
	return ValidateReworkLimit(step.ReworkLimit)
}
