package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"gate_ws/app/internal/models"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// @Summary Authorization
// @Tags WS
// @Description Authorization device
// @ID authorization
// @Accept json
// @Produce json
// @Param input body models.Device true "Device"
// @Success 200 {object} models.AuthToken
// @Failure default {object} errorResponse
// @Security BasicAuth
// @Router /ws/auth [post]
func (h *Handler) authorization(c *gin.Context) {

	const op = "handler.authorization"
	var device models.Device
	var err error
	if err = c.ShouldBindJSON(&device); err != nil {
		newErrorResponse(c, http.StatusBadRequest, op+".ShouldBindJSON", err)
		return
	}

	if device.Date.IsZero() {
		device.Date = time.Now()
	}

	at, err := h.services.AuthToken(&device)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, op+".AuthToken", err)
		return
	}

	respBytes, _ := json.Marshal(at)
	c.Data(http.StatusOK, "application/json", respBytes)
}

// @Summary WebSocket connection
// @Tags WS
// @Description Establish WS connection with Bearer auth
// @ID wsConnection
// @Accept json
// @Produce json
// @Security BearerAuth
// @Failure 401 {object} errorResponse "Missing or invalid token"
// @Router /ws/conn [get]
func (h *Handler) connection(c *gin.Context) {

	const op = "handler.connection"

	v, ex := c.Get("deviceId")
	if !ex {
		newErrorResponse(c, http.StatusUnauthorized, op+"get.deviceId", errors.New("authorization header required"))
		return
	}

	id := fmt.Sprintf("%v", v)

	conn, err := h.upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, op+".upgrade", err)
		return
	}

	h.services.Connection(id, conn)
}

// @Summary Ping
// @Tags WS
// @Description Ping endpoint for WS
// @ID ping
// @Produce json
// @Success 200 {object} map[string]string
// @Failure default {object} errorResponse
// @Router /ws/ping [get]
func (h *Handler) ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"result": "pong",
	})
}
