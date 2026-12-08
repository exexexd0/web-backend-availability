package handler

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/one-compressive/web-backend-availability/internal/app/ds"
)

func paginationParams(ctx *gin.Context) (int, int, error) {
	page, e1 := strconv.Atoi(ctx.DefaultQuery("page", "1"))
	limit, e2 := strconv.Atoi(ctx.DefaultQuery("limit", "20"))
	if e1 != nil || e2 != nil || page < 1 || page > 1000000 || limit < 1 || limit > 100 {
		return 0, 0, fmt.Errorf("page должен быть от 1 до 1000000, limit — от 1 до 100")
	}
	return page, limit, nil
}

type sessionFeedResponse struct {
	Data      ds.ComponentFeedSerializer `json:"data"`
	Position  int                        `json:"position"`
	Batch     int                        `json:"batch"`
	BatchSize int                        `json:"batch_size"`
	ExpiresIn int                        `json:"expires_in_seconds"`
}

// GetSessionFeed godoc
// @Summary Случайная лента сессии в Redis
// @Tags Услуги
// @Produce json
// @Param position query int false "Порядковый номер карточки"
// @Param next query bool false "Запустить отложенный поворот 3D-модели"
// @Success 200 {object} sessionFeedResponse
// @Failure 400 {object} errorResponse
// @Failure 404 {object} errorResponse
// @Failure 502 {object} errorResponse
// @Router /api/session-feed [get]
func (h *Handler) GetSessionFeed(ctx *gin.Context) {
	position, err := strconv.Atoi(ctx.DefaultQuery("position", "1"))
	if err != nil || position < 1 || position > 10000000 {
		h.errorHandler(ctx, http.StatusBadRequest, fmt.Errorf("некорректный номер карточки"))
		return
	}
	session, err := ctx.Cookie("availability_feed")
	if err != nil || len(session) != 32 {
		b := make([]byte, 16)
		if _, err = rand.Read(b); err != nil {
			h.errorHandler(ctx, 500, err)
			return
		}
		session = hex.EncodeToString(b)
		http.SetCookie(ctx.Writer, &http.Cookie{Name: "availability_feed", Value: session, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 86400, Secure: ctx.Request.TLS != nil})
	}
	if _, err = hex.DecodeString(session); err != nil {
		h.errorHandler(ctx, 400, fmt.Errorf("некорректная сессия"))
		return
	}
	userID := uint(0)
	if user := h.optionalUser(ctx); user != nil {
		userID = user.ID
	}
	// Session is kept across login; user ID scopes authenticated and guest feeds.
	session = fmt.Sprintf("%s.u%d", session, userID)
	for attempts := 0; attempts < 100; attempts++ {
		batch := (position - 1) / 100
		index := (position - 1) % 100
		ids, err := h.Redis.FeedBatch(ctx.Request.Context(), session, batch, func() ([]ds.Component, error) { return h.Repository.RandomPublishedComponents(100) })
		if err != nil {
			h.errorHandler(ctx, 500, fmt.Errorf("не удалось сформировать ленту"))
			return
		}
		if len(ids) == 0 {
			h.errorHandler(ctx, 404, fmt.Errorf("опубликованные услуги не найдены"))
			return
		}
		if index >= len(ids) {
			position = (batch+1)*100 + 1
			continue
		}
		item, err := h.Repository.GetPublishedWithCreator(ids[index].ID)
		if err != nil {
			h.errorHandler(ctx, 500, err)
			return
		}
		if item == nil {
			position++
			continue
		}
		likes, err := h.Repository.CountLikes(item.ID)
		if err != nil {
			h.errorHandler(ctx, 500, err)
			return
		}
		liked, err := h.Repository.UserLiked(userID, item.ID)
		if err != nil {
			h.errorHandler(ctx, 500, err)
			return
		}
		likedInt := 0
		if liked {
			likedInt = 1
		}
		if h.requestRotation(ctx, item) {
			ctx.JSON(200, sessionFeedResponse{
				Data: newFeed(*item, likes, likedInt), Position: position, Batch: batch + 1,
				BatchSize: len(ids), ExpiresIn: int((24 * time.Hour).Seconds()),
			})
		}
		return
	}
	h.errorHandler(ctx, 404, fmt.Errorf("доступные карточки не найдены"))
}
