package orders

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"trendmerch-api/internal/customer"
	"trendmerch-api/internal/documents"
)

// --- Fake Customer Reader ---

type fakeCustomerReader struct {
	customers map[string]*CustomerInfo
}

func newFakeCustomerReader() *fakeCustomerReader {
	f := &fakeCustomerReader{
		customers: make(map[string]*CustomerInfo),
	}
	f.customers["cust-1"] = &CustomerInfo{
		ID:              "cust-1",
		Name:            "Proshanta",
		PhoneRaw:        "01712345678",
		PhoneNormalized: "+8801712345678",
		Email:           "proshanta@example.com",
		DefaultDistrict: "Dhaka",
		DefaultAddress:  "12 Road, Dhaka",
	}
	return f
}

func (r *fakeCustomerReader) GetCustomer(ctx context.Context, customerID string) (*CustomerInfo, error) {
	c, ok := r.customers[customerID]
	if !ok {
		return nil, errors.New("customer not found")
	}
	return c, nil
}

func (r *fakeCustomerReader) GetOrCreateByPhone(ctx context.Context, phoneRaw string, name string) (*CustomerInfo, error) {
	normalized, err := customer.NormalizePhone(phoneRaw)
	if err != nil {
		return nil, ErrInvalidPhoneNumber
	}
	for _, c := range r.customers {
		if c.PhoneRaw == phoneRaw {
			return c, nil
		}
	}
	c := &CustomerInfo{
		ID:              "cust-" + phoneRaw,
		Name:            name,
		PhoneRaw:        phoneRaw,
		PhoneNormalized: normalized,
	}
	r.customers[c.ID] = c
	return c, nil
}

func testNewService(repo Repository, cr CatalogReader, dr DropReader) Service {
	return NewService(repo, cr, dr, newFakeCustomerReader(), &fakeTransactionRunner{repo: repo, catalogReader: cr, dropReader: dr})
}

type fakeTransactionRunner struct {
	repo           Repository
	catalogReader  CatalogReader
	dropReader     DropReader
	documentIssuer OrderDocumentIssuer
}

type fakeDocumentIssuer struct{}

func (fakeDocumentIssuer) IssueInvoice(context.Context, string, string, documents.Actor) (*documents.Document, error) {
	return &documents.Document{}, nil
}

func (r *fakeTransactionRunner) Run(ctx context.Context, fn func(Repository, CatalogReader, DropReader, OrderDocumentIssuer) error) error {
	issuer := r.documentIssuer
	if issuer == nil {
		issuer = fakeDocumentIssuer{}
	}
	return fn(r.repo, r.catalogReader, r.dropReader, issuer)
}

type recordingDocumentIssuer struct{ invoices int }

func (r *recordingDocumentIssuer) IssueInvoice(context.Context, string, string, documents.Actor) (*documents.Document, error) {
	r.invoices++
	return &documents.Document{}, nil
}

// --- Fake Repository ---

type fakeRepository struct {
	orders               map[string]*Order
	idempotency          map[string]*checkoutIdempotencyRecord
	orderNums            int64
	manualPaymentEnabled *bool
}

func (r *fakeRepository) IsManualPaymentMethodEnabled(context.Context, string) (bool, error) {
	if r.manualPaymentEnabled == nil {
		return true, nil
	}
	return *r.manualPaymentEnabled, nil
}

func newFakeRepository() *fakeRepository {
	return &fakeRepository{
		orders:      make(map[string]*Order),
		idempotency: make(map[string]*checkoutIdempotencyRecord),
	}
}

func (r *fakeRepository) FindCheckoutIdempotency(ctx context.Context, key string) (*checkoutIdempotencyRecord, error) {
	return r.idempotency[key], nil
}

func (r *fakeRepository) CreateCheckoutIdempotency(ctx context.Context, record *checkoutIdempotencyRecord) error {
	if _, exists := r.idempotency[record.Key]; exists {
		return errors.New("duplicate idempotency key")
	}
	r.idempotency[record.Key] = record
	return nil
}

func (r *fakeRepository) LockIdempotency(context.Context, string, string) error { return nil }

func (r *fakeRepository) CreateOrder(ctx context.Context, o *Order) error {
	if o.ID == "" {
		o.ID = "ord-" + o.OrderNumber
	}
	for _, existing := range r.orders {
		if existing.OrderNumber == o.OrderNumber {
			return ErrDuplicateOrderNum
		}
	}
	r.orders[o.ID] = o
	return nil
}

func (r *fakeRepository) FindOrderByID(ctx context.Context, id string) (*Order, error) {
	o, ok := r.orders[id]
	if !ok {
		return nil, ErrOrderNotFound
	}
	return o, nil
}

func (r *fakeRepository) FindOrderByIDForUpdate(ctx context.Context, id string) (*Order, error) {
	return r.FindOrderByID(ctx, id)
}

func (r *fakeRepository) FindOrderByNumber(ctx context.Context, number string) (*Order, error) {
	for _, o := range r.orders {
		if o.OrderNumber == number {
			return o, nil
		}
	}
	return nil, ErrOrderNotFound
}

func (r *fakeRepository) ListOrders(ctx context.Context, filter OrderFilter) (int64, []Order, error) {
	var results []Order
	for _, o := range r.orders {
		if filter.OrderStatus != "" && o.OrderStatus != filter.OrderStatus {
			continue
		}
		if filter.PaymentStatus != "" && o.PaymentStatus != filter.PaymentStatus {
			continue
		}
		if filter.OrderType != "" && o.OrderType != filter.OrderType {
			continue
		}
		if filter.Search != "" {
			search := strings.ToLower(filter.Search)
			if !strings.Contains(strings.ToLower(o.OrderNumber), search) &&
				!strings.Contains(strings.ToLower(o.CustomerName), search) {
				continue
			}
		}
		results = append(results, *o)
	}
	return int64(len(results)), results, nil
}

func (r *fakeRepository) UpdateOrder(ctx context.Context, o *Order) error {
	r.orders[o.ID] = o
	return nil
}

