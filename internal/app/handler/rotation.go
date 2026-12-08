package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/one-compressive/web-backend-availability/internal/app/ds"
)

const rotationToken = "ROTATE08"

func (h *Handler) requestRotation(ctx *gin.Context, component *ds.Component) bool {
	if ctx.Query("next") != "true" {
		return true
	}
	url := os.Getenv("ROTATION_SERVICE_URL")
	if url == "" {
		url = "http://127.0.0.1:3001"
	}
	body, _ := json.Marshal(gin.H{"component_id": component.ID, "angle_x": component.AngleX, "angle_y": component.AngleY})
	requestCtx, cancel := context.WithTimeout(ctx.Request.Context(), 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(requestCtx, http.MethodPost, strings.TrimRight(url, "/")+"/api/components/rotate", bytes.NewReader(body))
	if err == nil {
		req.Header.Set("Content-Type", "application/json")
		var response *http.Response
		response, err = http.DefaultClient.Do(req)
		if err == nil {
			defer response.Body.Close()
			if response.StatusCode == http.StatusOK {
				return true
			}
		}
	}
	h.errorHandler(ctx, http.StatusBadGateway, errors.New("сервис поворота модели не принял запрос"))
	return false
}

type rotationResult struct {
	Token  string   `json:"token"`
	AngleX *float64 `json:"angle_x"`
	AngleY *float64 `json:"angle_y"`
}

func validAngle(angle *float64) bool {
	return angle != nil && *angle >= 0 && *angle < 360
}

// UpdateComponentRotation godoc
// @Summary Записать углы модели компонента
// @Tags Услуги
// @Accept json
// @Param id path int true "Идентификатор компонента"
// @Param result body rotationResult true "Ключ сервиса и углы в градусах"
// @Success 204
// @Failure 400 {object} errorResponse
// @Failure 403 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Router /api/components/{id}/rotation [put]
func (h *Handler) UpdateComponentRotation(ctx *gin.Context) {
	id, err := parseID(ctx.Param("id"))
	var result rotationResult
	if err != nil || ctx.ShouldBindJSON(&result) != nil {
		h.errorHandler(ctx, http.StatusBadRequest, errors.New("ожидаются id компонента и JSON с углами"))
		return
	}
	if result.Token != rotationToken {
		h.errorHandler(ctx, http.StatusForbidden, errors.New("неверный ключ сервиса поворота"))
		return
	}
	if !validAngle(result.AngleX) || !validAngle(result.AngleY) {
		h.errorHandler(ctx, http.StatusBadRequest, errors.New("оба угла должны быть в диапазоне [0, 360)"))
		return
	}
	found, err := h.Repository.UpdateComponentAngles(id, *result.AngleX, *result.AngleY)
	if err != nil {
		h.errorHandler(ctx, http.StatusInternalServerError, errors.New("не удалось записать углы"))
		return
	}
	if !found {
		h.errorHandler(ctx, http.StatusNotFound, errors.New("компонент не найден"))
		return
	}
	ctx.Status(http.StatusNoContent)
}
