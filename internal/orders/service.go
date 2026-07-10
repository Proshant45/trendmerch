package orders

import (
	"context"
	"errors"
	"strings"
	"time"

	"trendmerch-api/internal/customer"
)

type Service interface {
	// Orders
	CreateOrder(ctx context.Context, req CreateOrderRequest) (*OrderResponse, error)
	GetOrder(ctx context.Context, id string) (*OrderResponse, error)
	GetOrderByNumber(ctx context.Context, number string) (*OrderResponse, error)
	ListOrders(ctx context.Context, filter OrderFilter) (*OrderListResponse, error)
	UpdateOrder(ctx context.Context, id string, req UpdateOrderRequest) (*OrderResponse, error)
	UpdateOrderStatus(ctx context.Context, id string, req UpdateOrderStatusRequest) (*OrderResponse, error)
	UpdateOrderPaymentStatus(ctx context.Context, id string, req UpdatePaymentStatusRequest) (*OrderResponse, error)
	CreateReadyStockCheckout(ctx context.Context, customerID string, req CreateReadyStockCheckoutRequest) (*ReadyStockCheckoutConfirmationResponse, error)
	ListOrdersByCustomer(ctx context.Context, customerID string, page, limit int) (*CustomerOrderListResponse, error)
}

type service struct {
	repo           Repository
	catalogReader  CatalogReader
	dropReader     DropReader
	customerReader CustomerReader
	transactions   TransactionRunner
}

func NewService(repo Repository, catalogReader CatalogReader, dropReader DropReader, customerReader CustomerReader, transactions TransactionRunner) Service {
	return &service{
		repo:           repo,
		catalogReader:  catalogReader,
		dropReader:     dropReader,
		customerReader: customerReader,
		transactions:   transactions,
	}
}

// --- Service Implementations ---

