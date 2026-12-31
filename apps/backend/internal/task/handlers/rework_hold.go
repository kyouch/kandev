package handlers

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/kandev/kandev/internal/task/dto"
	"github.com/kandev/kandev/internal/task/service"
)

func (h *TaskHandlers) httpGetReworkHold(c *gin.Context) {
	hold, err := h.service.GetReworkHold(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeReworkHoldError(c, err)
		return
	}
	c.JSON(http.StatusOK, hold)
}

func (h *TaskHandlers) httpSendBackReworkHold(c *gin.Context) {
	result, err := h.service.SendBackReworkHold(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeReworkHoldError(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MoveTaskResponse{
		Task:                  dto.FromTask(result.Task),
		WorkflowEntryIdentity: result.WorkflowEntryIdentity,
		MoveID:                result.MoveID,
		EntryOptions:          result.EntryOptions,
	})
}

func (h *TaskHandlers) writeReworkHoldError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrReworkHoldNotFound):
		c.JSON(http.StatusNotFound, gin.H{"code": "rework_hold_not_found"})
	case errors.Is(err, service.ErrStepApprovalChanged):
		c.JSON(http.StatusConflict, gin.H{"code": "rework_hold_changed"})
	case service.IsForbidden(err):
		c.JSON(http.StatusForbidden, gin.H{"code": "forbidden"})
	default:
		handleSelectedMoveError(c, h.logger, err)
	}
}
