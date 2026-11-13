package catalog

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateStorefrontCollection(c *gin.Context) {
	var req StorefrontCollectionRequest
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	value, err := h.svc.CreateStorefrontCollection(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, value)
}
func (h *Handler) GetStorefrontCollection(c *gin.Context) {
	value, err := h.svc.GetStorefrontCollection(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
func (h *Handler) ListStorefrontCollections(c *gin.Context) {
	values, err := h.svc.ListStorefrontCollections(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, values)
}
func (h *Handler) UpdateStorefrontCollection(c *gin.Context) {
	var req StorefrontCollectionRequest
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	value, err := h.svc.UpdateStorefrontCollection(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
func (h *Handler) ArchiveStorefrontCollection(c *gin.Context) {
	if err := h.svc.ArchiveStorefrontCollection(c.Request.Context(), c.Param("id")); err != nil {
		h.writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
func (h *Handler) ReplaceStorefrontCollectionProducts(c *gin.Context) {
	var req ReplaceStorefrontCollectionProductsRequest
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	value, err := h.svc.ReplaceStorefrontCollectionProducts(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
func (h *Handler) GetPublicStorefrontCollection(c *gin.Context) {
	value, err := h.svc.GetPublicStorefrontCollection(c.Request.Context(), c.Param("slug"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
func (h *Handler) ListHomepageSections(c *gin.Context) {
	values, err := h.svc.ListHomepageSections(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, values)
}
func (h *Handler) UpdateHomepageSection(c *gin.Context) {
	var req UpdateHomepageSectionRequest
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	value, err := h.svc.UpdateHomepageSection(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
func (h *Handler) ReorderHomepageSections(c *gin.Context) {
	var req ReorderHomepageSectionsRequest
	if c.ShouldBindJSON(&req) != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	values, err := h.svc.ReorderHomepageSections(c.Request.Context(), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, values)
}
func (h *Handler) GetPublicHomepage(c *gin.Context) {
	value, err := h.svc.GetPublicHomepage(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, value)
}
