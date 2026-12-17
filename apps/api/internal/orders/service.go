package orders

import (
	"context"
	"errors"
	"strings"
	"time"

	"trendmerch-api/internal/customer"
	"trendmerch-api/internal/documents"
	commandidempotency "trendmerch-api/internal/idempotency"
	"trendmerch-api/internal/inventory"
)

type Service interface {
	// Orders
	CreateOrder(ctx context.Context, req CreateOrderRequest) (*OrderResponse, error)
	CreatePreorderCheckout(ctx context.Context, customerID, idempotencyKey string, req CreatePreorderCheckoutRequest) (*OrderResponse, error)
	QuotePreorder(ctx context.Context, customerID string, req CreatePreorderCheckoutRequest) (*PreorderQuoteResponse, error)
	GetOrder(ctx context.Context, id string) (*OrderResponse, error)
	GetOrderByNumber(ctx context.Context, number string) (*OrderResponse, error)
	ListOrders(ctx context.Context, filter OrderFilter) (*OrderListResponse, error)
	UpdateOrder(ctx context.Context, id string, req UpdateOrderRequest) (*OrderResponse, error)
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

type ManualPaymentMethodReader interface {
	IsManualPaymentMethodEnabled(context.Context, string) (bool, error)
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
	var result *OrderResponse
	err := s.transactions.Run(ctx, func(repo Repository, catalogReader CatalogReader, dropReader DropReader, documentService OrderDocumentIssuer) error {
		created, err := s.createOrder(ctx, req, repo, catalogReader, dropReader, time.Now().UTC())
		if err != nil {
			return err
		}
		if created.OrderType == OrderTypePreorder {
			actor := documents.Actor{Type: "system"}
			if req.ActorID != "" {
				actor = documents.Actor{Type: "admin", ID: req.ActorID}
			}
			if _, err := documentService.IssueInvoice(ctx, created.ID, "admin-order:"+created.ID+":invoice", actor); err != nil {
				return err
			}
		}
		result = created
		return nil
	})
	return result, err
}

func (s *service) createOrder(ctx context.Context, req CreateOrderRequest, repo Repository, catalogReader CatalogReader, dropReader DropReader, now time.Time) (*OrderResponse, error) {
	custInfo, err := s.customerReader.GetOrCreateByPhone(ctx, req.CustomerPhoneRaw, req.CustomerName)
	if err != nil {
		return nil, err
	}
	return s.saveOrder(ctx, req, repo, catalogReader, dropReader, custInfo, now)
}

func (s *service) saveOrder(ctx context.Context, req CreateOrderRequest, repo Repository, catalogReader CatalogReader, dropReader DropReader, custInfo *CustomerInfo, now time.Time) (*OrderResponse, error) {
	order, err := s.resolveOrder(ctx, req, repo, catalogReader, dropReader, custInfo, now)
	if err != nil {
		return nil, err
	}
	order.OrderNumber, err = repo.NextOrderNumber(ctx)
	if err != nil {
		return nil, err
	}
	if err := repo.CreateOrder(ctx, order); err != nil {
		return nil, err
	}
	if strings.TrimSpace(req.CouponCode) != "" {
		promotions, ok := repo.(PreorderPromotionRepository)
		if !ok {
			return nil, ErrCouponNotEligible
		}
		if err := promotions.RecordPreorderCoupon(ctx, order); err != nil {
			return nil, err
		}
	}
	response := ToOrderResponse(order)
	return &response, nil
}

func (s *service) resolveOrder(ctx context.Context, req CreateOrderRequest, repo Repository, catalogReader CatalogReader, dropReader DropReader, custInfo *CustomerInfo, now time.Time) (*Order, error) {
	// 1. Resolve Payment Plan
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
	preorderAdvance := 0
	readyStockRequested := make(map[string]int)

	// Track fulfillment type and drop ID consistency
	firstFulfillmentType := ""
	firstDropID := ""

	for _, itemReq := range req.Items {
		if itemReq.Quantity <= 0 {
			return nil, ErrInvalidPricing
		}

		// Resolve catalog identity and commercial terms. Preorder terms are
		// exclusively owned by the selected Drop Variant, never client input.
		var varInfo *CatalogVariantInfo
		var err error
		var preorderVariant *PreorderVariantInfo
		if itemReq.DropID == "" {
			varInfo, err = catalogReader.GetSellableVariant(ctx, itemReq.VariantID)
		} else {
			preorderVariant, err = dropReader.GetPreorderVariant(ctx, itemReq.DropID, itemReq.VariantID)
			if err != nil {
				return nil, err
			}
			if (preorderVariant.ProductID != "" && preorderVariant.ProductID != itemReq.ProductID) || preorderVariant.VariantID != itemReq.VariantID {
				return nil, ErrPreorderVariantUnavailable
			}
			varInfo, err = catalogReader.GetVariant(ctx, preorderVariant.VariantID)
		}
		if err != nil {
			return nil, err
		}
		if varInfo.ProductID != itemReq.ProductID {
			return nil, ErrProductNotFound
		}
		if itemReq.DropID == "" {
			readyStockRequested[itemReq.VariantID] += itemReq.Quantity
			if readyStockRequested[itemReq.VariantID] > varInfo.AvailableStock {
				return nil, ErrInsufficientStock
			}
		}
		prodInfo, err := catalogReader.GetProduct(ctx, itemReq.ProductID)
		if err != nil {
			return nil, err
		}

		// Calculate unit price snapshot
		unitPrice := prodInfo.BasePrice
		if preorderVariant != nil {
			unitPrice = preorderVariant.PreorderPrice
		} else if varInfo.PriceOverride != nil {
			unitPrice = *varInfo.PriceOverride
		}
		if preorderVariant == nil && varInfo.SalePrice != nil {
			unitPrice = *varInfo.SalePrice
		}

		// Resolve fulfillment type
		fulfillmentType := "stock"
		var dropIDPtr *string
		var dropTermVariantID *string
		requiredAdvanceSnapshot := 0
		if itemReq.DropID != "" {
			fulfillmentType = "preorder"
			dropIDPtr = &itemReq.DropID
			dropTermVariantID = &preorderVariant.TermVariantID
			requiredAdvanceSnapshot = preorderVariant.RequiredAdvance

			// Validate Drop campaign is active
			dropInfo, err := dropReader.GetDrop(ctx, itemReq.DropID)
			if err != nil {
				return nil, err
			}
			if dropInfo.Status != "live" {
				return nil, ErrDropNotLive
			}
			if dropInfo.StartsAt != nil && now.Before(*dropInfo.StartsAt) {
				return nil, ErrDropNotLive
			}
			if dropInfo.ClosesAt != nil && !now.Before(*dropInfo.ClosesAt) {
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
		if preorderVariant != nil {
			preorderAdvance += preorderVariant.RequiredAdvance * qty
		}
		lineTotal := unitPrice * qty

		orderItems = append(orderItems, OrderItem{
			ProductID:               &itemReq.ProductID,
			VariantID:               &itemReq.VariantID,
			DropID:                  dropIDPtr,
			DropTermVariantID:       dropTermVariantID,
			ProductNameSnapshot:     prodInfo.Name,
			VariantLabelSnapshot:    varInfo.CombinationLabel,
			TshirtTypeSnapshot:      varInfo.TShirtTypeSnapshot,
			SizeSnapshot:            varInfo.SizeSnapshot,
			ColorSnapshot:           varInfo.ColorSnapshot,
			UnitPrice:               unitPrice,
			Quantity:                qty,
			LineTotal:               lineTotal,
			RequiredAdvanceSnapshot: requiredAdvanceSnapshot,
			FulfillmentType:         fulfillmentType,
			UnitShippingWeightGrams: varInfo.ShippingWeightGrams,
		})
	}

	// Validate Drop Payment Rule
	if firstFulfillmentType == "preorder" && firstDropID != "" {
		dropInfo, err := dropReader.GetDrop(ctx, firstDropID)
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

	rawTotal := subtotal + deliveryCharge - discount
	if rawTotal < 0 {
		return nil, ErrInvalidPricing
	}
	total, roundingAdjustment := roundPoishaToTaka(rawTotal)

	// Calculate Advance Required
	advanceRequired := 0
	if req.PaymentPlan == PaymentPlanFullPrepaid || req.PaymentPlan == PaymentPlanManualFull {
		advanceRequired = total
	} else if req.PaymentPlan == PaymentPlanAdvanceThenCOD || req.PaymentPlan == PaymentPlanAdvanceThenManual {
		if firstFulfillmentType == "preorder" && firstDropID != "" {
			advanceRequired = preorderAdvance
		} else {
			// Ready stock flat advance default
			advanceRequired = 20000
		}
	}

	if advanceRequired > total {
		advanceRequired = total
	}

	o := &Order{
		CustomerID:              &custInfo.ID,
		CustomerName:            firstNonEmpty(strings.TrimSpace(req.CustomerName), custInfo.Name),
		CustomerPhoneRaw:        custInfo.PhoneRaw,
		CustomerPhoneNormalized: custInfo.PhoneNormalized,
		CustomerEmail:           firstNonEmpty(strings.TrimSpace(req.CustomerEmail), custInfo.Email),
		BillingName:             strings.TrimSpace(req.BillingName),
		BillingAddress:          strings.TrimSpace(req.BillingAddress),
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
		RoundingAdjustment:      roundingAdjustment,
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

	if strings.TrimSpace(req.CouponCode) != "" {
		promotions, ok := repo.(PreorderPromotionRepository)
		if !ok || o.OrderType != OrderTypePreorder {
			return nil, ErrCouponNotEligible
		}
		if err := promotions.ResolvePreorderCoupon(ctx, o, req.CouponCode, now); err != nil {
			return nil, err
		}
	}
	return o, nil
}

func (s *service) CreatePreorderCheckout(ctx context.Context, customerID, idempotencyKey string, req CreatePreorderCheckoutRequest) (*OrderResponse, error) {
	if strings.TrimSpace(idempotencyKey) == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	customerInfo, err := s.customerReader.GetCustomer(ctx, customerID)
	if err != nil {
		return nil, err
	}

	// The recipient may differ from the account holder. Never re-resolve
	// account ownership using the shipping phone.
	recipient := *customerInfo
	if phone := strings.TrimSpace(req.CustomerPhoneRaw); phone != "" {
		normalized, err := customer.NormalizePhone(phone)
		if err != nil {
			return nil, ErrInvalidPhoneNumber
		}
		recipient.PhoneRaw, recipient.PhoneNormalized = phone, normalized
	}
	customerName := strings.TrimSpace(req.CustomerName)
	if customerName == "" {
		customerName = customerInfo.Name
	}
	customerEmail := strings.TrimSpace(req.CustomerEmail)
	if customerEmail == "" {
		customerEmail = customerInfo.Email
	}

	if len(req.Items) == 0 || req.Items[0].DropID == "" {
		return nil, ErrPreorderVariantUnavailable
	}
	requestHash := operationRequestHash("preorder_checkout", struct {
		CustomerID string
		Request    CreatePreorderCheckoutRequest
	}{CustomerID: customerID, Request: req})
	var result *OrderResponse
	err = s.transactions.Run(ctx, func(repo Repository, catalogReader CatalogReader, dropReader DropReader, documentService OrderDocumentIssuer) error {
		if err := repo.LockIdempotency(ctx, commandidempotency.ScopeCheckout, idempotencyKey); err != nil {
			return err
		}
		prior, err := repo.FindCheckoutIdempotency(ctx, idempotencyKey)
		if err != nil {
			return err
		}
		if prior != nil {
			if prior.Operation != "preorder_checkout.create" || prior.RequestHash != requestHash || prior.ResourceID == nil {
				return inventory.ErrIdempotencyConflict
			}
			order, err := repo.FindOrderByID(ctx, *prior.ResourceID)
			if err != nil {
				return err
			}
			response := ToOrderResponse(order)
			result = &response
			return nil
		}
		paymentMethods, ok := repo.(ManualPaymentMethodReader)
		if !ok {
			return ErrPaymentMethodUnavailable
		}
		enabled, err := paymentMethods.IsManualPaymentMethodEnabled(ctx, req.PrimaryPaymentMethod)
		if err != nil {
			return err
		}
		if !enabled {
			return ErrPaymentMethodUnavailable
		}
		// Lock ordering invariant: preorder checkout acquires the drop row before
		// order, document, coupon-redemption, or idempotency writes. Drop closure
		// uses the same row lock, so whichever transaction wins defines the result.
		dropInfo, err := dropReader.GetDropForCheckout(ctx, req.Items[0].DropID)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		if err := validateLiveDrop(dropInfo, now); err != nil {
			return err
		}
		paymentPlan, remainingPaymentMethod, err := preorderPaymentPlan(dropInfo.PaymentRule, req.PrimaryPaymentMethod)
		if err != nil {
			return err
		}
		orderRequest := CreateOrderRequest{
			CustomerName: customerName, CustomerPhoneRaw: recipient.PhoneRaw, CustomerEmail: customerEmail,
			BillingName: req.BillingName, BillingAddress: req.BillingAddress, DeliveryAddress: req.DeliveryAddress,
			District: req.District, Area: req.Area, DeliveryZone: req.DeliveryZone, SourcePlatform: "storefront",
			OrderType: OrderTypePreorder, PaymentPlan: paymentPlan, PrimaryPaymentMethod: req.PrimaryPaymentMethod,
			RemainingPaymentMethod: remainingPaymentMethod, NotesCustomer: req.NotesCustomer,
			CouponCode: req.CouponCode, Items: req.Items,
		}
		created, err := s.saveOrder(ctx, orderRequest, repo, catalogReader, dropReader, &recipient, now)
		if err != nil {
			return err
		}
		if _, err := documentService.IssueInvoice(ctx, created.ID, idempotencyKey+":invoice", documents.Actor{Type: "customer", ID: customerID}); err != nil {
			return err
		}
		resourceID := created.ID
		if err := repo.CreateCheckoutIdempotency(ctx, &checkoutIdempotencyRecord{
			Key: idempotencyKey, Operation: "preorder_checkout.create",
			RequestHash: requestHash, ResourceID: &resourceID,
		}); err != nil {
			return err
		}
		result = created
		return nil
	})
	return result, err
}

func (s *service) QuotePreorder(ctx context.Context, customerID string, req CreatePreorderCheckoutRequest) (*PreorderQuoteResponse, error) {
	customerInfo, err := s.customerReader.GetCustomer(ctx, customerID)
	if err != nil {
		return nil, err
	}
	if len(req.Items) == 0 || req.Items[0].DropID == "" {
		return nil, ErrPreorderVariantUnavailable
	}
	var quote *PreorderQuoteResponse
	err = s.transactions.Run(ctx, func(repo Repository, catalogReader CatalogReader, dropReader DropReader, _ OrderDocumentIssuer) error {
		now := time.Now().UTC()
		paymentMethods, ok := repo.(ManualPaymentMethodReader)
		if !ok {
			return ErrPaymentMethodUnavailable
		}
		enabled, checkErr := paymentMethods.IsManualPaymentMethodEnabled(ctx, req.PrimaryPaymentMethod)
		if checkErr != nil {
			return checkErr
		}
		if !enabled {
			return ErrPaymentMethodUnavailable
		}
		dropInfo, err := dropReader.GetDrop(ctx, req.Items[0].DropID)
		if err != nil {
			return err
		}
		paymentPlan, remainingPaymentMethod, err := preorderPaymentPlan(dropInfo.PaymentRule, req.PrimaryPaymentMethod)
		if err != nil {
			return err
		}
		orderRequest := CreateOrderRequest{
			CustomerName:     firstNonEmpty(strings.TrimSpace(req.CustomerName), customerInfo.Name),
			CustomerPhoneRaw: customerInfo.PhoneRaw, CustomerEmail: firstNonEmpty(strings.TrimSpace(req.CustomerEmail), customerInfo.Email),
			BillingName: req.BillingName, BillingAddress: req.BillingAddress, DeliveryAddress: req.DeliveryAddress,
			District: req.District, Area: req.Area, DeliveryZone: req.DeliveryZone, SourcePlatform: "storefront",
			OrderType: OrderTypePreorder, PaymentPlan: paymentPlan, PrimaryPaymentMethod: req.PrimaryPaymentMethod,
			RemainingPaymentMethod: remainingPaymentMethod, CouponCode: req.CouponCode, Items: req.Items,
		}
		resolved, resolveErr := s.resolveOrder(ctx, orderRequest, repo, catalogReader, dropReader, customerInfo, now)
		if resolveErr != nil {
			return resolveErr
		}
		created := ToOrderResponse(resolved)
		expiresAt := now.Add(5 * time.Minute)
		if dropInfo.ClosesAt != nil && dropInfo.ClosesAt.Before(expiresAt) {
			expiresAt = *dropInfo.ClosesAt
		}
		quote = &PreorderQuoteResponse{
			Items: created.Items, Subtotal: created.Subtotal, DeliveryCharge: created.DeliveryCharge,
			Discount: created.Discount, CouponCode: created.CouponCode, CouponType: created.CouponType,
			CouponDiscount: created.CouponDiscount, CouponShippingDiscount: created.CouponShippingDiscount,
			RoundingAdjustment: created.RoundingAdjustment, Total: created.Total,
			RequiredAdvance: created.AdvanceRequired, AmountDueNow: created.AdvanceRequired,
			PaymentRule: dropInfo.PaymentRule, DropID: dropInfo.ID, DropCode: dropInfo.Code,
			DropName: dropInfo.Name, DropSlug: dropInfo.Slug, ClosesAt: dropInfo.ClosesAt,
			EstimatedProductionStart: dropInfo.EstimatedProductionStart,
			EstimatedDeliveryStart:   dropInfo.EstimatedDeliveryStart, EstimatedDeliveryEnd: dropInfo.EstimatedDeliveryEnd,
			ExpiresAt: expiresAt,
		}
		return nil
	})
	return quote, err
}

func firstNonEmpty(value, fallback string) string {
	if value != "" {
		return value
	}
	return fallback
}

func validateLiveDrop(dropInfo *DropInfo, now time.Time) error {
	if dropInfo.Status != "live" {
		return ErrDropNotLive
	}
	if dropInfo.StartsAt != nil && now.Before(*dropInfo.StartsAt) {
		return ErrDropNotLive
	}
	if dropInfo.ClosesAt != nil && !now.Before(*dropInfo.ClosesAt) {
		return ErrDropNotLive
	}
	return nil
}

func preorderPaymentPlan(rule, primaryMethod string) (string, string, error) {
	switch rule {
	case "full_payment":
		return PaymentPlanFullPrepaid, "", nil
	case "advance_required":
		return PaymentPlanAdvanceThenManual, primaryMethod, nil
	case "cod_remaining_allowed":
		return PaymentPlanAdvanceThenCOD, PaymentMethodCOD, nil
	default:
		return "", "", ErrInvalidPaymentPlan
	}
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
	var result *OrderResponse
	err := s.transactions.Run(ctx, func(repo Repository, _ CatalogReader, _ DropReader, docs OrderDocumentIssuer) error {
		updated, err := s.updatePendingOrder(ctx, id, req, repo, docs)
		result = updated
		return err
	})
	return result, err
}

func (s *service) updatePendingOrder(ctx context.Context, id string, req UpdateOrderRequest, repo Repository, docs OrderDocumentIssuer) (*OrderResponse, error) {
	o, err := repo.FindOrderByIDForUpdate(ctx, id)
	if err != nil {
		return nil, err
	}

	if o.OrderStatus != OrderStatusPendingConfirmation {
		return nil, ErrOrderNotModifiable
	}
	if o.OrderType == OrderTypePreorder && hasInvoiceAffectingUpdate(req) {
		return nil, ErrOrderNotModifiable
	}

	repricing := req.Discount != nil || req.PaymentPlan != nil || req.DeliveryZone != nil
	if repricing {
		// Do not change the terms of an active transfer or a settled purchase.
		if o.PaymentStatus != PaymentStatusUnpaid && o.PaymentStatus != PaymentStatusRejected {
			return nil, ErrOrderNotModifiable
		}
		// Check the ledger under the order lock even if the summary is stale.
		// Issued documents (including credits) lock the original terms.
		clear, err := repo.HasNoPaymentActivity(ctx, id)
		if err != nil {
			return nil, err
		}
		if !clear {
			return nil, ErrOrderNotModifiable
		}
		issued, err := docs.ListForOrder(ctx, id)
		if err != nil {
			return nil, err
		}
		if len(issued) > 0 {
			return nil, ErrOrderNotModifiable
		}
		o.Discount = o.manualDiscount()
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
	if req.BillingName != nil {
		o.BillingName = strings.TrimSpace(*req.BillingName)
	}
	if req.BillingAddress != nil {
		o.BillingAddress = strings.TrimSpace(*req.BillingAddress)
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

	// A non-commercial edit must preserve the ledger balance, advance
	// snapshot and coupon terms, including after a verified payment.
	if repricing {
		if o.CouponShippingDiscount > 0 {
			o.CouponShippingDiscount = o.DeliveryCharge
		}
		rawTotal := o.Subtotal + o.DeliveryCharge - o.Discount - o.CouponDiscount - o.CouponShippingDiscount
		if rawTotal < 0 || o.Discount < 0 {
			return nil, ErrInvalidPricing
		}
		o.Total, o.RoundingAdjustment = roundPoishaToTaka(rawTotal)
		switch o.PaymentPlan {
		case PaymentPlanFullPrepaid, PaymentPlanManualFull:
			o.AdvanceRequired = o.Total
		case PaymentPlanAdvanceThenCOD, PaymentPlanAdvanceThenManual:
			o.AdvanceRequired = min(20000, o.Total)
		case PaymentPlanCODOnly:
			o.AdvanceRequired = 0
		default:
			return nil, ErrInvalidPaymentPlan
		}
		o.AmountDue = o.Total
	}

	if err := repo.UpdatePendingOrder(ctx, o); err != nil {
		return nil, err
	}

	resp := ToOrderResponse(o)
	return &resp, nil
}

func hasInvoiceAffectingUpdate(req UpdateOrderRequest) bool {
	return req.CustomerName != nil || req.CustomerPhoneRaw != nil || req.CustomerEmail != nil ||
		req.BillingName != nil || req.BillingAddress != nil || req.DeliveryAddress != nil ||
		req.District != nil || req.Area != nil || req.DeliveryZone != nil || req.Discount != nil ||
		req.PaymentPlan != nil || req.PrimaryPaymentMethod != nil || req.RemainingPaymentMethod != nil
}

func (s *service) CreateReadyStockCheckout(ctx context.Context, customerID string, req CreateReadyStockCheckoutRequest) (*ReadyStockCheckoutConfirmationResponse, error) {
	if strings.TrimSpace(req.District) == "" {
		return nil, ErrInvalidDeliveryZone
	}

	// Get customer data from customer module
	var custInfo *CustomerInfo
	if customerID != "" {
		info, err := s.customerReader.GetCustomer(ctx, customerID)
		if err != nil {
			return nil, err
		}
		custInfo = info
	} else {
		if strings.TrimSpace(req.CustomerPhoneRaw) == "" {
			return nil, ErrInvalidPhoneNumber
		}
		info, err := s.customerReader.GetOrCreateByPhone(ctx, req.CustomerPhoneRaw, req.CustomerName)
		if err != nil {
			return nil, err
		}
		custInfo = info
	}

	items := make([]CreateOrderItemRequest, 0, len(req.Items))
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			return nil, ErrInvalidPricing
		}
		variant, err := s.catalogReader.GetSellableVariant(ctx, item.VariantID)
		if err != nil {
			return nil, err
		}
		if !variant.Active || variant.AvailableStock < item.Quantity {
			return nil, ErrInsufficientStock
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
		BillingName:          req.BillingName,
		BillingAddress:       req.BillingAddress,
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

// roundPoishaToTaka applies the commercial settlement rule: nearest whole taka,
// with an exact half-taka rounded upward. The adjustment is persisted on orders.
func roundPoishaToTaka(poisha int) (total int, adjustment int) {
	rounded := ((poisha + 50) / 100) * 100
	return rounded, rounded - poisha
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