func (s *service) CreateOrder(ctx context.Context, req CreateOrderRequest) (*OrderResponse, error) {
	// 1. Use CustomerReader to find or create customer by phone
	custInfo, err := s.customerReader.GetOrCreateByPhone(ctx, req.CustomerPhoneRaw, req.CustomerName)
	if err != nil {
		return nil, err
	}

	// 2. Resolve Payment Plan
	switch req.PaymentPlan {
	case PaymentPlanCODOnly, PaymentPlanFullPrepaid, PaymentPlanAdvanceThenCOD, PaymentPlanAdvanceThenManual, PaymentPlanManualFull:
		// valid
	default:
		return nil, ErrInvalidPaymentPlan
	}

	deliveryZone := strings.ToLower(strings.TrimSpace(req.DeliveryZone))
	deliveryCharge, err := deliveryChargeForZone(deliveryZone)
	if err != nil {
		return nil, err
	}

	// 3. Validate Order Items
	if len(req.Items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	orderItems := make([]OrderItem, 0, len(req.Items))
	totalQty := 0

	// Track fulfillment type and drop ID consistency
	firstFulfillmentType := ""
	firstDropID := ""

	for _, itemReq := range req.Items {
		if itemReq.Quantity <= 0 {
			return nil, ErrInvalidPricing
		}

		// Fetch product and variant info from CatalogReader
		varInfo, err := s.catalogReader.GetVariant(ctx, itemReq.VariantID)
		if err != nil {
			return nil, err
		}
		if varInfo.ProductID != itemReq.ProductID {
			return nil, ErrProductNotFound
		}
		prodInfo, err := s.catalogReader.GetProduct(ctx, itemReq.ProductID)
		if err != nil {
			return nil, err
		}

		// Calculate unit price snapshot
		unitPrice := prodInfo.BasePrice
		if varInfo.PriceOverride != nil {
			unitPrice = *varInfo.PriceOverride
		}

		// Resolve fulfillment type
		fulfillmentType := "stock"
		var dropIDPtr *string
		if itemReq.DropID != "" {
			fulfillmentType = "preorder"
			dropIDPtr = &itemReq.DropID

			// Validate Drop campaign is active
			dropInfo, err := s.dropReader.GetDrop(ctx, itemReq.DropID)
			if err != nil {
				return nil, err
			}
			if dropInfo.Status == "closed" || dropInfo.Status == "archived" || dropInfo.Status == "cancelled" {
				return nil, ErrDropNotLive
			}
		}

		// Enforce single fulfillment type per order rule
		if firstFulfillmentType == "" {
			firstFulfillmentType = fulfillmentType
		} else if firstFulfillmentType != fulfillmentType {
			return nil, ErrMixedFulfillmentTypes
		}

		// Enforce preorder drop consistency rule
		if fulfillmentType == "preorder" {
			if firstDropID == "" {
				firstDropID = itemReq.DropID
			} else if firstDropID != itemReq.DropID {
				return nil, ErrMixedDrops
			}
		}

		qty := itemReq.Quantity
		totalQty += qty
		lineTotal := unitPrice * qty

		orderItems = append(orderItems, OrderItem{
			ProductID:            &itemReq.ProductID,
			VariantID:            &itemReq.VariantID,
			DropID:               dropIDPtr,
			ProductNameSnapshot:  prodInfo.Name,
			VariantLabelSnapshot: varInfo.ColorName + " / " + varInfo.Size,
			TshirtTypeSnapshot:   varInfo.TShirtType,
			SizeSnapshot:         varInfo.Size,
			ColorSnapshot:        varInfo.ColorName,
			UnitPrice:            unitPrice,
			Quantity:             qty,
			LineTotal:            lineTotal,
			FulfillmentType:      fulfillmentType,
		})
	}

	// Validate Drop Payment Rule
	if firstFulfillmentType == "preorder" && firstDropID != "" {
		dropInfo, err := s.dropReader.GetDrop(ctx, firstDropID)
		if err != nil {
			return nil, err
		}
		if err := validatePaymentPlanAgainstDropRule(req.PaymentPlan, dropInfo.PaymentRule); err != nil {
			return nil, err
		}
	}

	// 4. Calculate Subtotal, Total, and Advance
	subtotal := 0
	for _, item := range orderItems {
		subtotal += item.LineTotal
	}

	discount := req.Discount
	if discount < 0 {
		discount = 0
	}

	total := subtotal + deliveryCharge - discount
	if total < 0 {
		return nil, ErrInvalidPricing
	}

	// Calculate Advance Required
	advanceRequired := 0
	if req.PaymentPlan == PaymentPlanFullPrepaid || req.PaymentPlan == PaymentPlanManualFull {
		advanceRequired = total
	} else if req.PaymentPlan == PaymentPlanAdvanceThenCOD || req.PaymentPlan == PaymentPlanAdvanceThenManual {
		if firstFulfillmentType == "preorder" && firstDropID != "" {
			dropInfo, err := s.dropReader.GetDrop(ctx, firstDropID)
			if err == nil && dropInfo.AdvanceAmount != nil {
				advanceRequired = *dropInfo.AdvanceAmount * totalQty
			} else {
				// Preorder fallback if drop has no custom advance
				advanceRequired = 200 * totalQty
			}
		} else {
			// Ready stock flat advance default
			advanceRequired = 200
		}
	}

	if advanceRequired > total {
		advanceRequired = total
	}

	// 5. Generate order number
	orderNum, err := s.repo.NextOrderNumber(ctx)
	if err != nil {
		return nil, err
	}

	o := &Order{
		OrderNumber:             orderNum,
		CustomerID:              &custInfo.ID,
		CustomerName:            custInfo.Name,
		CustomerPhoneRaw:        custInfo.PhoneRaw,
		CustomerPhoneNormalized: custInfo.PhoneNormalized,
		CustomerEmail:           custInfo.Email,
		DeliveryAddress:         strings.TrimSpace(req.DeliveryAddress),
		District:                strings.TrimSpace(req.District),
		Area:                    strings.TrimSpace(req.Area),
		DeliveryZone:            deliveryZone,
		SourcePlatform:          strings.TrimSpace(req.SourcePlatform),
		SourceRef:               strings.TrimSpace(req.SourceRef),
		UtmSource:               strings.TrimSpace(req.UtmSource),
		UtmMedium:               strings.TrimSpace(req.UtmMedium),
		UtmCampaign:             strings.TrimSpace(req.UtmCampaign),
		OrderType:               req.OrderType,
		Subtotal:                subtotal,
		DeliveryCharge:          deliveryCharge,
		Discount:                discount,
		Total:                   total,
		AdvanceRequired:         advanceRequired,
		AmountDue:               total,
		PaymentPlan:             req.PaymentPlan,
		PrimaryPaymentMethod:    req.PrimaryPaymentMethod,
		RemainingPaymentMethod:  req.RemainingPaymentMethod,
		PaymentStatus:           PaymentStatusUnpaid,
		OrderStatus:             OrderStatusPendingConfirmation,
		DeliveryStatus:          DeliveryStatusNotReady,
		NotesCustomer:           strings.TrimSpace(req.NotesCustomer),
		NotesAdmin:              strings.TrimSpace(req.NotesAdmin),
		Items:                   orderItems,
	}

	// 6. Save Order to Database
	if err := s.repo.CreateOrder(ctx, o); err != nil {
		return nil, err
	}

	resp := ToOrderResponse(o)
	return &resp, nil
}

func (s *service) GetOrder(ctx context.Context, id string) (*OrderResponse, error) {
	o, err := s.repo.FindOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}
	resp := ToOrderResponse(o)
	return &resp, nil
}