func (r *fakeRepository) UpdatePendingOrder(ctx context.Context, o *Order) error {
	if o.OrderStatus != OrderStatusPendingConfirmation {
		return ErrOrderNotModifiable
	}
	return r.UpdateOrder(ctx, o)
}

func (r *fakeRepository) NextOrderNumber(ctx context.Context) (string, error) {
	r.orderNums++
	now := time.Now().In(time.FixedZone("BDT", 6*3600))
	dateStr := now.Format("060102")
	return fmt.Sprintf("TM-%s-%04d", dateStr, r.orderNums), nil
}

// --- Fake Catalog Reader ---

type fakeCatalogReader struct {
	products map[string]*CatalogProductInfo
	variants map[string]*CatalogVariantInfo
	stock    map[string]int
	reserved map[string]int
}

func newFakeCatalogReader() *fakeCatalogReader {
	return &fakeCatalogReader{
		products: make(map[string]*CatalogProductInfo),
		variants: make(map[string]*CatalogVariantInfo),
		stock:    make(map[string]int),
		reserved: make(map[string]int),
	}
}

func (cr *fakeCatalogReader) addProduct(id, name string, basePrice int) {
	cr.addProductWithStatus(id, name, basePrice, "active")
}

func (cr *fakeCatalogReader) addProductWithStatus(id, name string, basePrice int, status string) {
	cr.products[id] = &CatalogProductInfo{
		ID:        id,
		Name:      name,
		BasePrice: basePrice,
		Status:    status,
	}
}

func (cr *fakeCatalogReader) addVariant(id, productID, size, color string, priceOverride *int, stock int) {
	cr.addVariantWithActive(id, productID, size, color, priceOverride, stock, true)
}

func (cr *fakeCatalogReader) addVariantWithActive(id, productID, size, color string, priceOverride *int, stock int, active bool) {
	cr.variants[id] = &CatalogVariantInfo{
		ID:             id,
		ProductID:      productID,
		Size:           size,
		ColorName:      color,
		TShirtType:     "regular",
		PriceOverride:  priceOverride,
		Active:         active,
		AvailableStock: stock,
	}
	cr.stock[id] = stock
	cr.reserved[id] = 0
}

func (cr *fakeCatalogReader) GetProduct(ctx context.Context, productID string) (*CatalogProductInfo, error) {
	p, ok := cr.products[productID]
	if !ok {
		return nil, ErrProductNotFound
	}
	return p, nil
}

func (cr *fakeCatalogReader) GetVariant(ctx context.Context, variantID string) (*CatalogVariantInfo, error) {
	v, ok := cr.variants[variantID]
	if !ok {
		return nil, ErrProductNotFound
	}
	return v, nil
}

func (cr *fakeCatalogReader) GetSellableVariant(ctx context.Context, variantID string) (*CatalogVariantInfo, error) {
	v, err := cr.GetVariant(ctx, variantID)
	if err != nil {
		return nil, err
	}
	p, ok := cr.products[v.ProductID]
	if !ok || !v.Active || p.Status != "active" {
		return nil, ErrCatalogItemUnsellable
	}
	copy := *v
	copy.AvailableStock = cr.stock[v.ID] - cr.reserved[v.ID]
	return &copy, nil
}

func (cr *fakeCatalogReader) ReserveStock(ctx context.Context, variantID string, quantity int) error {
	v, ok := cr.variants[variantID]
	if !ok {
		return ErrProductNotFound
	}
	available := cr.stock[v.ID] - cr.reserved[v.ID]
	if available < quantity {
		return ErrInsufficientStock
	}
	cr.reserved[v.ID] += quantity
	return nil
}

func (cr *fakeCatalogReader) ReleaseStock(ctx context.Context, variantID string, quantity int) error {
	v, ok := cr.variants[variantID]
	if !ok {
		return ErrProductNotFound
	}
	cr.reserved[v.ID] -= quantity
	if cr.reserved[v.ID] < 0 {
		cr.reserved[v.ID] = 0
	}
	return nil
}

func (cr *fakeCatalogReader) ConsumeReservedStock(ctx context.Context, variantID string, quantity int) error {
	v, ok := cr.variants[variantID]
	if !ok {
		return ErrProductNotFound
	}
	if cr.reserved[v.ID] < quantity || cr.stock[v.ID] < quantity {
		return ErrInsufficientStock
	}
	cr.reserved[v.ID] -= quantity
	cr.stock[v.ID] -= quantity
	return nil
}

// --- Fake Drop Reader ---

type fakeDropReader struct {
	drops            map[string]*DropInfo
	preorderVariants map[string]*PreorderVariantInfo
}

func newFakeDropReader() *fakeDropReader {
	return &fakeDropReader{
		drops:            make(map[string]*DropInfo),
		preorderVariants: make(map[string]*PreorderVariantInfo),
	}
}

func (dr *fakeDropReader) addPreorderVariant(dropID, productID, variantID string, price, advance int) {
	dr.preorderVariants[dropID+":"+variantID] = &PreorderVariantInfo{DropID: dropID, ProductID: productID, VariantID: variantID, PreorderPrice: price, RequiredAdvance: advance}
}

func (dr *fakeDropReader) addDrop(id, code, status, paymentRule string, advanceAmount *int) {
	dr.drops[id] = &DropInfo{
		ID:            id,
		Code:          code,
		Status:        status,
		PaymentRule:   paymentRule,
		AdvanceAmount: advanceAmount,
	}
}

func (dr *fakeDropReader) GetDrop(ctx context.Context, dropID string) (*DropInfo, error) {
	d, ok := dr.drops[dropID]
	if !ok {
		return nil, errors.New("drop not found")
	}
	return d, nil
}

func (dr *fakeDropReader) GetDropForCheckout(ctx context.Context, dropID string) (*DropInfo, error) {
	return dr.GetDrop(ctx, dropID)
}

