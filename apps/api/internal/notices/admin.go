package notices

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type AdminRepository interface {
	List(context.Context, string, int) ([]Notice, error)
	Retry(context.Context, string, time.Time) error
}

type SQLAdminRepository struct{ db *gorm.DB }

func NewAdminRepository(db *gorm.DB) AdminRepository { return &SQLAdminRepository{db: db} }

func (r *SQLAdminRepository) List(ctx context.Context, status string, limit int) ([]Notice, error) {
	if limit <= 0 || limit > 250 {
		limit = 100
	}
	query := r.db.WithContext(ctx).Order("created_at DESC,id DESC").Limit(limit)
	if status != "" {
		query = query.Where("status=?", status)
	}
	var rows []Notice
	return rows, query.Find(&rows).Error
}

func (r *SQLAdminRepository) Retry(ctx context.Context, id string, now time.Time) error {
	result := r.db.WithContext(ctx).Model(&Notice{}).Where("id=? AND status IN ('failed','dead')", id).Updates(map[string]any{"status": "pending", "next_attempt_at": now, "last_error": "", "updated_at": now})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

type AdminHandler struct{ repo AdminRepository }

func NewAdminHandler(repo AdminRepository) *AdminHandler { return &AdminHandler{repo: repo} }

func (h *AdminHandler) List(c *gin.Context) {
	rows, err := h.repo.List(c.Request.Context(), strings.TrimSpace(c.Query("status")), 100)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not list customer notices"})
		return
	}
	c.JSON(http.StatusOK, rows)
}

func (h *AdminHandler) Retry(c *gin.Context) {
	if err := h.repo.Retry(c.Request.Context(), c.Param("id"), time.Now().UTC()); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "retryable notice not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not retry customer notice"})
		return
	}
	c.Status(http.StatusNoContent)
}