func (s *service) GetOrderByNumber(ctx context.Context, number string) (*OrderResponse, error) {
	o, err := s.repo.FindOrderByNumber(ctx, number)
	if err != nil {
		return nil, err
	}
	resp := ToOrderResponse(o)
	return &resp, nil
}

func (s *service) ListOrders(ctx context.Context, filter OrderFilter) (*OrderListResponse, error) {
	total, orders, err := s.repo.ListOrders(ctx, filter)
	if err != nil {
		return nil, err
	}

	resps := make([]OrderResponse, len(orders))
	for i := range orders {
		resps[i] = ToOrderResponse(&orders[i])
	}

	return &OrderListResponse{
		Total: total,
		Page:  filter.Page,
		Limit: filter.Limit,
		Data:  resps,
	}, nil
}

func (s *service) UpdateOrder(ctx context.Context, id string, req UpdateOrderRequest) (*OrderResponse, error) {
	o, err := s.repo.FindOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if o.OrderStatus != OrderStatusPendingConfirmation {
		return nil, ErrOrderNotModifiable
	}

	if req.CustomerPhoneRaw != nil {
		normalized, err := customer.NormalizePhone(*req.CustomerPhoneRaw)
		if err != nil {
			return nil, err
		}
		o.CustomerPhoneRaw = *req.CustomerPhoneRaw
		o.CustomerPhoneNormalized = normalized
	}

	if req.CustomerName != nil {
		o.CustomerName = *req.CustomerName
	}
	if req.CustomerEmail != nil {
		o.CustomerEmail = *req.CustomerEmail
	}
	if req.DeliveryAddress != nil {
		o.DeliveryAddress = *req.DeliveryAddress
	}
	if req.District != nil {
		o.District = *req.District
	}
	if req.Area != nil {
		o.Area = *req.Area
	}
	if req.DeliveryZone != nil {
		deliveryZone := strings.ToLower(strings.TrimSpace(*req.DeliveryZone))
		deliveryCharge, err := deliveryChargeForZone(deliveryZone)
		if err != nil {
			return nil, err
		}
		o.DeliveryZone = deliveryZone
		o.DeliveryCharge = deliveryCharge
	}

	if req.PrimaryPaymentMethod != nil {
		o.PrimaryPaymentMethod = *req.PrimaryPaymentMethod
	}
	if req.RemainingPaymentMethod != nil {
		o.RemainingPaymentMethod = *req.RemainingPaymentMethod
	}
	if req.NotesCustomer != nil {
		o.NotesCustomer = *req.NotesCustomer
	}
	if req.NotesAdmin != nil {
		o.NotesAdmin = *req.NotesAdmin
	}

	// Pricing updates
	if req.Discount != nil {
		o.Discount = *req.Discount
	}
	if req.PaymentPlan != nil {
		o.PaymentPlan = *req.PaymentPlan
	}

	// Validate drop payment rule if preorder
	var firstDropID string
	var isPreorder bool
	for _, item := range o.Items {
		if item.FulfillmentType == "preorder" && item.DropID != nil {
			isPreorder = true
			firstDropID = *item.DropID
			break
		}
	}
	if isPreorder && firstDropID != "" {
		dropInfo, err := s.dropReader.GetDrop(ctx, firstDropID)
		if err != nil {
			return nil, err
		}
		if err := validatePaymentPlanAgainstDropRule(o.PaymentPlan, dropInfo.PaymentRule); err != nil {
			return nil, err
		}
	}

	// Recalculate totals
	total := o.Subtotal + o.DeliveryCharge - o.Discount
	if total < 0 {
		return nil, ErrInvalidPricing
	}
	o.Total = total

	// Recalculate Advance Required
	advanceRequired := 0
	if o.PaymentPlan == PaymentPlanFullPrepaid || o.PaymentPlan == PaymentPlanManualFull {
		advanceRequired = total
	} else if o.PaymentPlan == PaymentPlanAdvanceThenCOD || o.PaymentPlan == PaymentPlanAdvanceThenManual {
		totalQty := 0
		firstDropID := ""
		isPreorder := false
		for _, item := range o.Items {
			totalQty += item.Quantity
			if item.FulfillmentType == "preorder" && item.DropID != nil {
				isPreorder = true
				firstDropID = *item.DropID
			}
		}

		if isPreorder && firstDropID != "" {
			dropInfo, err := s.dropReader.GetDrop(ctx, firstDropID)
			if err == nil && dropInfo.AdvanceAmount != nil {
				advanceRequired = *dropInfo.AdvanceAmount * totalQty
			} else {
				advanceRequired = 200 * totalQty
			}
		} else {
			advanceRequired = 200
		}
	}
	if advanceRequired > total {
		advanceRequired = total
	}
	o.AdvanceRequired = advanceRequired
	o.AmountDue = total

	if err := s.repo.UpdateOrder(ctx, o); err != nil {
		return nil, err
	}

	resp := ToOrderResponse(o)
	return &resp, nil
}

