package documents

import (
	"bytes"
	"encoding/json"
	"fmt"
	"html/template"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type renderData struct {
	Document *Document
	Title    string
	Invoice  *InvoiceSnapshot
	Payment  *PaymentSnapshot
	Credit   *CreditSnapshot
}

func renderDocumentData(document *Document) (*renderData, error) {
	data := &renderData{Document: document, Title: documentTitle(document.DocumentType)}
	switch document.DocumentType {
	case TypeInvoice:
		data.Invoice = &InvoiceSnapshot{}
		if err := json.Unmarshal(document.Snapshot, data.Invoice); err != nil {
			return nil, err
		}
		// Original ready-stock snapshots could store one coupon twice.
		// Normalize the display copy only, preserving the issued JSON and hash.
		data.Invoice.normalizeDiscount()
	case TypeReceipt, TypeRefundReceipt:
		data.Payment = &PaymentSnapshot{}
		if err := json.Unmarshal(document.Snapshot, data.Payment); err != nil {
			return nil, err
		}
	case TypeCreditNote:
		data.Credit = &CreditSnapshot{}
		if err := json.Unmarshal(document.Snapshot, data.Credit); err != nil {
			return nil, err
		}
	}
	return data, nil
}

func documentTitle(documentType string) string {
	switch documentType {
	case TypeInvoice:
		return "Invoice"
	case TypeReceipt:
		return "Receipt"
	case TypeCreditNote:
		return "Credit Note"
	case TypeRefundReceipt:
		return "Refund Receipt"
	default:
		return strings.ReplaceAll(documentType, "_", " ")
	}
}

var documentTemplate = template.Must(template.New("document").Funcs(template.FuncMap{
	"money": formatMoney,
	"date": func(value time.Time) string {
		location, _ := time.LoadLocation("Asia/Dhaka")
		return value.In(location).Format("02 Jan 2006, 03:04 PM")
	},
}).Parse(`<!doctype html><html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>{{.Document.DocumentNumber}}</title><style>
@page{size:A4;margin:18mm}*{box-sizing:border-box}body{margin:0;color:#202020;background:#fff;font:14px/1.5 Arial,sans-serif}.page{max-width:820px;margin:auto}.top{display:flex;justify-content:space-between;gap:32px;border-bottom:2px solid #202020;padding-bottom:24px}.title{font-size:30px;line-height:1.1;margin:0 0 8px}.number{font:600 13px monospace}.status{display:inline-block;margin-top:12px;padding:5px 9px;border:1px solid #202020;border-radius:6px;font-size:12px;font-weight:700;text-transform:uppercase}.meta{text-align:right}.columns{display:grid;grid-template-columns:1fr 1fr;gap:32px;margin:28px 0}.label{color:#666;font-size:11px;font-weight:700;text-transform:uppercase;letter-spacing:.04em}.name{font-size:16px;font-weight:700;margin:4px 0}.muted{color:#5f5f5f}table{width:100%;border-collapse:collapse;margin-top:24px}th,td{padding:10px 8px;border-bottom:1px solid #e8e8e8;text-align:left}th{font-size:11px;text-transform:uppercase}.num{text-align:right;font-variant-numeric:tabular-nums}.totals{width:min(100%,360px);margin:24px 0 0 auto}.row{display:flex;justify-content:space-between;padding:5px 0}.grand{border-top:2px solid #202020;margin-top:8px;padding-top:10px;font-size:17px;font-weight:700}.note{margin-top:32px;padding:14px;background:#f7f7f7;border-radius:8px}.footer{margin-top:48px;border-top:1px solid #e8e8e8;padding-top:12px;color:#666;font-size:11px}@media(max-width:600px){.top{display:block}.meta{text-align:left;margin-top:20px}.columns{grid-template-columns:1fr}.page{padding:20px}table{font-size:12px}}
</style></head><body><main class="page"><header class="top"><div><h1 class="title">{{.Title}}</h1><div class="number">{{.Document.DocumentNumber}}</div><span class="status">{{.Document.Status}}</span></div><div class="meta"><div class="label">Issued</div><div>{{date .Document.IssuedAt}}</div><div class="label" style="margin-top:10px">Currency</div><div>BDT</div></div></header>
{{if .Invoice}}<section class="columns"><div><div class="label">Issued by</div><div class="name">{{.Invoice.Issuer.TradingName}}</div><div>{{.Invoice.Issuer.Address}}</div><div>{{.Invoice.Issuer.Phone}}</div><div>{{.Invoice.Issuer.Email}}</div></div><div><div class="label">Bill to</div><div class="name">{{.Invoice.Customer.Name}}</div><div>{{.Invoice.Customer.BillingAddress}}</div><div>{{.Invoice.Customer.Phone}}</div><div>{{.Invoice.Customer.Email}}</div></div></section><div class="label">Order {{.Invoice.OrderNumber}} · {{.Invoice.OrderType}}</div><table><thead><tr><th>Item</th><th>SKU</th><th class="num">Qty</th><th class="num">Unit price</th><th class="num">Total</th></tr></thead><tbody>{{range .Invoice.Lines}}<tr><td><strong>{{.ProductName}}</strong>{{if .VariantLabel}}<br><span class="muted">{{.VariantLabel}}</span>{{end}}</td><td>{{.SKU}}</td><td class="num">{{.Quantity}}</td><td class="num">{{money .UnitPrice}}</td><td class="num">{{money .LineTotal}}</td></tr>{{end}}</tbody></table><section class="totals"><div class="row"><span>Subtotal</span><span>{{money .Invoice.Totals.Subtotal}}</span></div>{{if .Invoice.Totals.Discount}}<div class="row"><span>Discount</span><span>−{{money .Invoice.Totals.Discount}}</span></div>{{end}}{{if .Invoice.Totals.CouponDiscount}}<div class="row"><span>Coupon discount</span><span>−{{money .Invoice.Totals.CouponDiscount}}</span></div>{{end}}<div class="row"><span>Delivery</span><span>{{money .Invoice.Totals.DeliveryCharge}}</span></div>{{if .Invoice.Totals.CouponShippingDiscount}}<div class="row"><span>Shipping discount</span><span>−{{money .Invoice.Totals.CouponShippingDiscount}}</span></div>{{end}}{{if .Invoice.Totals.RoundingAdjustment}}<div class="row"><span>Rounding</span><span>{{money .Invoice.Totals.RoundingAdjustment}}</span></div>{{end}}<div class="row grand"><span>Total</span><span>{{money .Invoice.Totals.Total}}</span></div><div class="row"><span>Paid at issue</span><span>{{money .Invoice.Totals.Paid}}</span></div><div class="row"><strong>Amount due at issue</strong><strong>{{money .Invoice.Totals.Due}}</strong></div></section>{{if eq .Invoice.OrderType "preorder"}}<aside class="note"><strong>Preorder payment schedule</strong><div>Required advance: {{money .Invoice.PaymentSchedule.AdvanceRequired}}</div><div>Remaining balance: {{money .Invoice.PaymentSchedule.RemainingBalance}}</div></aside>{{end}}<p class="muted">Amounts are preserved as issued; related receipts show later verified payments. Prices are VAT-inclusive. This is a commercial invoice, not a VAT invoice.</p>{{end}}
{{if .Payment}}<section class="columns"><div><div class="label">{{if eq .Payment.Kind "refund_receipt"}}Refunded by{{else}}Received by{{end}}</div><div class="name">{{.Payment.Issuer.TradingName}}</div><div>{{.Payment.Issuer.Address}}</div></div><div><div class="label">{{if eq .Payment.Kind "refund_receipt"}}Paid to{{else}}Received from{{end}}</div><div class="name">{{.Payment.Customer.Name}}</div><div>{{.Payment.Customer.Phone}}</div></div></section><div class="note"><div class="label">{{if eq .Payment.Kind "refund_receipt"}}Refund amount{{else}}Amount{{end}}</div><div style="font-size:28px;font-weight:700">{{money .Payment.Amount}}</div><div>{{.Payment.Purpose}} · {{.Payment.Method}}</div>{{if .Payment.ExternalReference}}<div class="number" style="margin-top:8px">Transaction {{.Payment.ExternalReference}}</div>{{end}}</div><section class="totals"><div class="row"><span>Order</span><span>{{.Payment.OrderNumber}}</span></div>{{if .Payment.InvoiceNumber}}<div class="row"><span>Invoice</span><span>{{.Payment.InvoiceNumber}}</span></div>{{end}}<div class="row"><span>Net paid</span><span>{{money .Payment.TotalPaid}}</span></div><div class="row"><strong>Remaining balance</strong><strong>{{money .Payment.RemainingBalance}}</strong></div></section>{{end}}
{{if .Credit}}<section class="columns"><div><div class="label">Issued by</div><div class="name">{{.Credit.Issuer.TradingName}}</div><div>{{.Credit.Issuer.Address}}</div></div><div><div class="label">Credited to</div><div class="name">{{.Credit.Customer.Name}}</div><div>{{.Credit.Customer.Phone}}</div></div></section><div class="note"><div class="label">Credit amount</div><div style="font-size:28px;font-weight:700">{{money .Credit.Amount}}</div><div>{{.Credit.Reason}}</div></div><section class="totals"><div class="row"><span>Order</span><span>{{.Credit.OrderNumber}}</span></div><div class="row"><span>Invoice</span><span>{{.Credit.InvoiceNumber}}</span></div></section><p class="muted">This credit note adjusts the invoice. It is not proof that a refund was paid.</p>{{end}}
<footer class="footer"></footer></main></body></html>`))

func RenderHTML(document *Document) ([]byte, error) {
	data, err := renderDocumentData(document)
	if err != nil {
		return nil, err
	}
	var output bytes.Buffer
	if err := documentTemplate.Execute(&output, data); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func RenderPDF(document *Document) ([]byte, error) {
	data, err := renderDocumentData(document)
	if err != nil {
		return nil, err
	}
	return renderStyledPDF(data), nil
}

func simplePDF(lines []string) []byte {
	const linesPerPage = 46
	pageCount := (len(lines) + linesPerPage - 1) / linesPerPage
	if pageCount == 0 {
		pageCount = 1
	}
	fontObject := 3 + pageCount*2
	kids := make([]string, 0, pageCount)
	for page := 0; page < pageCount; page++ {
		kids = append(kids, fmt.Sprintf("%d 0 R", 3+page*2))
	}
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), pageCount),
	}
	for page := 0; page < pageCount; page++ {
		start := page * linesPerPage
		end := min(start+linesPerPage, len(lines))
		var content strings.Builder
		content.WriteString("BT /F1 12 Tf 50 790 Td 15 TL ")
		for index, line := range lines[start:end] {
			if index > 0 {
				content.WriteString("T* ")
			}
			content.WriteString("(" + pdfEscape(ascii(line)) + ") Tj ")
		}
		content.WriteString("ET")
		stream := content.String()
		contentObject := 4 + page*2
		objects = append(objects,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 %d 0 R >> >> /Contents %d 0 R >>", fontObject, contentObject),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
		)
	}
	objects = append(objects, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	var output bytes.Buffer
	output.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for index, object := range objects {
		offsets[index+1] = output.Len()
		fmt.Fprintf(&output, "%d 0 obj\n%s\nendobj\n", index+1, object)
	}
	xref := output.Len()
	fmt.Fprintf(&output, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for index := 1; index <= len(objects); index++ {
		fmt.Fprintf(&output, "%010d 00000 n \n", offsets[index])
	}
	fmt.Fprintf(&output, "trailer << /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return output.Bytes()
}

func ascii(value string) string {
	return strings.Map(func(r rune) rune {
		if r == '\n' || r == '\r' {
			return ' '
		}
		if r > unicode.MaxASCII {
			return '?'
		}
		return r
	}, value)
}
func pdfEscape(value string) string {
	return strings.NewReplacer("\\", "\\\\", "(", "\\(", ")", "\\)").Replace(value)
}
func pdfMoney(value int) string { return formatMoney(value) }
func formatMoney(value int) string {
	sign := ""
	if value < 0 {
		sign = "-"
		value = -value
	}
	return fmt.Sprintf("%sBDT %s.%02d", sign, comma(value/100), value%100)
}
func comma(value int) string {
	raw := strconv.Itoa(value)
	for index := len(raw) - 3; index > 0; index -= 3 {
		raw = raw[:index] + "," + raw[index:]
	}
	return raw
}