func (dr *fakeDropReader) GetPreorderVariant(ctx context.Context, dropID, variantID string) (*PreorderVariantInfo, error) {
	if variant, ok := dr.preorderVariants[dropID+":"+variantID]; ok {
		return variant, nil
	}
	d, ok := dr.drops[dropID]
	if !ok {
		return nil, errors.New("drop not found")
	}
	advance := 20000
	if d.AdvanceAmount != nil {
		advance = *d.AdvanceAmount
	}
	return &PreorderVariantInfo{DropID: dropID, VariantID: variantID, PreorderPrice: 500, RequiredAdvance: advance}, nil
}

// --- Helper pointer generators ---

func intPtr(v int) *int {
	return &v
}

func strPtr(s string) *string {
	return &s
}

// --- Tests ---

func TestCreateOrderCalculatesDeliveryChargeFromDeliveryZone(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)

	resp, err := svc.CreateOrder(t.Context(), CreateOrderRequest{
		CustomerName:     "Proshanta",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka, Bangladesh",
		District:         "Dhaka",
		DeliveryZone:     DeliveryZoneOutsideDhaka,
		OrderType:        OrderTypeReadyStock,
		DeliveryCharge:   999,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected error creating order: %v", err)
	}
	if resp.DeliveryCharge != OutsideDhakaDeliveryCharge {
		t.Fatalf("expected outside Dhaka charge %d, got %d", OutsideDhakaDeliveryCharge, resp.DeliveryCharge)
	}
	if resp.Total != 500+OutsideDhakaDeliveryCharge {
		t.Fatalf("expected backend-calculated total, got %d", resp.Total)
	}
}

func TestCreateOrderRejectsInvalidDeliveryZone(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)

	_, err := svc.CreateOrder(t.Context(), CreateOrderRequest{
		CustomerName:     "Proshanta",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka, Bangladesh",
		DeliveryZone:     "dhaka",
		OrderType:        OrderTypeReadyStock,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 1},
		},
	})
	if !errors.Is(err, ErrInvalidDeliveryZone) {
		t.Fatalf("expected ErrInvalidDeliveryZone, got %v", err)
	}
}

func TestCreateOrderRejectsReadyStockQuantityAboveAvailabilityAcrossDuplicateLines(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "Ready Stock Product", 50000)
	cr.addVariant("var-1", "prod-1", "", "", nil, 3)

	svc := testNewService(repo, cr, dr)
	_, err := svc.CreateOrder(t.Context(), CreateOrderRequest{
		CustomerName:     "Proshanta",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka, Bangladesh",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeReadyStock,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 2},
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 2},
		},
	})
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}
}

