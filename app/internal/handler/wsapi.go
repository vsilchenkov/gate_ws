package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type setCacheRequest struct {
	Key  string `json:"key" binding:"required"`
	Data string `json:"data" binding:"required"`
	// Cache expiration time in seconds
	Expire *int `json:"expire" binding:"omitempty,gt=0"`
}

type getCacheRequest struct {
	Key string `json:"key" binding:"required"`
}

type getCacheResponse struct {
	Data string `json:"data,omitempty"`
}

// @Summary Set cache, duration in seconds
// @Tags WS-API
// @Description Set value in cache
// @ID setCache
// @Accept json
// @Produce json
// @Param input body setCacheRequest true "Cache request"
// @Success 200 {object} map[string]string
// @Failure default {object} errorResponse
// @Security BearerAuth
// @Router /ws/api/setCache [post]
func (h *Handler) SetCache(c *gin.Context) {

	const op = "handler.setCache"
	var req setCacheRequest
	var err error
	if err = c.ShouldBindJSON(&req); err != nil {
		newErrorResponse(c, http.StatusBadRequest, op+".ShouldBindJSON", err)
		return
	}

	maxCacheExpire := h.config.WebSocket.API.Cache.Expiration

	var expire int
	if req.Expire == nil {
		expire = maxCacheExpire
	} else {
		expire = *req.Expire
		if expire >= maxCacheExpire {
			c.JSON(400, gin.H{"error": "expire must be less than " + strconv.Itoa(maxCacheExpire)})
			return
		}
	}

	err = h.services.SetCache(req.Key, req.Data, expire)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, op+".SetCache", err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"result": "ok",
	})

}

// @Summary Get cache
// @Tags WS-API
// @Description Get value from cache
// @ID getCache
// @Accept json
// @Produce json
// @Param input body getCacheRequest true "Cache request"
// @Success 200 {object} getCacheResponse
// @Failure default {object} errorResponse
// @Security BearerAuth
// @Router /ws/api/getCache [post]
func (h *Handler) GetCache(c *gin.Context) {
	const op = "handler.getCache"
	var req getCacheRequest
	var err error
	if err = c.ShouldBindJSON(&req); err != nil {
		newErrorResponse(c, http.StatusBadRequest, op+".ShouldBindJSON", err)
		return
	}

	data, found, err := h.services.GetCache(req.Key)
	if err != nil {
		newErrorResponse(c, http.StatusInternalServerError, op+".GetCache", err)
		return
	}

	if !found {
		newErrorResponse(c, http.StatusNotFound, op+".GetCache",
			errors.New(fmt.Errorf("key '%s' not found",
				req.Key).Error()))
		return
	}

	c.JSON(http.StatusOK, getCacheResponse{
		Data: data,
	})
}
