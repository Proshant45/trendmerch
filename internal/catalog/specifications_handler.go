package catalog

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) CreateProductSpecification(c *gin.Context) {
	var req ProductSpecificationInput
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	response, err := h.svc.CreateProductSpecification(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusCreated, response)
}

func (h *Handler) ListProductSpecifications(c *gin.Context) {
	response, err := h.svc.ListProductSpecifications(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) UpdateProductSpecification(c *gin.Context) {
	var req UpdateProductSpecificationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	response, err := h.svc.UpdateProductSpecification(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) ReorderProductSpecifications(c *gin.Context) {
	var req ReorderProductSpecificationsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	response, err := h.svc.ReorderProductSpecifications(c.Request.Context(), c.Param("id"), req)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) DeleteProductSpecification(c *gin.Context) {
	if err := h.svc.DeleteProductSpecification(c.Request.Context(), c.Param("id")); err != nil {
		h.writeError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
