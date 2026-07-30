package dashboard

import (
	"errors"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"trendmerch-api/internal/auth"
)

type Handler struct {
	service *Service
	now     func() time.Time
}

func NewHandler(db *gorm.DB) *Handler {
	return &Handler{service: NewService(db), now: time.Now}
}

func (h *Handler) Get(c *gin.Context) {
	userID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
		return
	}
	snapshotAt := h.now().UTC()
	resolvedRange, err := ResolveRange(
		c.DefaultQuery("range", Range30Days),
		c.Query("start"),
		c.Query("end"),
		snapshotAt,
	)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid dashboard range"})
		return
	}
	response, err := h.service.Snapshot(c.Request.Context(), userID, resolvedRange, snapshotAt)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "dashboard snapshot unavailable"})
		return
	}
	c.JSON(http.StatusOK, response)
}
