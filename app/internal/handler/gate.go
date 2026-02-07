package handler

import (
	"gate_ws/app/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// @Summary Send message
// @Tags Gate
// @Description Sending message
// @ID sendMessage
// @Accept json
// @Produce json
// @Param input body models.Msg true "Message"
// @Success 200 {object} map[string]string
// @Failure default {object} errorResponse
// @Security BasicAuth
// @Router /api/gate/sendMessage [post]
func (h *Handler) sendMessage(c *gin.Context) {

	const op = "handler.sendMessage"
	var msg models.Msg
	var err error
	if err = c.ShouldBindJSON(&msg); err != nil {
		newErrorResponse(c, http.StatusBadRequest, op+".ShouldBindJSON", err)
		return
	}

	if msg.Date.IsZero() {
		msg.Date = time.Now()
	}

	h.services.SendMessage(msg)

	c.JSON(http.StatusOK, gin.H{
		"result": "ok",
	})

}