func TestCreateReadyStockCheckoutCreatesCODOrderFromVariantIDs(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)

	resp, err := svc.CreateReadyStockCheckout(t.Context(), "cust-1", CreateReadyStockCheckoutRequest{
		DeliveryAddress: "12 Road, Dhaka",
		District:        "Dhaka",
		DeliveryZone:    DeliveryZoneInsideDhaka,
		NotesCustomer:   "Call before delivery",
		Items: []ReadyStockCheckoutItemRequest{
			{VariantID: "var-1", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("unexpected checkout error: %v", err)
	}
	if resp.OrderStatus != OrderStatusPendingConfirmation || resp.PaymentStatus != PaymentStatusUnpaid {
		t.Fatalf("expected pending/unpaid, got %s/%s", resp.OrderStatus, resp.PaymentStatus)
	}
	if resp.DeliveryCharge != InsideDhakaDeliveryCharge {
		t.Fatalf("expected inside Dhaka delivery charge, got %d", resp.DeliveryCharge)
	}
	if resp.Total != 9000 || resp.AmountDue != 9000 {
		t.Fatalf("expected total/amount_due 9000, got %d/%d", resp.Total, resp.AmountDue)
	}
	if resp.DeliveryAddress != "12 Road, Dhaka" {
		t.Fatalf("expected creation response to include delivery address")
	}
	if len(resp.Items) != 1 || resp.Items[0].ProductName != "BDT Classic Tee" || resp.Items[0].Quantity != 2 {
		t.Fatalf("unexpected checkout items: %+v", resp.Items)
	}
}

func TestCreateReadyStockCheckoutSnapshotsActiveSalePrice(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()
	cr.addProduct("prod-1", "Sale Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)
	salePrice := 400
	cr.variants["var-1"].SalePrice = &salePrice

	resp, err := testNewService(repo, cr, dr).CreateReadyStockCheckout(t.Context(), "cust-1", CreateReadyStockCheckoutRequest{
		DeliveryAddress: "12 Road, Dhaka", District: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka,
		Items: []ReadyStockCheckoutItemRequest{{VariantID: "var-1", Quantity: 2}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 1 || resp.Items[0].UnitPrice != 400 || resp.Subtotal != 800 || resp.Total != 8800 {
		t.Fatalf("sale price was not snapshotted: %#v", resp)
	}
}

func TestCreateReadyStockCheckoutRejectsUnavailableVariant(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 0)

	svc := testNewService(repo, cr, dr)

	_, err := svc.CreateReadyStockCheckout(t.Context(), "cust-1", CreateReadyStockCheckoutRequest{
		DeliveryAddress: "12 Road, Dhaka",
		District:        "Dhaka",
		DeliveryZone:    DeliveryZoneInsideDhaka,
		Items: []ReadyStockCheckoutItemRequest{
			{VariantID: "var-1", Quantity: 1},
		},
	})
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}
}

func TestListOrdersByCustomer(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)
	created, err := svc.CreateReadyStockCheckout(t.Context(), "cust-1", CreateReadyStockCheckoutRequest{
		DeliveryAddress: "12 Road, Dhaka",
		District:        "Dhaka",
		Area:            "Mirpur",
		DeliveryZone:    DeliveryZoneInsideDhaka,
		Items: []ReadyStockCheckoutItemRequest{
			{VariantID: "var-1", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected checkout error: %v", err)
	}

	ordersList, err := svc.ListOrdersByCustomer(t.Context(), "cust-1", 1, 10)
	if err != nil {
		t.Fatalf("unexpected list error: %v", err)
	}

	if len(ordersList.Data) != 1 {
		t.Fatalf("expected 1 order, got %d", len(ordersList.Data))
	}
	if ordersList.Data[0].OrderNumber != created.OrderNumber {
		t.Fatalf("expected order number %s, got %s", created.OrderNumber, ordersList.Data[0].OrderNumber)
	}
}

/* Legacy direct status mutation coverage removed with the endpoint. The
ready-stock lifecycle integration tests cover confirmation and COD status. */
/*
func TestConfirmCODReadyStockOrderSetsPaymentStatusCODPending(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "Stock Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)

	resp, err := svc.CreateOrder(t.Context(), CreateOrderRequest{
		CustomerName:     "Proshanta",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeReadyStock,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("unexpected create error: %v", err)
	}

	confirmed, err := svc.UpdateOrderStatus(t.Context(), resp.ID, UpdateOrderStatusRequest{Status: OrderStatusConfirmed})
	if err != nil {
		t.Fatalf("unexpected confirmation error: %v", err)
	}
	if confirmed.PaymentStatus != PaymentStatusCODPending {
		t.Fatalf("expected payment status cod_pending, got %s", confirmed.PaymentStatus)
	}
}
*/

func TestCreateOrderReadyStock(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)

	req := CreateOrderRequest{
		CustomerName:     "Proshanta",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka, Bangladesh",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeReadyStock,
		DeliveryCharge:   60,
		Discount:         50,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{
				ProductID: "prod-1",
				VariantID: "var-1",
				Quantity:  2,
			},
		},
	}

	resp, err := svc.CreateOrder(t.Context(), req)
	if err != nil {
		t.Fatalf("unexpected error creating order: %v", err)
	}

	if resp.CustomerPhoneNormalized != "+8801712345678" {
		t.Errorf("expected normalized phone +8801712345678, got %s", resp.CustomerPhoneNormalized)
	}
	if resp.Subtotal != 1000 {
		t.Errorf("expected subtotal 1000, got %d", resp.Subtotal)
	}
	if resp.Total != 9000 { // raw 8950 poisha rounds half-up to 90 taka
		t.Errorf("expected total 9000, got %d", resp.Total)
	}
	if resp.RoundingAdjustment != 50 {
		t.Errorf("expected rounding adjustment 50, got %d", resp.RoundingAdjustment)
	}
	if resp.AdvanceRequired != 0 {
		t.Errorf("expected advance required 0, got %d", resp.AdvanceRequired)
	}
	if resp.AmountDue != 9000 {
		t.Errorf("expected amount due 9000, got %d", resp.AmountDue)
	}
	if resp.OrderStatus != OrderStatusPendingConfirmation {
		t.Errorf("expected status pending_confirmation, got %s", resp.OrderStatus)
	}
	if !strings.HasPrefix(resp.OrderNumber, "TM-") {
		t.Errorf("expected TM- order number prefix, got %s", resp.OrderNumber)
	}
}

func TestCreateOrderPreorderRequiresAdvance(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Preorder Tee", 700)
	cr.addVariant("var-1", "prod-1", "M", "White", nil, 0)
	dr.addDrop("drop-1", "DROP-001", "live", "cod_remaining_allowed", intPtr(250))
	dr.addPreorderVariant("drop-1", "prod-1", "var-1", 700, 250)

	issuer := &recordingDocumentIssuer{}
	svc := NewService(repo, cr, dr, newFakeCustomerReader(), &fakeTransactionRunner{repo: repo, catalogReader: cr, dropReader: dr, documentIssuer: issuer})

	req := CreateOrderRequest{
		CustomerName:     "Ahmed",
		CustomerPhoneRaw: "+8801812345678",
		DeliveryAddress:  "Chittagong",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypePreorder,
		DeliveryCharge:   100,
		PaymentPlan:      PaymentPlanAdvanceThenCOD,
		Items: []CreateOrderItemRequest{
			{
				ProductID: "prod-1",
				VariantID: "var-1",
				DropID:    "drop-1",
				Quantity:  2,
			},
		},
	}

	resp, err := svc.CreateOrder(t.Context(), req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if resp.AdvanceRequired != 500 { // 250 * 2
		t.Errorf("expected advance required 500, got %d", resp.AdvanceRequired)
	}
	if resp.Total != 9400 { // 1400 + 8000
		t.Errorf("expected total 9400, got %d", resp.Total)
	}
	if issuer.invoices != 1 {
		t.Fatalf("expected admin preorder creation to issue one invoice, got %d", issuer.invoices)
	}
	if _, err := svc.UpdateOrder(t.Context(), resp.ID, UpdateOrderRequest{CustomerName: strPtr("Changed after invoice")}); !errors.Is(err, ErrOrderNotModifiable) {
		t.Fatalf("expected invoiced preorder commercial update to be blocked, got %v", err)
	}
}

func TestCustomerOrderDetailPreservesPreorderPaymentTerms(t *testing.T) {
	response := &OrderResponse{ID: "order-1", OrderType: OrderTypePreorder, AdvanceRequired: 25000, AmountDue: 75000, CouponShippingDiscount: 8000, RoundingAdjustment: -50, PrimaryPaymentMethod: PaymentMethodManualBKash, RemainingPaymentMethod: PaymentMethodCOD}
	detail := ToCustomerOrderDetailResponse(response)
	if detail.AdvanceRequired != 25000 || detail.CouponShippingDiscount != 8000 || detail.RoundingAdjustment != -50 || detail.PrimaryPaymentMethod != PaymentMethodManualBKash || detail.RemainingPaymentMethod != PaymentMethodCOD {
		t.Fatalf("customer detail lost preorder financial terms: %#v", detail)
	}
}

func TestCreatePreorderCheckoutUsesAuthenticatedCustomerAndDropTerms(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()
	cr.addProduct("prod-1", "Campaign Tee", 100000)
	cr.addVariant("var-1", "prod-1", "M", "Black", nil, 0)
	dr.addDrop("drop-1", "DROP-001", "live", "cod_remaining_allowed", intPtr(50000))
	dr.addPreorderVariant("drop-1", "prod-1", "var-1", 120000, 50000)
	svc := testNewService(repo, cr, dr)

	request := CreatePreorderCheckoutRequest{
		CustomerName:         "Updated Customer Name",
		CustomerEmail:        "updated@example.com",
		DeliveryAddress:      "Banani, Dhaka",
		District:             "Dhaka",
		DeliveryZone:         DeliveryZoneInsideDhaka,
		PrimaryPaymentMethod: PaymentMethodManualBKash,
		Items: []CreateOrderItemRequest{{
			ProductID: "prod-1", VariantID: "var-1", DropID: "drop-1", Quantity: 1,
		}},
	}
	disabled := false
	repo.manualPaymentEnabled = &disabled
	if _, err := svc.CreatePreorderCheckout(t.Context(), "cust-1", "preorder-disabled-method", request); !errors.Is(err, ErrPaymentMethodUnavailable) {
		t.Fatalf("expected disabled payment method rejection, got %v", err)
	}
	if len(repo.orders) != 0 {
		t.Fatalf("disabled method must not create an order")
	}
	disabled = true
	resp, err := svc.CreatePreorderCheckout(t.Context(), "cust-1", "preorder-checkout-1", request)
	if err != nil {
		t.Fatalf("creating preorder checkout: %v", err)
	}
	if resp.CustomerID == nil || *resp.CustomerID != "cust-1" {
		t.Fatalf("expected authenticated customer, got %#v", resp.CustomerID)
	}
	if resp.CustomerPhoneNormalized != "+8801712345678" {
		t.Fatalf("expected authenticated phone, got %s", resp.CustomerPhoneNormalized)
	}
	if resp.OrderType != OrderTypePreorder || resp.AdvanceRequired != 50000 {
		t.Fatalf("expected preorder with backend advance, got %#v", resp)
	}
	if resp.PaymentPlan != PaymentPlanAdvanceThenCOD || resp.RemainingPaymentMethod != PaymentMethodCOD {
		t.Fatalf("expected server-selected COD remainder plan, got %s / %s", resp.PaymentPlan, resp.RemainingPaymentMethod)
	}
	if resp.CustomerName != request.CustomerName || resp.CustomerEmail != request.CustomerEmail {
		t.Fatalf("expected checkout contact snapshot, got %s / %s", resp.CustomerName, resp.CustomerEmail)
	}
	retried, err := svc.CreatePreorderCheckout(t.Context(), "cust-1", "preorder-checkout-1", request)
	if err != nil {
		t.Fatalf("retrying preorder checkout: %v", err)
	}
	if retried.ID != resp.ID || len(repo.orders) != 1 {
		t.Fatalf("expected idempotent retry, got order %s with %d persisted orders", retried.ID, len(repo.orders))
	}
}

func TestPreorderQuoteMatchesCreatedCommercialSnapshot(t *testing.T) {
	setup := func() (*fakeRepository, *fakeCatalogReader, *fakeDropReader) {
		repo := newFakeRepository()
		catalogReader := newFakeCatalogReader()
		dropReader := newFakeDropReader()
		catalogReader.addProduct("prod-quote", "Quoted Product", 100000)
		catalogReader.addVariant("var-quote", "prod-quote", "L", "Black", nil, 0)
		dropReader.addDrop("drop-quote", "DROP-Q", "live", "advance_required", intPtr(40000))
		dropReader.drops["drop-quote"].Name = "Quote Campaign"
		dropReader.drops["drop-quote"].Slug = "quote-campaign"
		closeAt := time.Now().UTC().Add(time.Hour)
		deliveryStart := closeAt.Add(7 * 24 * time.Hour)
		deliveryEnd := deliveryStart.Add(3 * 24 * time.Hour)
		dropReader.drops["drop-quote"].ClosesAt = &closeAt
		dropReader.drops["drop-quote"].EstimatedDeliveryStart = &deliveryStart
		dropReader.drops["drop-quote"].EstimatedDeliveryEnd = &deliveryEnd
		dropReader.addPreorderVariant("drop-quote", "prod-quote", "var-quote", 120000, 40000)
		return repo, catalogReader, dropReader
	}
	request := CreatePreorderCheckoutRequest{
		DeliveryAddress: "Dhaka", District: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka,
		PrimaryPaymentMethod: PaymentMethodManualBKash,
		Items:                []CreateOrderItemRequest{{ProductID: "prod-quote", VariantID: "var-quote", DropID: "drop-quote", Quantity: 2}},
	}
	quoteRepo, quoteCatalog, quoteDrops := setup()
	quote, err := testNewService(quoteRepo, quoteCatalog, quoteDrops).QuotePreorder(t.Context(), "cust-1", request)
	if err != nil {
		t.Fatal(err)
	}
	if len(quoteRepo.orders) != 0 || quoteRepo.orderNums != 0 {
		t.Fatalf("quote must not persist orders or consume order numbers: orders=%d numbers=%d", len(quoteRepo.orders), quoteRepo.orderNums)
	}
	createRepo, createCatalog, createDrops := setup()
	created, err := testNewService(createRepo, createCatalog, createDrops).CreatePreorderCheckout(t.Context(), "cust-1", "quote-parity", request)
	if err != nil {
		t.Fatal(err)
	}
	if quote.Subtotal != created.Subtotal || quote.DeliveryCharge != created.DeliveryCharge || quote.Total != created.Total || quote.RequiredAdvance != created.AdvanceRequired || quote.AmountDueNow != created.AdvanceRequired {
		t.Fatalf("quote/create mismatch: quote=%#v created=%#v", quote, created)
	}
	if quote.DropName != "Quote Campaign" || quote.DropSlug != "quote-campaign" || quote.ClosesAt == nil || quote.EstimatedDeliveryStart == nil || quote.EstimatedDeliveryEnd == nil {
		t.Fatalf("quote lost campaign promise: %#v", quote)
	}
}

func TestPreorderQuoteRejectsInvalidCampaignInputsWithoutWriting(t *testing.T) {
	newQuoteFixture := func() (*fakeRepository, *fakeCatalogReader, *fakeDropReader, CreatePreorderCheckoutRequest) {
		repo := newFakeRepository()
		catalogReader := newFakeCatalogReader()
		dropReader := newFakeDropReader()
		catalogReader.addProduct("prod-1", "Campaign Product", 100000)
		catalogReader.addVariant("var-1", "prod-1", "L", "Black", nil, 0)
		dropReader.addDrop("drop-1", "DROP-1", "live", "advance_required", intPtr(40000))
		dropReader.addPreorderVariant("drop-1", "prod-1", "var-1", 120000, 40000)
		request := CreatePreorderCheckoutRequest{
			DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka,
			PrimaryPaymentMethod: PaymentMethodManualBKash,
			Items:                []CreateOrderItemRequest{{ProductID: "prod-1", VariantID: "var-1", DropID: "drop-1", Quantity: 1}},
		}
		return repo, catalogReader, dropReader, request
	}

	tests := []struct {
		name string
		want error
		edit func(*fakeCatalogReader, *fakeDropReader, *CreatePreorderCheckoutRequest)
	}{
		{name: "closed drop", want: ErrDropNotLive, edit: func(_ *fakeCatalogReader, drops *fakeDropReader, _ *CreatePreorderCheckoutRequest) {
			closed := time.Now().UTC().Add(-time.Second)
			drops.drops["drop-1"].ClosesAt = &closed
		}},
		{name: "invalid variant", want: ErrProductNotFound, edit: func(_ *fakeCatalogReader, _ *fakeDropReader, request *CreatePreorderCheckoutRequest) {
			request.Items[0].VariantID = "not-selected"
		}},
		{name: "mixed drops", want: ErrMixedDrops, edit: func(catalog *fakeCatalogReader, drops *fakeDropReader, request *CreatePreorderCheckoutRequest) {
			catalog.addProduct("prod-2", "Other Campaign Product", 90000)
			catalog.addVariant("var-2", "prod-2", "M", "Blue", nil, 0)
			drops.addDrop("drop-2", "DROP-2", "live", "advance_required", intPtr(30000))
			drops.addPreorderVariant("drop-2", "prod-2", "var-2", 110000, 30000)
			request.Items = append(request.Items, CreateOrderItemRequest{ProductID: "prod-2", VariantID: "var-2", DropID: "drop-2", Quantity: 1})
		}},
		{name: "ineligible coupon", want: ErrCouponNotEligible, edit: func(_ *fakeCatalogReader, _ *fakeDropReader, request *CreatePreorderCheckoutRequest) {
			request.CouponCode = "NOPE"
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			repo, catalogReader, dropReader, request := newQuoteFixture()
			test.edit(catalogReader, dropReader, &request)
			_, err := testNewService(repo, catalogReader, dropReader).QuotePreorder(t.Context(), "cust-1", request)
			if !errors.Is(err, test.want) {
				t.Fatalf("expected %v, got %v", test.want, err)
			}
			if len(repo.orders) != 0 || repo.orderNums != 0 {
				t.Fatalf("rejected quote wrote state: orders=%d numbers=%d", len(repo.orders), repo.orderNums)
			}
		})
	}
}

func TestCreatePreorderCheckoutRejectsExpiredLiveDrop(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()
	cr.addProduct("prod-1", "Campaign Tee", 100000)
	cr.addVariant("var-1", "prod-1", "M", "Black", nil, 0)
	dr.addDrop("drop-1", "DROP-001", "live", "advance_required", intPtr(50000))
	closed := time.Now().UTC().Add(-time.Minute)
	dr.drops["drop-1"].ClosesAt = &closed
	dr.addPreorderVariant("drop-1", "prod-1", "var-1", 120000, 50000)

	_, err := testNewService(repo, cr, dr).CreatePreorderCheckout(
		t.Context(), "cust-1", "expired-drop-checkout",
		CreatePreorderCheckoutRequest{
			DeliveryAddress: "Banani, Dhaka", DeliveryZone: DeliveryZoneInsideDhaka,
			PrimaryPaymentMethod: PaymentMethodManualBKash,
			Items: []CreateOrderItemRequest{{
				ProductID: "prod-1", VariantID: "var-1", DropID: "drop-1", Quantity: 1,
			}},
		},
	)
	if !errors.Is(err, ErrDropNotLive) {
		t.Fatalf("expected expired drop rejection, got %v", err)
	}
}

func TestCreateOrderEnforcesDropPaymentRules(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "Preorder Tee", 700)
	cr.addVariant("var-1", "prod-1", "M", "White", nil, 0)

	dr.addDrop("drop-full", "DROP-FULL", "live", "full_payment", intPtr(700))
	dr.addDrop("drop-advance", "DROP-ADVANCE", "live", "advance_required", intPtr(200))
	dr.addDrop("drop-cod", "DROP-COD", "live", "cod_remaining_allowed", intPtr(200))

	svc := testNewService(repo, cr, dr)

	// 1. full_payment drop with advance_then_cod plan -> should fail
	req1 := CreateOrderRequest{
		CustomerName:     "Ahmed",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypePreorder,
		PaymentPlan:      PaymentPlanAdvanceThenCOD,
		Items: []CreateOrderItemRequest{
			{
				ProductID: "prod-1",
				VariantID: "var-1",
				DropID:    "drop-full",
				Quantity:  1,
			},
		},
	}
	_, err := svc.CreateOrder(t.Context(), req1)
	if !errors.Is(err, ErrInvalidPaymentPlanForDrop) {
		t.Errorf("expected ErrInvalidPaymentPlanForDrop, got %v", err)
	}

	// 2. advance_required drop with cod_only plan -> should fail
	req2 := CreateOrderRequest{
		CustomerName:     "Ahmed",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypePreorder,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{
				ProductID: "prod-1",
				VariantID: "var-1",
				DropID:    "drop-advance",
				Quantity:  1,
			},
		},
	}
	_, err = svc.CreateOrder(t.Context(), req2)
	if !errors.Is(err, ErrInvalidPaymentPlanForDrop) {
		t.Errorf("expected ErrInvalidPaymentPlanForDrop, got %v", err)
	}

	// 3. cod_remaining_allowed drop with cod_only plan -> should fail
	req3 := CreateOrderRequest{
		CustomerName:     "Ahmed",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypePreorder,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{
				ProductID: "prod-1",
				VariantID: "var-1",
				DropID:    "drop-cod",
				Quantity:  1,
			},
		},
	}
	_, err = svc.CreateOrder(t.Context(), req3)
	if !errors.Is(err, ErrInvalidPaymentPlanForDrop) {
		t.Errorf("expected ErrInvalidPaymentPlanForDrop, got %v", err)
	}

	// 4. full_payment drop with full_prepaid plan -> should succeed
	req4 := CreateOrderRequest{
		CustomerName:     "Ahmed",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypePreorder,
		PaymentPlan:      PaymentPlanFullPrepaid,
		Items: []CreateOrderItemRequest{
			{
				ProductID: "prod-1",
				VariantID: "var-1",
				DropID:    "drop-full",
				Quantity:  1,
			},
		},
	}
	_, err = svc.CreateOrder(t.Context(), req4)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCreateOrderRejectsMixedFulfillmentTypes(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "Tee 1", 500)
	cr.addProduct("prod-2", "Tee 2", 700)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)
	cr.addVariant("var-2", "prod-2", "M", "White", nil, 10)
	dr.addDrop("drop-1", "DROP-001", "live", "advance_required", intPtr(200))

	svc := testNewService(repo, cr, dr)

	req := CreateOrderRequest{
		CustomerName:     "Test",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeManual,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{
				ProductID: "prod-1",
				VariantID: "var-1", // ready stock
				Quantity:  1,
			},
			{
				ProductID: "prod-2",
				VariantID: "var-2",
				DropID:    "drop-1", // preorder
				Quantity:  1,
			},
		},
	}

	_, err := svc.CreateOrder(t.Context(), req)
	if err != ErrMixedFulfillmentTypes {
		t.Errorf("expected ErrMixedFulfillmentTypes, got %v", err)
	}
}