func (s *service) UpdateOrderStatus(ctx context.Context, id string, req UpdateOrderStatusRequest) (*OrderResponse, error) {
	var response *OrderResponse
	err := s.transactions.Run(ctx, func(repo Repository, catalogReader CatalogReader) error {
		var err error
		response, err = updateOrderStatus(ctx, repo, catalogReader, id, req)
		return err
	})
	return response, err
}

func updateOrderStatus(ctx context.Context, repo Repository, catalogReader CatalogReader, id string, req UpdateOrderStatusRequest) (*OrderResponse, error) {
	o, err := repo.FindOrderByIDForUpdate(ctx, id)
	if err != nil {
		return nil, err
	}

	newStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if newStatus == "" {
		return nil, ErrInvalidOrderStatus
	}

	if !CanTransitionOrder(o.OrderStatus, newStatus) {
		return nil, ErrInvalidOrderTransition
	}

	oldStatus := o.OrderStatus

	// Trigger stock reservation when transitioning from pending_confirmation to confirmed
	if oldStatus == OrderStatusPendingConfirmation && newStatus == OrderStatusConfirmed {
		type reservedItem struct {
			variantID string
			quantity  int
		}
		var reserved []reservedItem
		var reserveErr error

		for _, item := range o.Items {
			if item.FulfillmentType == "stock" && item.VariantID != nil {
				if err := catalogReader.ReserveStock(ctx, *item.VariantID, item.Quantity); err != nil {
					reserveErr = err
					break
				}
				reserved = append(reserved, reservedItem{
					variantID: *item.VariantID,
					quantity:  item.Quantity,
				})
			}
		}

		if reserveErr != nil {
			// Rollback successful stock reservations
			for _, r := range reserved {
				_ = catalogReader.ReleaseStock(ctx, r.variantID, r.quantity)
			}
			return nil, reserveErr
		}
	}

	// Trigger stock release when order is cancelled from a confirmed/processing state
	if oldStatus != OrderStatusPendingConfirmation && newStatus == OrderStatusCancelled {
		for _, item := range o.Items {
			if item.FulfillmentType == "stock" && item.VariantID != nil {
				if err := catalogReader.ReleaseStock(ctx, *item.VariantID, item.Quantity); err != nil {
					return nil, err
				}
			}
		}
	}

	if newStatus == OrderStatusShipped {
		for _, item := range o.Items {
			if item.FulfillmentType == "stock" && item.VariantID != nil {
				if err := catalogReader.ConsumeReservedStock(ctx, *item.VariantID, item.Quantity); err != nil {
					return nil, err
				}
			}
		}
	}

	o.OrderStatus = newStatus

	now := time.Now()
	if newStatus == OrderStatusConfirmed {
		o.ConfirmedAt = &now
		o.DeliveryStatus = DeliveryStatusReadyForShipment
		if o.OrderType == OrderTypeReadyStock && o.PaymentPlan == PaymentPlanCODOnly {
			o.PaymentStatus = PaymentStatusCODPending
		}
	} else if newStatus == OrderStatusCancelled {
		o.CancelledAt = &now
	} else if newStatus == OrderStatusCompleted {
		o.CompletedAt = &now
	}

	if err := repo.UpdateOrder(ctx, o); err != nil {
		return nil, err
	}

	resp := ToOrderResponse(o)
	return &resp, nil
}

func (s *service) UpdateOrderPaymentStatus(ctx context.Context, id string, req UpdatePaymentStatusRequest) (*OrderResponse, error) {
	o, err := s.repo.FindOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}

	newStatus := strings.ToLower(strings.TrimSpace(req.Status))
	if !CanTransitionPayment(o.PaymentStatus, newStatus) {
		return nil, ErrInvalidPaymentTransition
	}

	o.PaymentStatus = newStatus

	// Recalculate amount due based on verification rules
	if newStatus == PaymentStatusPaid || newStatus == PaymentStatusCODReceived {
		o.AmountDue = 0
	} else if newStatus == PaymentStatusAdvancePaid {
		due := o.Total - o.AdvanceRequired
		if due < 0 {
			due = 0
		}
		o.AmountDue = due
	}

	if err := s.repo.UpdateOrder(ctx, o); err != nil {
		return nil, err
	}

	resp := ToOrderResponse(o)
	return &resp, nil
}

