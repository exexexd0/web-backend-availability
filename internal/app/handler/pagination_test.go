package handler

import (
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestPaginationParams(t *testing.T) {
	cases := []struct {
		query       string
		page, limit int
		invalid     bool
	}{
		{"", 1, 20, false},
		{"?page=3&limit=100", 3, 100, false},
		{"?page=0", 0, 0, true},
		{"?page=1000001", 0, 0, true},
		{"?page=bad", 0, 0, true},
		{"?limit=0", 0, 0, true},
		{"?limit=101", 0, 0, true},
	}
	for _, tc := range cases {
		t.Run(tc.query, func(t *testing.T) {
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest("GET", "/api/components"+tc.query, nil)
			page, limit, err := paginationParams(ctx)
			if (err != nil) != tc.invalid {
				t.Fatalf("error = %v, invalid = %v", err, tc.invalid)
			}
			if !tc.invalid && (page != tc.page || limit != tc.limit) {
				t.Fatalf("got page=%d limit=%d", page, limit)
			}
		})
	}
}

func TestSessionFeedRejectsInvalidPosition(t *testing.T) {
	for _, query := range []string{"?position=0", "?position=-1", "?position=10000001", "?position=bad"} {
		t.Run(query, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			ctx, _ := gin.CreateTestContext(recorder)
			ctx.Request = httptest.NewRequest("GET", "/api/session-feed"+query, nil)
			(&Handler{}).GetSessionFeed(ctx)
			if recorder.Code != 400 {
				t.Fatalf("got status %d, want 400", recorder.Code)
			}
		})
	}
}
