package server

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/inventory"
)

type inventoryVariantRow struct {
	VariantID           string `json:"variant_id"`
	ProductID           string `json:"product_id"`
	ProductName         string `json:"product_name"`
	SKU                 string `json:"sku"`
	Combination         string `json:"combination"`
	ResolvedPrice       int    `json:"resolved_price"`
	PriceOverride       *int   `json:"price_override"`
	ShippingWeightGrams *int   `json:"shipping_weight_grams"`
	OnHandQuantity      int    `json:"on_hand_quantity"`
	ReservedQuantity    int    `json:"reserved_quantity"`
	AvailableQuantity   int    `json:"available_quantity"`
	VariantActive       bool   `json:"variant_active"`
	ProductStatus       string `json:"product_status"`
	HasMovements        bool   `json:"has_movements"`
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

type inventoryMovementRow struct {
	ID                      string    `json:"id"`
	VariantID               string    `json:"variant_id"`
	ProductID               string    `json:"product_id"`
	ProductName             string    `json:"product_name"`
	SKU                     string    `json:"sku"`
	Combination             string    `json:"combination"`
	LocationID              string    `json:"location_id"`
	LocationName            string    `json:"location_name"`
	QuantityDelta           int       `json:"quantity_delta"`
	ResultingOnHandQuantity int       `json:"resulting_on_hand_quantity"`
	Reason                  string    `json:"reason"`
	Note                    *string   `json:"note,omitempty"`
	SourceType              *string   `json:"source_type,omitempty"`
	SourceID                *string   `json:"source_id,omitempty"`
	SourceReference         *string   `json:"source_reference,omitempty"`
	ActorType               string    `json:"actor_type"`
	ActorID                 *string   `json:"actor_id,omitempty"`
	ActorName               *string   `json:"actor_name,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
}

type inventoryReservationRow struct {
	ID           string     `json:"id"`
	OrderItemID  string     `json:"order_item_id"`
	OrderID      string     `json:"order_id"`
	OrderNumber  string     `json:"order_number"`
	VariantID    string     `json:"variant_id"`
	ProductID    string     `json:"product_id"`
	ProductName  string     `json:"product_name"`
	SKU          string     `json:"sku"`
	Combination  string     `json:"combination"`
	LocationID   string     `json:"location_id"`
	LocationName string     `json:"location_name"`
	Quantity     int        `json:"quantity"`
	State        string     `json:"state"`
	CreatedAt    time.Time  `json:"created_at"`
	ReleasedAt   *time.Time `json:"released_at,omitempty"`
	ConsumedAt   *time.Time `json:"consumed_at,omitempty"`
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
		COALESCE(v.price_override,p.base_price) resolved_price,v.price_override,v.shipping_weight_grams,
		COALESCE(b.on_hand_quantity,0) on_hand_quantity,COALESCE(b.reserved_quantity,0) reserved_quantity,
		` + availableSQL + ` available_quantity,v.active variant_active,p.status product_status,
		EXISTS(SELECT 1 FROM inventory_movements im WHERE im.variant_id=v.id AND im.location_id='` + inventory.DefaultLocationID + `') has_movements`
	if err := base.Select(selectSQL).Order("p.name asc, v.sku asc").Offset((page - 1) * limit).Limit(limit).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inventory overview failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "total": total, "page": page, "limit": limit})
}

