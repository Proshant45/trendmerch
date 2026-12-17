package documents

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRenderInvoicePreservesFinancialSnapshot(t *testing.T) {
	snapshot, err := json.Marshal(InvoiceSnapshot{
		Kind: TypeInvoice, OrderNumber: "TM-260714-0001", OrderType: "preorder",
		Issuer:           IssuerSnapshot{TradingName: "TrendMerch", Address: "Dhaka", Phone: "+8801700000000"},
		Customer:         CustomerSnapshot{Name: "Customer", Phone: "+8801712345678", BillingAddress: "Banani, Dhaka"},
		Lines:            []LineSnapshot{{ProductName: "Culture Tee", VariantLabel: "Black / M", SKU: "CT-BLK-M", Quantity: 2, UnitPrice: 50000, LineTotal: 100000}},
		Totals:           TotalsSnapshot{Subtotal: 100000, DeliveryCharge: 8000, Total: 108000, Due: 108000},
		PaymentSchedule:  PaymentScheduleSnapshot{PaymentPlan: "advance_then_manual", AdvanceRequired: 30000, RemainingBalance: 78000},
		PricesIncludeVAT: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	document := &Document{DocumentNumber: "TM-INV-2026-000001", DocumentType: TypeInvoice, Status: StatusDue, Currency: "BDT", Amount: 108000, Snapshot: snapshot, ContentHash: "abc123", TemplateVersion: TemplateVersion, IssuedAt: time.Date(2026, 7, 14, 8, 30, 0, 0, time.UTC)}

	html, err := RenderHTML(document)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"TM-INV-2026-000001", "Culture Tee", "CT-BLK-M", "BDT 1,080.00", "Required advance", "commercial invoice, not a VAT invoice"} {
		if !strings.Contains(string(html), expected) {
			t.Fatalf("HTML missing %q", expected)
		}
	}
	pdf, err := RenderPDF(document)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4")) || !bytes.Contains(pdf, []byte("TM-INV-2026-000001")) {
		t.Fatalf("expected a PDF containing the document number")
	}
}

func TestRenderReceiptStatesPaymentWithoutClaimingOrderSettlement(t *testing.T) {
	snapshot, err := json.Marshal(PaymentSnapshot{Kind: TypeReceipt, OrderNumber: "TM-260714-0002", InvoiceNumber: "TM-INV-2026-000002", Issuer: IssuerSnapshot{TradingName: "TrendMerch"}, Customer: CustomerSnapshot{Name: "Customer"}, Amount: 30000, Method: "bkash_manual", ExternalReference: "TX123", Purpose: "preorder advance", TotalPaid: 30000, RemainingBalance: 78000})
	if err != nil {
		t.Fatal(err)
	}
	document := &Document{DocumentNumber: "TM-RCP-2026-000001", DocumentType: TypeReceipt, Status: StatusIssued, Snapshot: snapshot, TemplateVersion: TemplateVersion, IssuedAt: time.Now()}
	html, err := RenderHTML(document)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"preorder advance", "TX123", "BDT 300.00", "BDT 780.00"} {
		if !strings.Contains(string(html), expected) {
			t.Fatalf("receipt missing %q", expected)
		}
	}
}

func TestMoneyFormattingPreservesNegativeAdjustments(t *testing.T) {
	if got := formatMoney(-50); got != "-BDT 0.50" {
		t.Fatalf("formatMoney(-50) = %q", got)
	}
}

func TestRenderRefundReceiptUsesOutgoingPaymentLanguage(t *testing.T) {
	snapshot, err := json.Marshal(PaymentSnapshot{Kind: TypeRefundReceipt, OrderNumber: "TM-260714-0003", Issuer: IssuerSnapshot{TradingName: "TrendMerch"}, Customer: CustomerSnapshot{Name: "Customer"}, Amount: 10000, Method: "manual", Purpose: "refund"})
	if err != nil {
		t.Fatal(err)
	}
	document := &Document{DocumentNumber: "TM-RFR-2026-000001", DocumentType: TypeRefundReceipt, Status: StatusIssued, Snapshot: snapshot, IssuedAt: time.Now()}
	html, err := RenderHTML(document)
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"Refunded by", "Paid to", "Refund amount"} {
		if !strings.Contains(string(html), expected) {
			t.Fatalf("refund receipt missing %q", expected)
		}
	}
}

func TestSimplePDFPaginatesWithoutDroppingLines(t *testing.T) {
	lines := make([]string, 100)
	for index := range lines {
		lines[index] = fmt.Sprintf("Line %03d", index)
	}
	pdf := simplePDF(lines)
	if pages := bytes.Count(pdf, []byte("/Type /Page ")); pages != 3 {
		t.Fatalf("expected 3 PDF pages, got %d", pages)
	}
	if !bytes.Contains(pdf, []byte("Line 099")) {
		t.Fatal("last line was dropped from paginated PDF")
	}
}

func TestStyledInvoicePDFPaginatesWithoutDroppingItems(t *testing.T) {
	lines := make([]LineSnapshot, 30)
	for index := range lines {
		lines[index] = LineSnapshot{ProductName: fmt.Sprintf("Product line %02d", index), Quantity: 1, UnitPrice: 10000, LineTotal: 10000}
	}
	snapshot, err := json.Marshal(InvoiceSnapshot{Kind: TypeInvoice, OrderNumber: "TM-MULTIPAGE", OrderType: "ready_stock", Issuer: IssuerSnapshot{TradingName: "TrendMerch"}, Customer: CustomerSnapshot{Name: "Customer"}, Lines: lines, Totals: TotalsSnapshot{Subtotal: 300000, Total: 300000, Due: 300000}})
	if err != nil {
		t.Fatal(err)
	}
	document := &Document{DocumentNumber: "TM-INV-2026-000099", DocumentType: TypeInvoice, Status: StatusDue, Snapshot: snapshot, IssuedAt: time.Now()}
	pdf, err := RenderPDF(document)
	if err != nil {
		t.Fatal(err)
	}
	if pages := bytes.Count(pdf, []byte("/Type /Page ")); pages < 2 {
		t.Fatalf("expected a multi-page styled PDF, got %d page", pages)
	}
	if !bytes.Contains(pdf, []byte("Product line 29")) {
		t.Fatal("last invoice item was dropped")
	}
}

func TestReadyStockInvoiceCouponRenderedOnce(t *testing.T) {
	for _, discount := range []int{0, 10000} {
		snapshot, err := json.Marshal(InvoiceSnapshot{Kind: TypeInvoice, OrderType: "ready_stock", Totals: TotalsSnapshot{Subtotal: 55000, DeliveryCharge: 8000, Discount: discount, CouponDiscount: 10000, Total: 53000}})
		if err != nil {
			t.Fatal(err)
		}
		doc := &Document{DocumentType: TypeInvoice, Snapshot: snapshot, IssuedAt: time.Now()}
		for _, render := range []func(*Document) ([]byte, error){RenderHTML, RenderPDF} {
			out, err := render(doc)
			if err != nil || bytes.Count(out, []byte("BDT 100.00")) != 1 || !bytes.Contains(out, []byte("BDT 530.00")) || !bytes.Contains(out, []byte("Coupon")) {
				t.Fatalf("coupon breakdown discount=%d: %v", discount, err)
			}
		}
	}
}
