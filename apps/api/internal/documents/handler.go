package documents

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"trendmerch-api/internal/auth"
)

type Handler struct{ service *Service }

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) ListPublicManualPaymentMethods(c *gin.Context) {
	methods, err := h.service.ListPublicManualPaymentMethods(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": methods})
}

func (h *Handler) ListAdminManualPaymentMethods(c *gin.Context) {
	methods, err := h.service.ListAdminManualPaymentMethods(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": methods})
}

func (h *Handler) UpdateManualPaymentMethods(c *gin.Context) {
	var input ManualPaymentMethodsInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	methods, err := h.service.UpdateManualPaymentMethods(c.Request.Context(), input)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": methods})
}

func (h *Handler) GetBusinessProfile(c *gin.Context) {
	profile, err := h.service.GetBusinessProfile(c.Request.Context())
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdateBusinessProfile(c *gin.Context) {
	var input BusinessProfileInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	profile, err := h.service.UpdateBusinessProfile(c.Request.Context(), input)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) ListAdminOrderDocuments(c *gin.Context) {
	documents, err := h.service.ListForOrder(c.Request.Context(), c.Param("id"))
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": documents})
}

func (h *Handler) ListCustomerOrderDocuments(c *gin.Context) {
	customerID, ok := auth.GetUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}
	documents, err := h.service.ListForCustomerOrder(c.Request.Context(), c.Param("id"), customerID)
	if err != nil {
		h.writeError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": documents})
}

func (h *Handler) GetAdminDocument(c *gin.Context)        { h.get(c, false, "json") }
func (h *Handler) GetAdminDocumentHTML(c *gin.Context)    { h.get(c, false, "html") }
func (h *Handler) GetAdminDocumentPDF(c *gin.Context)     { h.get(c, false, "pdf") }
func (h *Handler) GetCustomerDocument(c *gin.Context)     { h.get(c, true, "json") }
func (h *Handler) GetCustomerDocumentHTML(c *gin.Context) { h.get(c, true, "html") }
func (h *Handler) GetCustomerDocumentPDF(c *gin.Context)  { h.get(c, true, "pdf") }

func (h *Handler) get(c *gin.Context, customer bool, format string) {
	var document *Document
	var err error
	if customer {
		customerID, ok := auth.GetUserID(c)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		document, err = h.service.GetForCustomer(c.Request.Context(), c.Param("documentID"), customerID)
	} else {
		document, err = h.service.Get(c.Request.Context(), c.Param("documentID"))
	}
	if err != nil {
		h.writeError(c, err)
		return
	}
	switch format {
	case "html":
		body, renderErr := RenderHTML(document)
		if renderErr != nil {
			h.writeError(c, renderErr)
			return
		}
		c.Header("Content-Disposition", `inline; filename="`+document.DocumentNumber+`.html"`)
		c.Data(http.StatusOK, "text/html; charset=utf-8", body)
	case "pdf":
		body, renderErr := RenderPDF(document)
		if renderErr != nil {
			h.writeError(c, renderErr)
			return
		}
		c.Header("Content-Disposition", `attachment; filename="`+document.DocumentNumber+`.pdf"`)
		c.Data(http.StatusOK, "application/pdf", body)
	default:
		c.JSON(http.StatusOK, document)
	}
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, ErrDocumentNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
	case errors.Is(err, ErrBusinessProfileIncomplete), errors.Is(err, ErrInvalidDocumentAmount), errors.Is(err, ErrInvalidPaymentConfiguration):
		c.JSON(http.StatusUnprocessableEntity, gin.H{"error": err.Error()})
	case errors.Is(err, ErrDocumentConflict):
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}