func (s *Server) inventoryMovements(c *gin.Context) {
	page, limit := inventoryPage(c)
	where := make([]string, 0, 4)
	args := make([]any, 0, 4)
	if search := strings.TrimSpace(c.Query("search")); search != "" {
		where = append(where, "(product_name ILIKE ? OR sku ILIKE ? OR combination ILIKE ? OR COALESCE(note,'') ILIKE ? OR COALESCE(source_reference,'') ILIKE ?)")
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern, pattern, pattern, pattern)
	}
	if reason := c.Query("reason"); reason != "" {
		if !validMovementReason(reason) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid inventory movement reason"})
			return
		}
		where = append(where, "reason = ?")
		args = append(args, reason)
	}
	switch c.Query("direction") {
	case "in":
		where = append(where, "quantity_delta > 0")
	case "out":
		where = append(where, "quantity_delta < 0")
	case "":
	default:
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid inventory movement direction"})
		return
	}

	const ledger = `WITH ledger AS (
		SELECT m.id,m.variant_id,v.product_id,p.name product_name,COALESCE(v.sku,'') sku,
		COALESCE((SELECT string_agg(po.name || ': ' || pov.label, ' · ' ORDER BY po.sort_order,pov.sort_order)
		FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id
		JOIN product_options po ON po.id=pov.product_option_id WHERE vov.variant_id=v.id),'Default') combination,
		m.location_id,l.name location_name,m.quantity_delta,m.resulting_on_hand_quantity,
		m.reason,m.note,m.source_type,m.source_id,
		CASE WHEN m.source_type='stock_reservation' THEN source_order.order_number
			 WHEN m.source_type='return_item' THEN return_order.order_number END source_reference,
		m.actor_type,m.actor_id,COALESCE(actor_user.name,actor_customer.name,
			CASE m.actor_type WHEN 'system' THEN 'TrendMerch system' WHEN 'courier' THEN 'Courier' END) actor_name,m.created_at
		FROM inventory_movements m
		JOIN product_variants v ON v.id=m.variant_id JOIN products p ON p.id=v.product_id
		JOIN inventory_locations l ON l.id=m.location_id
		LEFT JOIN users actor_user ON m.actor_type='admin' AND actor_user.id=m.actor_id
		LEFT JOIN customers actor_customer ON m.actor_type='customer' AND actor_customer.id=m.actor_id
		LEFT JOIN stock_reservations source_reservation ON m.source_type='stock_reservation' AND source_reservation.id=m.source_id
		LEFT JOIN order_items source_item ON source_item.id=source_reservation.order_item_id
		LEFT JOIN orders source_order ON source_order.id=source_item.order_id
		LEFT JOIN return_items source_return_item ON m.source_type='return_item' AND source_return_item.id=m.source_id
		LEFT JOIN returns source_return ON source_return.id=source_return_item.return_id
		LEFT JOIN orders return_order ON return_order.id=source_return.order_id
	)`
	filterSQL := ""
	if len(where) > 0 {
		filterSQL = " WHERE " + strings.Join(where, " AND ")
	}
	var total int64
	if err := s.db.DB().WithContext(c.Request.Context()).Raw(ledger+" SELECT COUNT(*) FROM ledger"+filterSQL, args...).Scan(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inventory movements failed"})
		return
	}
	var rows []inventoryMovementRow
	dataArgs := append(append([]any{}, args...), limit, (page-1)*limit)
	if err := s.db.DB().WithContext(c.Request.Context()).Raw(ledger+" SELECT * FROM ledger"+filterSQL+" ORDER BY created_at DESC,id DESC LIMIT ? OFFSET ?", dataArgs...).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inventory movements failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "total": total, "page": page, "limit": limit})
}

func (s *Server) inventoryReservations(c *gin.Context) {
	page, limit := inventoryPage(c)
	base := s.db.DB().WithContext(c.Request.Context()).Table("stock_reservations r").
		Joins("JOIN order_items oi ON oi.id=r.order_item_id").
		Joins("JOIN orders o ON o.id=oi.order_id").
		Joins("JOIN product_variants v ON v.id=r.variant_id").
		Joins("JOIN products p ON p.id=v.product_id").
		Joins("JOIN inventory_locations l ON l.id=r.location_id")
	if search := strings.TrimSpace(c.Query("search")); search != "" {
		pattern := "%" + search + "%"
		base = base.Where("o.order_number ILIKE ? OR p.name ILIKE ? OR v.sku ILIKE ? OR EXISTS (SELECT 1 FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id WHERE vov.variant_id=v.id AND pov.label ILIKE ?)", pattern, pattern, pattern, pattern)
	}
	if state := c.Query("state"); state != "" {
		if state != inventory.ReservationActive && state != inventory.ReservationReleased && state != inventory.ReservationConsumed {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid stock reservation state"})
			return
		}
		base = base.Where("r.state = ?", state)
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inventory reservations failed"})
		return
	}
	selectSQL := `r.id,r.order_item_id,o.id order_id,o.order_number,r.variant_id,v.product_id,p.name product_name,COALESCE(v.sku,'') sku,
		COALESCE((SELECT string_agg(po.name || ': ' || pov.label, ' · ' ORDER BY po.sort_order,pov.sort_order)
		FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id
		JOIN product_options po ON po.id=pov.product_option_id WHERE vov.variant_id=v.id),'Default') combination,
		r.location_id,l.name location_name,r.quantity,r.state,r.created_at,r.released_at,r.consumed_at`
	var rows []inventoryReservationRow
	if err := base.Select(selectSQL).Order("r.created_at DESC,r.id DESC").Offset((page - 1) * limit).Limit(limit).Scan(&rows).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "inventory reservations failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": rows, "total": total, "page": page, "limit": limit})
}

func inventoryPage(c *gin.Context) (int, int) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 50
	}
	return page, limit
}

func validMovementReason(reason string) bool {
	switch reason {
	case inventory.MovementInitialStock,
		inventory.MovementRestock,
		inventory.MovementCorrectionIncrease,
		inventory.MovementCorrectionDecrease,
		inventory.MovementDispatch,
		inventory.MovementReturnToStock,
		inventory.MovementDamage,
		inventory.MovementLoss:
		return true
	default:
		return false
	}
}