func TestCreateOrderRejectsMixedDrops(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "Tee 1", 500)
	cr.addProduct("prod-2", "Tee 2", 700)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)
	cr.addVariant("var-2", "prod-2", "M", "White", nil, 10)
	dr.addDrop("drop-1", "DROP-001", "live", "advance_required", intPtr(200))
	dr.addDrop("drop-2", "DROP-002", "live", "advance_required", intPtr(200))

	svc := testNewService(repo, cr, dr)

	req := CreateOrderRequest{
		CustomerName:     "Test",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypePreorder,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{
				ProductID: "prod-1",
				VariantID: "var-1",
				DropID:    "drop-1",
				Quantity:  1,
			},
			{
				ProductID: "prod-2",
				VariantID: "var-2",
				DropID:    "drop-2",
				Quantity:  1,
			},
		},
	}

	_, err := svc.CreateOrder(t.Context(), req)
	if err != ErrMixedDrops {
		t.Errorf("expected ErrMixedDrops, got %v", err)
	}
}

func TestCreateOrderRejectsInvalidPhoneNumber(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	svc := testNewService(repo, cr, dr)

	req := CreateOrderRequest{
		CustomerName:     "Invalid Phone",
		CustomerPhoneRaw: "12345", // too short
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeReadyStock,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 1},
		},
	}

	_, err := svc.CreateOrder(t.Context(), req)
	if err != ErrInvalidPhoneNumber {
		t.Errorf("expected ErrInvalidPhoneNumber, got %v", err)
	}
}