func (s *service) CreateReadyStockCheckout(ctx context.Context, customerID string, req CreateReadyStockCheckoutRequest) (*ReadyStockCheckoutConfirmationResponse, error) {
	if strings.TrimSpace(req.District) == "" {
		return nil, ErrInvalidDeliveryZone
	}

	// Get customer data from customer module
	custInfo, err := s.customerReader.GetCustomer(ctx, customerID)
	if err != nil {
		return nil, err
	}

	items := make([]CreateOrderItemRequest, 0, len(req.Items))
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, ErrInvalidPricing
		}
		variant, err := s.catalogReader.GetVariant(ctx, item.VariantID)
		if err != nil {
			return nil, err
		}
		if !variant.Active || variant.AvailableStock < item.Quantity {
			return nil, ErrInsufficientStock
		}
		product, err := s.catalogReader.GetProduct(ctx, variant.ProductID)
		if err != nil {
			return nil, err
		}
		if product.Status != "active" {
			return nil, ErrProductNotFound
		}
		items = append(items, CreateOrderItemRequest{
			ProductID: variant.ProductID,
			VariantID: variant.ID,
			Quantity:  item.Quantity,
		})
	}

	orderResp, err := s.CreateOrder(ctx, CreateOrderRequest{
		CustomerName:         custInfo.Name,
		CustomerPhoneRaw:     custInfo.PhoneRaw,
		CustomerEmail:        custInfo.Email,
		DeliveryAddress:      req.DeliveryAddress,
		District:             req.District,
		Area:                 req.Area,
		DeliveryZone:         req.DeliveryZone,
		SourcePlatform:       req.SourcePlatform,
		SourceRef:            req.SourceRef,
		UtmSource:            req.UtmSource,
		UtmMedium:            req.UtmMedium,
		UtmCampaign:          req.UtmCampaign,
		OrderType:            OrderTypeReadyStock,
		PaymentPlan:          PaymentPlanCODOnly,
		PrimaryPaymentMethod: PaymentMethodCOD,
		NotesCustomer:        req.NotesCustomer,
		Items:                items,
	})
	if err != nil {
		return nil, err
	}

	order, err := s.repo.FindOrderByID(ctx, orderResp.ID)
	if err != nil {
		return nil, err
	}
	resp := ToReadyStockCheckoutConfirmationResponse(order)
	return &resp, nil
}

func (s *service) ListOrdersByCustomer(ctx context.Context, customerID string, page, limit int) (*CustomerOrderListResponse, error) {
	filter := OrderFilter{
		CustomerID: customerID,
		Page:       page,
		Limit:      limit,
	}
	total, customerOrders, err := s.repo.ListOrders(ctx, filter)
	if err != nil {
		return nil, err
	}
	responses := make([]CustomerOrderSummaryResponse, len(customerOrders))
	for i := range customerOrders {
		responses[i] = ToCustomerOrderSummaryResponse(&customerOrders[i])
	}
	return &CustomerOrderListResponse{
		Total: total,
		Page:  page,
		Limit: limit,
		Data:  responses,
	}, nil
}

func deliveryChargeForZone(zone string) (int, error) {
	switch zone {
	case DeliveryZoneInsideDhaka:
		return InsideDhakaDeliveryCharge, nil
	case DeliveryZoneOutsideDhaka:
		return OutsideDhakaDeliveryCharge, nil
	default:
		return 0, ErrInvalidDeliveryZone
	}
}

func validatePaymentPlanAgainstDropRule(paymentPlan string, paymentRule string) error {
	switch paymentRule {
	case "full_payment":
		if paymentPlan != PaymentPlanFullPrepaid && paymentPlan != PaymentPlanManualFull {
			return ErrInvalidPaymentPlanForDrop
		}
	case "advance_required":
		if paymentPlan != PaymentPlanAdvanceThenManual && paymentPlan != PaymentPlanFullPrepaid && paymentPlan != PaymentPlanManualFull {
			return ErrInvalidPaymentPlanForDrop
		}
	case "cod_remaining_allowed":
		if paymentPlan == PaymentPlanCODOnly {
			return ErrInvalidPaymentPlanForDrop
		}
	}
	return nil
}
