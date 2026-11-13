package inventory

import (
	"context"
	"strings"

	"gorm.io/gorm"
)

// ReadRepository owns the staff read models, including their cross-table joins.
type ReadRepository interface {
	Variants(context.Context, ReadFilter) (*Page[VariantRow], error)
	Movements(context.Context, ReadFilter) (*Page[MovementRow], error)
	Reservations(context.Context, ReadFilter) (*Page[ReservationRow], error)
	Reconciliation(context.Context) ([]ReconciliationRow, error)
}

type SQLReadRepository struct{ db *gorm.DB }

func NewReadRepository(db *gorm.DB) *SQLReadRepository { return &SQLReadRepository{db: db} }

func (s *SQLReadRepository) Reconciliation(ctx context.Context) ([]ReconciliationRow, error) {
	var rows []ReconciliationRow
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
	if err := s.db.WithContext(ctx).Raw(query).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *SQLReadRepository) Variants(ctx context.Context, filter ReadFilter) (*Page[VariantRow], error) {
	page, limit := filter.Page, filter.Limit
	base := s.db.WithContext(ctx).Table("product_variants v").
		Joins("JOIN products p ON p.id = v.product_id").
		Joins("LEFT JOIN inventory_balances b ON b.variant_id = v.id AND b.location_id = ?", DefaultLocationID)
	if filter.Search != "" {
		pattern := "%" + filter.Search + "%"
		base = base.Where("p.name ILIKE ? OR v.sku ILIKE ? OR EXISTS (SELECT 1 FROM variant_option_values vov JOIN product_option_values pov ON pov.id = vov.option_value_id WHERE vov.variant_id = v.id AND pov.label ILIKE ?)", pattern, pattern, pattern)
	}
	if filter.ProductID != "" {
		base = base.Where("v.product_id = ?", filter.ProductID)
	}
	if filter.Active == "true" {
		base = base.Where("v.active = true")
	} else if filter.Active == "false" {
		base = base.Where("v.active = false")
	}
	availableSQL := "GREATEST(COALESCE(b.on_hand_quantity,0)-COALESCE(b.reserved_quantity,0),0)"
	switch filter.Stock {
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
		return nil, err
	}
	var rows []VariantRow
	selectSQL := `v.id variant_id,v.product_id,p.name product_name,v.sku,
		COALESCE((SELECT string_agg(po.name || ': ' || pov.label, ' · ' ORDER BY po.sort_order, pov.sort_order)
		FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id
		JOIN product_options po ON po.id=pov.product_option_id WHERE vov.variant_id=v.id),'Default') combination,
		COALESCE(v.price_override,p.base_price) resolved_price,v.price_override,v.shipping_weight_grams,
		COALESCE(b.on_hand_quantity,0) on_hand_quantity,COALESCE(b.reserved_quantity,0) reserved_quantity,
		` + availableSQL + ` available_quantity,v.active variant_active,p.status product_status,
		EXISTS(SELECT 1 FROM inventory_movements im WHERE im.variant_id=v.id AND im.location_id='` + DefaultLocationID + `') has_movements`
	if err := base.Select(selectSQL).Order("p.name asc, v.sku asc").Offset((page - 1) * limit).Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return &Page[VariantRow]{Data: rows, Total: total, Page: page, Limit: limit}, nil
}

func (s *SQLReadRepository) Movements(ctx context.Context, filter ReadFilter) (*Page[MovementRow], error) {
	page, limit := filter.Page, filter.Limit
	where := make([]string, 0, 4)
	args := make([]any, 0, 4)
	if search := strings.TrimSpace(filter.Search); search != "" {
		where = append(where, "(product_name ILIKE ? OR sku ILIKE ? OR combination ILIKE ? OR COALESCE(note,'') ILIKE ? OR COALESCE(source_reference,'') ILIKE ?)")
		pattern := "%" + search + "%"
		args = append(args, pattern, pattern, pattern, pattern, pattern)
	}
	if reason := filter.Reason; reason != "" {
		where = append(where, "reason = ?")
		args = append(args, reason)
	}
	switch filter.Direction {
	case "in":
		where = append(where, "quantity_delta > 0")
	case "out":
		where = append(where, "quantity_delta < 0")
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
	if err := s.db.WithContext(ctx).Raw(ledger+" SELECT COUNT(*) FROM ledger"+filterSQL, args...).Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []MovementRow
	dataArgs := append(append([]any{}, args...), limit, (page-1)*limit)
	if err := s.db.WithContext(ctx).Raw(ledger+" SELECT * FROM ledger"+filterSQL+" ORDER BY created_at DESC,id DESC LIMIT ? OFFSET ?", dataArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return &Page[MovementRow]{Data: rows, Total: total, Page: page, Limit: limit}, nil
}

func (s *SQLReadRepository) Reservations(ctx context.Context, filter ReadFilter) (*Page[ReservationRow], error) {
	page, limit := filter.Page, filter.Limit
	base := s.db.WithContext(ctx).Table("stock_reservations r").
		Joins("JOIN order_items oi ON oi.id=r.order_item_id").
		Joins("JOIN orders o ON o.id=oi.order_id").
		Joins("JOIN product_variants v ON v.id=r.variant_id").
		Joins("JOIN products p ON p.id=v.product_id").
		Joins("JOIN inventory_locations l ON l.id=r.location_id")
	if search := strings.TrimSpace(filter.Search); search != "" {
		pattern := "%" + search + "%"
		base = base.Where("o.order_number ILIKE ? OR p.name ILIKE ? OR v.sku ILIKE ? OR EXISTS (SELECT 1 FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id WHERE vov.variant_id=v.id AND pov.label ILIKE ?)", pattern, pattern, pattern, pattern)
	}
	if state := filter.State; state != "" {
		base = base.Where("r.state = ?", state)
	}
	var total int64
	if err := base.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, err
	}
	selectSQL := `r.id,r.order_item_id,o.id order_id,o.order_number,r.variant_id,v.product_id,p.name product_name,COALESCE(v.sku,'') sku,
		COALESCE((SELECT string_agg(po.name || ': ' || pov.label, ' · ' ORDER BY po.sort_order,pov.sort_order)
		FROM variant_option_values vov JOIN product_option_values pov ON pov.id=vov.option_value_id
		JOIN product_options po ON po.id=pov.product_option_id WHERE vov.variant_id=v.id),'Default') combination,
		r.location_id,l.name location_name,r.quantity,r.state,r.created_at,r.released_at,r.consumed_at`
	var rows []ReservationRow
	if err := base.Select(selectSQL).Order("r.created_at DESC,r.id DESC").Offset((page - 1) * limit).Limit(limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	return &Page[ReservationRow]{Data: rows, Total: total, Page: page, Limit: limit}, nil
}