/* Legacy product_variants counter mutation tests. Reservation behavior now
lives in the inventory-ledger lifecycle integration suite. */
/*
func TestUpdateOrderStatusReservations(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "Stock Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)

	req := CreateOrderRequest{
		CustomerName:     "Proshanta",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeReadyStock,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 3},
		},
	}

	resp, _ := svc.CreateOrder(t.Context(), req)

	// Verify stock is not reserved yet
	if cr.reserved["var-1"] != 0 {
		t.Errorf("expected reserved 0, got %d", cr.reserved["var-1"])
	}

	// Transition to confirmed
	_, err := svc.UpdateOrderStatus(t.Context(), resp.ID, UpdateOrderStatusRequest{
		Status: OrderStatusConfirmed,
	})
	if err != nil {
		t.Fatalf("unexpected confirmation error: %v", err)
	}

	// Verify stock is now reserved
	if cr.reserved["var-1"] != 3 {
		t.Errorf("expected reserved 3, got %d", cr.reserved["var-1"])
	}

	// Cancel the order
	_, err = svc.UpdateOrderStatus(t.Context(), resp.ID, UpdateOrderStatusRequest{
		Status: OrderStatusCancelled,
	})
	if err != nil {
		t.Fatalf("unexpected cancellation error: %v", err)
	}

	// Verify stock is released
	if cr.reserved["var-1"] != 0 {
		t.Errorf("expected reserved 0, got %d", cr.reserved["var-1"])
	}
}

func TestShippingReadyStockOrderConsumesItsReservation(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()
	cr.addProduct("prod-1", "Stock Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)
	svc := testNewService(repo, cr, dr)

	created, err := svc.CreateOrder(t.Context(), CreateOrderRequest{
		CustomerName: "Proshanta", CustomerPhoneRaw: "01712345678",
		DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka,
		OrderType: OrderTypeReadyStock, PaymentPlan: PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{{ProductID: "prod-1", VariantID: "var-1", Quantity: 3}},
	})
	if err != nil {
		t.Fatalf("create order: %v", err)
	}
	for _, status := range []string{OrderStatusConfirmed, OrderStatusProcessing, OrderStatusReadyToShip, OrderStatusShipped} {
		if _, err := svc.UpdateOrderStatus(t.Context(), created.ID, UpdateOrderStatusRequest{Status: status}); err != nil {
			t.Fatalf("transition to %s: %v", status, err)
		}
	}
	if cr.stock["var-1"] != 7 || cr.reserved["var-1"] != 0 {
		t.Fatalf("expected shipped stock/reserved 7/0, got %d/%d", cr.stock["var-1"], cr.reserved["var-1"])
	}
	if _, err := svc.UpdateOrderStatus(t.Context(), created.ID, UpdateOrderStatusRequest{Status: OrderStatusCancelled}); !errors.Is(err, ErrInvalidOrderTransition) {
		t.Fatalf("expected shipped order cancellation to be rejected, got %v", err)
	}
}

func TestUpdateOrderStatusFailsDueToStockOut(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "Low Stock Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 2) // stock is 2

	svc := testNewService(repo, cr, dr)

	req := CreateOrderRequest{
		CustomerName:     "Ahmed",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeReadyStock,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 5}, // requests 5
		},
	}

	resp, _ := svc.CreateOrder(t.Context(), req)

	_, err := svc.UpdateOrderStatus(t.Context(), resp.ID, UpdateOrderStatusRequest{
		Status: OrderStatusConfirmed,
	})
	if err != ErrInsufficientStock {
		t.Errorf("expected ErrInsufficientStock, got %v", err)
	}
}

func TestUpdateOrderStatusRollsBackReservedStockOnPartialFailure(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "BDT Classic Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10) // sufficient stock
	cr.addVariant("var-2", "prod-1", "M", "Black", nil, 2)  // insufficient stock for requested 5

	svc := testNewService(repo, cr, dr)

	req := CreateOrderRequest{
		CustomerName:     "Ahmed",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeReadyStock,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 3},
			{ProductID: "prod-1", VariantID: "var-2", Quantity: 5},
		},
	}

	resp, err := svc.CreateOrder(t.Context(), req)
	if err != nil {
		t.Fatalf("unexpected order creation error: %v", err)
	}

	_, err = svc.UpdateOrderStatus(t.Context(), resp.ID, UpdateOrderStatusRequest{
		Status: OrderStatusConfirmed,
	})
	if !errors.Is(err, ErrInsufficientStock) {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}

	// Verify that stock was not reserved / was rolled back for all variants
	if cr.reserved["var-1"] != 0 {
		t.Errorf("expected reserved stock for var-1 to be 0 after rollback, got %d", cr.reserved["var-1"])
	}
	if cr.reserved["var-2"] != 0 {
		t.Errorf("expected reserved stock for var-2 to be 0, got %d", cr.reserved["var-2"])
	}

	// Verify order status in DB remains pending_confirmation and unpaid
	dbOrder, err := repo.FindOrderByID(t.Context(), resp.ID)
	if err != nil {
		t.Fatalf("failed to find order in DB: %v", err)
	}
	if dbOrder.OrderStatus != OrderStatusPendingConfirmation {
		t.Errorf("expected order status in DB to remain pending_confirmation, got %s", dbOrder.OrderStatus)
	}
	if dbOrder.PaymentStatus != PaymentStatusUnpaid {
		t.Errorf("expected payment status in DB to remain unpaid, got %s", dbOrder.PaymentStatus)
	}
}
*/

