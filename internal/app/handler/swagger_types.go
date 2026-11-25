package handler

import "github.com/one-compressive/web-backend-availability/internal/app/ds"

type componentListResponse struct {
	Data    []ds.ComponentListSerializer `json:"data"`
	Total   int64                        `json:"total"`
	Page    int                          `json:"page"`
	Limit   int                          `json:"limit"`
	QueryMS float64                      `json:"query_ms"`
}

type componentDetailResponse struct {
	Data ds.ComponentDetailSerializer `json:"data"`
}

type componentFeedResponse struct {
	Data ds.ComponentFeedSerializer `json:"data"`
}

type publishRequest struct {
	UptimePercent float64 `json:"uptime_percent"`
	SystemImpact  float64 `json:"system_impact"`
}

type likeRequest struct {
	Value int `json:"value"`
}

type deleteData struct {
	ID uint `json:"id"`
}

type deleteResponse struct {
	Data deleteData `json:"data"`
}

type likeData struct {
	ComponentID uint `json:"component_id"`
	Value       int  `json:"value"`
}

type likeResponse struct {
	Data likeData `json:"data"`
}
