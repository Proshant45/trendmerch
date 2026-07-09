package orders

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"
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
}

type service struct {
	repo          Repository
	catalogReader CatalogReader
	dropReader    DropReader
}

func NewService(repo Repository, catalogReader CatalogReader, dropReader DropReader) Service {
	return &service{
		repo:          repo,
		catalogReader: catalogReader,
		dropReader:    dropReader,
	}
}

// Regex to normalize Bangladeshi mobile numbers.
// Capture group contains the 11-digit mobile number starting with 013-019.
var bdPhoneRegex = regexp.MustCompile(`^(?:\+88|88)?(01[3-9]\d{8})$`)

func normalizeBDPhoneNumber(phone string) (string, error) {
	// Strip spaces, dashes, and parentheses
	cleaned := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(phone)
	matches := bdPhoneRegex.FindStringSubmatch(cleaned)
	if len(matches) < 2 {
		return "", ErrInvalidPhoneNumber
	}
	return "+88" + matches[1], nil
}

// --- Service Implementations ---

func (s *service) CreateOrder(ctx context.Context, req CreateOrderRequest) (*OrderResponse, error) {
	// 1. Phone Normalization
	normalizedPhone, err := normalizeBDPhoneNumber(req.CustomerPhoneRaw)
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

	// 3. Upsert Customer Profile
	cust := &Customer{
		Name:            strings.TrimSpace(req.CustomerName),
		PhoneRaw:        strings.TrimSpace(req.CustomerPhoneRaw),
		PhoneNormalized: normalizedPhone,
		Email:           strings.TrimSpace(req.CustomerEmail),
		DefaultDistrict: strings.TrimSpace(req.District),
		DefaultArea:     strings.TrimSpace(req.Area),
		DefaultAddress:  strings.TrimSpace(req.DeliveryAddress),
	}
	if err := s.repo.GetOrCreateCustomerByPhone(ctx, cust); err != nil {
		return nil, err
	}

	// 4. Validate Order Items
	if len(req.Items) == 0 {
		return nil, errors.New("order must contain at least one item")
	}

	orderItems := make([]OrderItem, 0, len(req.Items))
	totalQty := 0

	// Track fulfillment type and drop ID consistency
	firstFulfillmentType := ""
	firstDropID := ""

	for _, itemReq := range req.Items {
		// Fetch product and variant info from CatalogReader
		varInfo, err := s.catalogReader.GetVariant(ctx, itemReq.VariantID)
		if err != nil {
			return nil, err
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
			ProductID:             &itemReq.ProductID,
			VariantID:             &itemReq.VariantID,
			DropID:                dropIDPtr,
			ProductNameSnapshot:   prodInfo.Name,
			VariantLabelSnapshot:  varInfo.ColorName + " / " + varInfo.Size,
			TshirtTypeSnapshot:    varInfo.TShirtType,
			SizeSnapshot:          varInfo.Size,
			ColorSnapshot:         varInfo.ColorName,
			UnitPrice:             unitPrice,
			Quantity:              qty,
			LineTotal:             lineTotal,
			FulfillmentType:       fulfillmentType,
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

	// 5. Calculate Subtotal, Total, and Advance
	subtotal := 0
	for _, item := range orderItems {
		subtotal += item.LineTotal
	}

	deliveryCharge := req.DeliveryCharge
	if deliveryCharge < 0 {
		deliveryCharge = 0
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

	// 6. Generate order number
	orderNum, err := s.repo.NextOrderNumber(ctx)
	if err != nil {
		return nil, err
	}

	o := &Order{
		OrderNumber:             orderNum,
		CustomerID:              &cust.ID,
		CustomerName:            cust.Name,
		CustomerPhoneRaw:        cust.PhoneRaw,
		CustomerPhoneNormalized: cust.PhoneNormalized,
		CustomerEmail:           cust.Email,
		DeliveryAddress:         cust.DefaultAddress,
		District:                cust.DefaultDistrict,
		Area:                    cust.DefaultArea,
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

	// 7. Save Order to Database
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
		normalized, err := normalizeBDPhoneNumber(*req.CustomerPhoneRaw)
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

	if o.Customer != nil {
		if req.CustomerPhoneRaw != nil {
			o.Customer.PhoneNormalized = o.CustomerPhoneNormalized
			o.Customer.PhoneRaw = o.CustomerPhoneRaw
		}
		if req.CustomerName != nil {
			o.Customer.Name = o.CustomerName
		}
		if req.CustomerEmail != nil {
			o.Customer.Email = o.CustomerEmail
		}
		if req.DeliveryAddress != nil {
			o.Customer.DefaultAddress = o.DeliveryAddress
		}
		if req.District != nil {
			o.Customer.DefaultDistrict = o.District
		}
		if req.Area != nil {
			o.Customer.DefaultArea = o.Area
		}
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
	if req.DeliveryCharge != nil {
		o.DeliveryCharge = *req.DeliveryCharge
	}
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
	o, err := s.repo.FindOrderByID(ctx, id)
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
	o.OrderStatus = newStatus

	now := time.Now()
	if newStatus == OrderStatusConfirmed {
		o.ConfirmedAt = &now
		o.DeliveryStatus = DeliveryStatusReadyForShipment
	} else if newStatus == OrderStatusCancelled {
		o.CancelledAt = &now
	} else if newStatus == OrderStatusCompleted {
		o.CompletedAt = &now
	}

	// Trigger stock reservation when transitioning from pending_confirmation to confirmed
	if oldStatus == OrderStatusPendingConfirmation && newStatus == OrderStatusConfirmed {
		for _, item := range o.Items {
			if item.FulfillmentType == "stock" && item.VariantID != nil {
				if err := s.catalogReader.ReserveStock(ctx, *item.VariantID, item.Quantity); err != nil {
					return nil, err
				}
			}
		}
	}

	// Trigger stock release when order is cancelled from a confirmed/processing state
	if oldStatus != OrderStatusPendingConfirmation && newStatus == OrderStatusCancelled {
		for _, item := range o.Items {
			if item.FulfillmentType == "stock" && item.VariantID != nil {
				_ = s.catalogReader.ReleaseStock(ctx, *item.VariantID, item.Quantity)
			}
		}
	}

	if err := s.repo.UpdateOrder(ctx, o); err != nil {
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