func TestUpdateOrderPaymentStatusCalculations(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "Tee", 50000)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)

	req := CreateOrderRequest{
		CustomerName:     "Ahmed",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeReadyStock,
		PaymentPlan:      PaymentPlanAdvanceThenCOD,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 1},
		},
	}

	resp, _ := svc.CreateOrder(t.Context(), req)

	if resp.AmountDue != 58000 {
		t.Errorf("expected initial amount due 58000, got %d", resp.AmountDue)
	}

	// Transition to advance_paid
	resp2, err := svc.UpdateOrderPaymentStatus(t.Context(), resp.ID, UpdatePaymentStatusRequest{
		Status: PaymentStatusAdvancePaid,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp2.AmountDue != 38000 { // 58000 - 20000 poisha (৳200 default advance)
		t.Errorf("expected amount due after advance 38000, got %d", resp2.AmountDue)
	}

	// Transition to paid
	resp3, err := svc.UpdateOrderPaymentStatus(t.Context(), resp.ID, UpdatePaymentStatusRequest{
		Status: PaymentStatusPaid,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp3.AmountDue != 0 {
		t.Errorf("expected amount due after full payment 0, got %d", resp3.AmountDue)
	}
}

func TestUpdateOrderPendingOnly(t *testing.T) {
	repo := newFakeRepository()
	cr := newFakeCatalogReader()
	dr := newFakeDropReader()

	cr.addProduct("prod-1", "Tee", 500)
	cr.addVariant("var-1", "prod-1", "L", "Black", nil, 10)

	svc := testNewService(repo, cr, dr)

	req := CreateOrderRequest{
		CustomerName:     "Proshanta",
		CustomerPhoneRaw: "01712345678",
		DeliveryAddress:  "Dhaka",
		DeliveryZone:     DeliveryZoneInsideDhaka,
		OrderType:        OrderTypeReadyStock,
		PaymentPlan:      PaymentPlanCODOnly,
		Items: []CreateOrderItemRequest{
			{ProductID: "prod-1", VariantID: "var-1", Quantity: 1},
		},
	}

	resp, _ := svc.CreateOrder(t.Context(), req)

	// Update details
	updated, err := svc.UpdateOrder(t.Context(), resp.ID, UpdateOrderRequest{
		CustomerName: strPtr("New Name"),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if updated.CustomerName != "New Name" {
		t.Errorf("expected customer name New Name, got %s", updated.CustomerName)
	}

	// Simulate the lifecycle-owned confirmed state; this service only permits
	// editing pending orders.
	repo.orders[resp.ID].OrderStatus = OrderStatusConfirmed

	// Update details should fail now
	_, err = svc.UpdateOrder(t.Context(), resp.ID, UpdateOrderRequest{
		CustomerName: strPtr("Another Name"),
	})
	if err != ErrOrderNotModifiable {
		t.Errorf("expected ErrOrderNotModifiable, got %v", err)
	}
}
