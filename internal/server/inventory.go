package server

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/inventory"
)

type inventoryVariantRow struct {
	VariantID         string `json:"variant_id"`
	ProductID         string `json:"product_id"`
	ProductName       string `json:"product_name"`
	SKU               string `json:"sku"`
	Combination       string `json:"combination"`
	ResolvedPrice     int    `json:"resolved_price"`
	PriceOverride     *int   `json:"price_override"`
	OnHandQuantity    int    `json:"on_hand_quantity"`
	ReservedQuantity  int    `json:"reserved_quantity"`
	AvailableQuantity int    `json:"available_quantity"`
	VariantActive     bool   `json:"variant_active"`
	ProductStatus     string `json:"product_status"`
	HasMovements      bool   `json:"has_movements"`
}

type inventoryAdjustmentRequest struct {
	VariantID     string `json:"variant_id" binding:"required"`
	QuantityDelta int    `json:"quantity_delta" binding:"required"`
	Reason        string `json:"reason" binding:"required"`
	Note          string `json:"note"`
}

type inventoryReconciliationRow struct {
	VariantID      string `json:"variant_id"`
	LocationID     string `json:"location_id"`
	ProductName    string `json:"product_name"`
	SKU            string `json:"sku"`
	Combination    string `json:"combination"`
	CachedOnHand   int    `json:"cached_on_hand"`
	MovementOnHand int    `json:"movement_on_hand"`
	CachedReserved int    `json:"cached_reserved"`
	ActiveReserved int    `json:"active_reserved"`
}

func (s *Server) adjustInventory(c *gin.Context) {
	var req inventoryAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}
	actorID, _ := auth.GetUserID(c)
	service := inventory.NewService(inventory.NewSQLStore(s.db.DB()))
	balance, err := service.ApplyMovement(c.Request.Context(), inventory.MovementCommand{VariantID: req.VariantID, LocationID: inventory.DefaultLocationID, QuantityDelta: req.QuantityDelta, Reason: req.Reason, Note: req.Note, IdempotencyKey: c.GetHeader("Idempotency-Key"), Actor: inventory.Actor{Type: "admin", ID: actorID}})
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, balance)
}

func (s *Server) inventoryReconciliation(c *gin.Context) {
	var rows []inventoryReconciliationRow
	query := `WITH keys AS (
		SELECT variant_id,location_id FROM inventory_balances
		UNION SELECT variant_id,location_id FROM inventory_movements
		UNION SELECT variant_id,location_id FROM stock_reservations WHERE state='active'
	)
		SELECT keys.variant_id,keys.location_id,p.name product_name,v.sku,
		COALESCE((SELECT string_agg(po.name || ': ' || pov.label, ' · ' ORDER BY po.sort_order, pov.sort_order)
		FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id
		JOIN product_options po ON po.id=pov.product_option_id WHERE vov.variant_id=v.id),'Default') combination,
		COALESCE(b.on_hand_quantity,0) cached_on_hand,
		COALESCE((SELECT SUM(m.quantity_delta) FROM inventory_movements m WHERE m.variant_id=keys.variant_id AND m.location_id=keys.location_id),0) movement_on_hand,
		COALESCE(b.reserved_quantity,0) cached_reserved,
		COALESCE((SELECT SUM(r.quantity) FROM stock_reservations r WHERE r.variant_id=keys.variant_id AND r.location_id=keys.location_id AND r.state='active'),0) active_reserved
		FROM keys LEFT JOIN inventory_balances b ON b.variant_id=keys.variant_id AND b.location_id=keys.location_id
		JOIN product_variants v ON v.id=keys.variant_id JOIN products p ON p.id=v.product_id`
	if err := s.db.DB().WithContext(c.Request.Context()).Raw(query).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "reconciliation failed"})
		return
	}
	discrepancies := make([]inventoryReconciliationRow, 0)
	for _, row := range rows {
		if row.CachedOnHand != row.MovementOnHand || row.CachedReserved != row.ActiveReserved {
			discrepancies = append(discrepancies, row)
		}
	}
	c.JSON(http.StatusOK, gin.H{"discrepancies": discrepancies})
}

func (s *Server) inventoryVariants(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	search := c.Query("search")
	stock := c.Query("stock")
	active := c.Query("active")
	productID := c.Query("product_id")

	base := s.db.DB().WithContext(c.Request.Context()).Table("product_variants v").
		Joins("JOIN products p ON p.id = v.product_id").
		Joins("LEFT JOIN inventory_balances b ON b.variant_id = v.id AND b.location_id = ?", inventory.DefaultLocationID)
	if search != "" {
		pattern := "%" + search + "%"
		base = base.Where("p.name ILIKE ? OR v.sku ILIKE ? OR EXISTS (SELECT 1 FROM variant_option_values vov JOIN product_option_values pov ON pov.id = vov.option_value_id WHERE vov.variant_id = v.id AND pov.label ILIKE ?)", pattern, pattern, pattern)
	}
	if productID != "" {
		base = base.Where("v.product_id = ?", productID)
	}
	if active == "true" {
		base = base.Where("v.active = true")
	} else if active == "false" {
		base = base.Where("v.active = false")
	}
	availableSQL := "GREATEST(COALESCE(b.on_hand_quantity,0)-COALESCE(b.reserved_quantity,0),0)"
	switch stock {
	case "out":
		base = base.Where(availableSQL + " = 0")
	case "low":
		base = base.Where(availableSQL + " BETWEEN 1 AND 5")
	case "available":
		base = base.Where(availableSQL + " > 0")
	case "shortage":
		base = base.Where("COALESCE(b.reserved_quantity,0) > COALESCE(b.on_hand_quantity,0)")
	}

	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inventory overview failed"})
		return
	}
	var rows []inventoryVariantRow
	selectSQL := `v.id variant_id,v.product_id,p.name product_name,v.sku,
		COALESCE((SELECT string_agg(po.name || ': ' || pov.label, ' · ' ORDER BY po.sort_order, pov.sort_order)
		FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id
		JOIN product_options po ON po.id=pov.product_option_id WHERE vov.variant_id=v.id),'Default') combination,
		COALESCE(v.price_override,p.base_price) resolved_price,v.price_override,
		COALESCE(b.on_hand_quantity,0) on_hand_quantity,COALESCE(b.reserved_quantity,0) reserved_quantity,
		` + availableSQL + ` available_quantity,v.active variant_active,p.status product_status,
		EXISTS(SELECT 1 FROM inventory_movements im WHERE im.variant_id=v.id AND im.location_id='` + inventory.DefaultLocationID + `') has_movements`
	if err := base.Select(selectSQL).Order("p.name asc, v.sku asc").Offset((page - 1) * limit).Limit(limit).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inventory overview failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "total": total, "page": page, "limit": limit})
}
