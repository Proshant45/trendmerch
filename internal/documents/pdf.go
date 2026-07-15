package documents

import (
	"bytes"
	"fmt"
	"strings"
	"time"
)

const (
	pdfWidth  = 595.0
	pdfHeight = 842.0
	brandR    = 0.082
	brandG    = 0.439
	brandB    = 0.820
)

type pdfCanvas struct{ content strings.Builder }

func (c *pdfCanvas) text(x, top, size float64, bold bool, value string) {
	if value == "" {
		return
	}
	font := "F1"
	if bold {
		font = "F2"
	}
	fmt.Fprintf(&c.content, "BT /%s %.1f Tf %.1f %.1f Td (%s) Tj ET\n", font, size, x, pdfHeight-top, pdfEscape(ascii(value)))
}

func (c *pdfCanvas) textColor(r, g, b, x, top, size float64, bold bool, value string) {
	fmt.Fprintf(&c.content, "%.3f %.3f %.3f rg\n", r, g, b)
	c.text(x, top, size, bold, value)
	c.content.WriteString("0 0 0 rg\n")
}

func (c *pdfCanvas) fillRect(x, top, width, height, r, g, b float64) {
	fmt.Fprintf(&c.content, "%.3f %.3f %.3f rg %.1f %.1f %.1f %.1f re f 0 0 0 rg\n", r, g, b, x, pdfHeight-top-height, width, height)
}

func (c *pdfCanvas) strokeRect(x, top, width, height, r, g, b float64) {
	fmt.Fprintf(&c.content, "%.3f %.3f %.3f RG %.1f %.1f %.1f %.1f re S 0 0 0 RG\n", r, g, b, x, pdfHeight-top-height, width, height)
}

func (c *pdfCanvas) line(x1, top1, x2, top2, r, g, b float64) {
	fmt.Fprintf(&c.content, "%.3f %.3f %.3f RG %.1f %.1f m %.1f %.1f l S 0 0 0 RG\n", r, g, b, x1, pdfHeight-top1, x2, pdfHeight-top2)
}

func (c *pdfCanvas) fillPath(points []float64, r, g, b float64) {
	if len(points) < 4 {
		return
	}
	fmt.Fprintf(&c.content, "%.3f %.3f %.3f rg %.1f %.1f m ", r, g, b, points[0], pdfHeight-points[1])
	for index := 2; index+1 < len(points); index += 2 {
		fmt.Fprintf(&c.content, "%.1f %.1f l ", points[index], pdfHeight-points[index+1])
	}
	c.content.WriteString("h f 0 0 0 rg\n")
}

func (c *pdfCanvas) wrappedText(x, top, width, size, lineHeight float64, bold bool, value string, maxLines int) float64 {
	lines := wrapPDFText(value, width, size)
	if maxLines > 0 && len(lines) > maxLines {
		lines = lines[:maxLines]
		last := strings.TrimSpace(lines[len(lines)-1])
		lines[len(lines)-1] = strings.TrimSuffix(last, ".") + "..."
	}
	for index, line := range lines {
		c.text(x, top+float64(index)*lineHeight, size, bold, line)
	}
	return top + float64(len(lines))*lineHeight
}

func wrapPDFText(value string, width, size float64) []string {
	maxChars := int(width / (size * 0.52))
	if maxChars < 8 {
		maxChars = 8
	}
	words := strings.Fields(strings.ReplaceAll(value, "\n", " "))
	if len(words) == 0 {
		return nil
	}
	lines := []string{words[0]}
	for _, word := range words[1:] {
		last := len(lines) - 1
		if len(lines[last])+1+len(word) <= maxChars {
			lines[last] += " " + word
		} else {
			lines = append(lines, word)
		}
	}
	return lines
}

func renderStyledPDF(data *renderData) []byte {
	pages := make([]*pdfCanvas, 0, 2)
	newPage := func(continuation bool) *pdfCanvas {
		page := &pdfCanvas{}
		drawDocumentHeader(page, data, continuation)
		pages = append(pages, page)
		return page
	}

	page := newPage(false)
	switch {
	case data.Invoice != nil:
		drawInvoicePDF(&page, data, newPage)
	case data.Payment != nil:
		drawPaymentPDF(page, data)
	case data.Credit != nil:
		drawCreditPDF(page, data)
	}
	for index, item := range pages {
		drawDocumentFooter(item, data, index+1, len(pages))
	}
	contents := make([]string, len(pages))
	for index, item := range pages {
		contents[index] = item.content.String()
	}
	return buildStyledPDF(contents)
}

func drawDocumentHeader(c *pdfCanvas, data *renderData, continuation bool) {
	c.fillRect(0, 0, pdfWidth, 12, brandR, brandG, brandB)
	drawLogo(c, 46, 39)
	title := strings.ToUpper(data.Title)
	if continuation {
		title += " / CONTINUED"
	}
	// Keep the document title clear of the logo mark and wordmark. The logo
	// occupies the left side of the header through roughly x=170.
	c.textColor(0.08, 0.08, 0.08, 46, 78, 20, true, title)
	c.textColor(0.38, 0.38, 0.38, 46, 98, 8.5, false, data.Document.DocumentNumber)

	issued := dhakaDocumentTime(data.Document.IssuedAt)
	c.textColor(0.38, 0.42, 0.48, 403, 56, 7.5, true, "ISSUED")
	c.text(403, 70, 9, false, issued)
	r, g, b := statusColor(data.Document.Status)
	c.fillRect(403, 83, 130, 24, r, g, b)
	c.textColor(1, 1, 1, 415, 99, 8.5, true, strings.ToUpper(strings.ReplaceAll(data.Document.Status, "_", " ")))
	c.line(46, 126, 549, 126, 0.86, 0.86, 0.86)
}

// drawLogo mirrors the folded-garment mark from the frontend's
// public/brand/trendmerch-logo.svg asset and keeps the invoice monochrome.
func drawLogo(c *pdfCanvas, x, top float64) {
	c.fillPath([]float64{x + 0, top + 4, x + 17, top + 1, x + 28, top + 5, x + 6, top + 10, x + 10, top + 12, x + 10, top + 16, x + 0, top + 14}, 0.08, 0.08, 0.08)
	c.fillPath([]float64{x + 14, top + 11, x + 26, top + 8, x + 26, top + 18, x + 14, top + 20}, 0.08, 0.08, 0.08)
	c.textColor(0.08, 0.08, 0.08, x+34, top+14, 7.5, true, "TrendMerch")
}

func statusColor(status string) (float64, float64, float64) {
	switch status {
	case StatusPaid, StatusIssued:
		return 0.08, 0.48, 0.34
	case StatusVoid, StatusReversed:
		return 0.72, 0.16, 0.16
	case StatusDue, StatusPartiallyPaid:
		return 0.80, 0.39, 0.05
	default:
		return 0.24, 0.28, 0.34
	}
}

func drawPartyBlock(c *pdfCanvas, x, top, width float64, label, name, address, phone, email string) {
	c.textColor(0.42, 0.45, 0.50, x, top, 7.5, true, strings.ToUpper(label))
	c.textColor(0.09, 0.12, 0.18, x, top+22, 12, true, name)
	next := c.wrappedText(x, top+40, width, 8.5, 12, false, address, 2)
	if phone != "" {
		c.textColor(0.38, 0.42, 0.48, x, next+3, 8.5, false, phone)
		next += 12
	}
	if email != "" {
		c.textColor(0.38, 0.42, 0.48, x, next+3, 8.5, false, email)
	}
}

func drawInvoicePDF(page **pdfCanvas, data *renderData, newPage func(bool) *pdfCanvas) {
	invoice := data.Invoice
	drawPartyBlock(*page, 46, 151, 220, "Issued by", invoice.Issuer.TradingName, invoice.Issuer.Address, invoice.Issuer.Phone, invoice.Issuer.Email)
	drawPartyBlock(*page, 310, 151, 239, "Bill to", invoice.Customer.Name, invoice.Customer.BillingAddress, invoice.Customer.Phone, invoice.Customer.Email)

	(*page).fillRect(46, 244, 503, 34, 0.96, 0.96, 0.97)
	(*page).textColor(0.42, 0.45, 0.50, 58, 258, 7, true, "ORDER")
	(*page).textColor(0.09, 0.12, 0.18, 58, 270, 8.5, true, invoice.OrderNumber)
	(*page).textColor(0.42, 0.45, 0.50, 290, 258, 7, true, "ORDER TYPE")
	(*page).textColor(0.09, 0.12, 0.18, 290, 270, 8.5, true, strings.ToUpper(strings.ReplaceAll(invoice.OrderType, "_", " ")))

	top := drawInvoiceTableHeader(*page, 302)
	for _, item := range invoice.Lines {
		if top+42 > 692 {
			*page = newPage(true)
			top = drawInvoiceTableHeader(*page, 150)
		}
		drawInvoiceRow(*page, top, item)
		top += 42
	}
	optionalTotalRows := 0
	if invoice.Totals.Discount != 0 {
		optionalTotalRows++
	}
	if invoice.Totals.CouponDiscount != 0 {
		optionalTotalRows++
	}
	if invoice.Totals.RoundingAdjustment != 0 {
		optionalTotalRows++
	}
	if top+144+float64(optionalTotalRows*18) > 770 {
		*page = newPage(true)
		top = 158
	}
	drawInvoiceTotals(*page, top+15, invoice)
}

func drawInvoiceTableHeader(c *pdfCanvas, top float64) float64 {
	c.fillRect(46, top, 503, 28, 0.09, 0.12, 0.18)
	c.textColor(1, 1, 1, 58, top+18, 7.5, true, "ITEM")
	c.textColor(1, 1, 1, 342, top+18, 7.5, true, "QTY")
	c.textColor(1, 1, 1, 400, top+18, 7.5, true, "UNIT PRICE")
	c.textColor(1, 1, 1, 492, top+18, 7.5, true, "AMOUNT")
	return top + 28
}

func drawInvoiceRow(c *pdfCanvas, top float64, item LineSnapshot) {
	c.textColor(0.09, 0.12, 0.18, 58, top+16, 9, true, truncatePDF(item.ProductName, 44))
	detail := item.VariantLabel
	if item.SKU != "" {
		if detail != "" {
			detail += "  /  "
		}
		detail += item.SKU
	}
	c.textColor(0.42, 0.45, 0.50, 58, top+31, 7.5, false, truncatePDF(detail, 60))
	c.text(350, top+23, 9, false, fmt.Sprintf("%d", item.Quantity))
	c.text(400, top+23, 8.5, false, pdfMoney(item.UnitPrice))
	c.text(492, top+23, 8.5, true, pdfMoney(item.LineTotal))
	c.line(46, top+42, 549, top+42, 0.90, 0.91, 0.92)
}

func drawInvoiceTotals(c *pdfCanvas, top float64, invoice *InvoiceSnapshot) {
	if invoice.OrderType == "preorder" {
		c.fillRect(46, top, 246, 88, 0.98, 0.95, 0.91)
		c.textColor(0.80, 0.39, 0.05, 60, top+18, 8, true, "PREORDER PAYMENT SCHEDULE")
		c.text(60, top+39, 8.5, false, "Required advance")
		c.text(190, top+39, 8.5, true, pdfMoney(invoice.PaymentSchedule.AdvanceRequired))
		c.text(60, top+58, 8.5, false, "Remaining balance")
		c.text(190, top+58, 8.5, true, pdfMoney(invoice.PaymentSchedule.RemainingBalance))
		c.textColor(0.42, 0.45, 0.50, 60, top+77, 7, false, "Invoice states the full preorder commitment.")
	}
	x := 326.0
	drawTotalRow(c, x, top, "Subtotal", invoice.Totals.Subtotal, false)
	row := top + 18
	if invoice.Totals.Discount != 0 {
		drawTotalRow(c, x, row, "Discount", -invoice.Totals.Discount, false)
		row += 18
	}
	if invoice.Totals.CouponDiscount != 0 {
		drawTotalRow(c, x, row, "Coupon", -invoice.Totals.CouponDiscount, false)
		row += 18
	}
	drawTotalRow(c, x, row, "Delivery", invoice.Totals.DeliveryCharge-invoice.Totals.CouponShippingDiscount, false)
	row += 18
	if invoice.Totals.RoundingAdjustment != 0 {
		drawTotalRow(c, x, row, "Rounding", invoice.Totals.RoundingAdjustment, false)
		row += 18
	}
	c.line(x, row+2, 549, row+2, 0.09, 0.12, 0.18)
	drawTotalRow(c, x, row+19, "TOTAL", invoice.Totals.Total, true)
	drawTotalRow(c, x, row+40, "Paid at issue", invoice.Totals.Paid, false)
	c.fillRect(x-5, row+64, 228, 29, brandR, brandG, brandB)
	c.textColor(1, 1, 1, x+5, row+83, 9, true, "AMOUNT DUE AT ISSUE")
	c.textColor(1, 1, 1, 476, row+83, 9, true, pdfMoney(invoice.Totals.Due))
}

func drawTotalRow(c *pdfCanvas, x, top float64, label string, value int, bold bool) {
	c.textColor(0.20, 0.20, 0.20, x, top+12, 8.5, bold, label)
	c.textColor(0.09, 0.09, 0.09, 474, top+12, 8.5, bold, pdfMoney(value))
}

func drawPaymentPDF(c *pdfCanvas, data *renderData) {
	payment := data.Payment
	refund := payment.Kind == TypeRefundReceipt
	issuerLabel, customerLabel := "Received by", "Received from"
	if refund {
		issuerLabel, customerLabel = "Refunded by", "Paid to"
	}
	drawPartyBlock(c, 46, 151, 220, issuerLabel, payment.Issuer.TradingName, payment.Issuer.Address, payment.Issuer.Phone, payment.Issuer.Email)
	drawPartyBlock(c, 310, 151, 239, customerLabel, payment.Customer.Name, payment.Customer.BillingAddress, payment.Customer.Phone, payment.Customer.Email)
	c.fillRect(46, 260, 503, 112, 0.08, 0.08, 0.08)
	amountLabel := "PAYMENT RECEIVED"
	if refund {
		amountLabel = "REFUND PAID"
	}
	c.textColor(0.72, 0.72, 0.72, 64, 286, 8, true, amountLabel)
	c.textColor(1, 1, 1, 64, 326, 29, true, pdfMoney(payment.Amount))
	c.textColor(1, 1, 1, 64, 352, 9, true, strings.ToUpper(payment.Purpose))
	c.textColor(0.72, 0.72, 0.72, 390, 286, 7.5, true, "METHOD")
	c.textColor(1, 1, 1, 390, 304, 9, true, strings.ToUpper(strings.ReplaceAll(payment.Method, "_", " ")))
	if payment.ExternalReference != "" {
		c.textColor(0.72, 0.72, 0.72, 390, 330, 7.5, true, "REFERENCE")
		c.textColor(1, 1, 1, 390, 348, 9, true, truncatePDF(payment.ExternalReference, 24))
	}
	drawReferenceRow(c, 46, 405, "ORDER", payment.OrderNumber)
	if payment.InvoiceNumber != "" {
		drawReferenceRow(c, 46, 439, "INVOICE", payment.InvoiceNumber)
	}
	drawReferenceRow(c, 310, 405, "NET PAID", pdfMoney(payment.TotalPaid))
	drawReferenceRow(c, 310, 439, "REMAINING BALANCE", pdfMoney(payment.RemainingBalance))
	c.fillRect(46, 507, 503, 62, 0.96, 0.96, 0.96)
	note := "This receipt confirms a verified customer payment. It does not replace the related invoice."
	if refund {
		note = "This refund receipt confirms money paid back to the customer. The related credit note adjusts the invoice."
	}
	c.textColor(0.42, 0.42, 0.42, 62, 530, 7.5, true, "DOCUMENT NOTE")
	c.wrappedText(62, 549, 465, 8.5, 12, false, note, 2)
}

func drawCreditPDF(c *pdfCanvas, data *renderData) {
	credit := data.Credit
	drawPartyBlock(c, 46, 151, 220, "Issued by", credit.Issuer.TradingName, credit.Issuer.Address, credit.Issuer.Phone, credit.Issuer.Email)
	drawPartyBlock(c, 310, 151, 239, "Credited to", credit.Customer.Name, credit.Customer.BillingAddress, credit.Customer.Phone, credit.Customer.Email)
	c.fillRect(46, 260, 503, 102, 0.09, 0.12, 0.18)
	c.textColor(0.72, 0.74, 0.78, 64, 287, 8, true, "CREDIT AMOUNT")
	c.textColor(1, 1, 1, 64, 330, 29, true, pdfMoney(credit.Amount))
	drawReferenceRow(c, 46, 397, "ORDER", credit.OrderNumber)
	drawReferenceRow(c, 310, 397, "ORIGINAL INVOICE", credit.InvoiceNumber)
	c.fillRect(46, 459, 503, 92, 0.98, 0.95, 0.91)
	c.textColor(0.80, 0.39, 0.05, 62, 483, 7.5, true, "REASON FOR CREDIT")
	c.wrappedText(62, 507, 465, 10, 14, true, credit.Reason, 3)
	c.textColor(0.42, 0.45, 0.50, 46, 590, 8.5, false, "A credit note corrects the invoice. It is not proof that a refund was paid.")
}

func drawReferenceRow(c *pdfCanvas, x, top float64, label, value string) {
	c.textColor(0.42, 0.45, 0.50, x, top, 7.5, true, label)
	c.textColor(0.09, 0.12, 0.18, x, top+18, 9, true, value)
}

func drawDocumentFooter(c *pdfCanvas, data *renderData, page, pageCount int) {
	c.line(46, 782, 549, 782, 0.86, 0.87, 0.89)
	c.textColor(0.42, 0.45, 0.50, 46, 802, 7.2, false, "Prices include VAT. Commercial document; not a VAT invoice.")
	c.textColor(0.42, 0.45, 0.50, 460, 802, 7.2, false, fmt.Sprintf("PAGE %d / %d", page, pageCount))
	c.textColor(0.60, 0.62, 0.66, 46, 818, 6.5, false, "Generated from TrendMerch's immutable financial record.")
}

func dhakaDocumentTime(value time.Time) string {
	location, err := time.LoadLocation("Asia/Dhaka")
	if err != nil {
		location = time.FixedZone("Asia/Dhaka", 6*60*60)
	}
	return value.In(location).Format("02 Jan 2006 / 03:04 PM")
}

func truncatePDF(value string, limit int) string {
	value = strings.TrimSpace(value)
	if len(value) <= limit {
		return value
	}
	return strings.TrimSpace(value[:limit-3]) + "..."
}

func buildStyledPDF(contents []string) []byte {
	pageCount := len(contents)
	regularFontObject := 3 + pageCount*2
	boldFontObject := regularFontObject + 1
	kids := make([]string, pageCount)
	for index := range contents {
		kids[index] = fmt.Sprintf("%d 0 R", 3+index*2)
	}
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(kids, " "), pageCount),
	}
	for index, stream := range contents {
		contentObject := 4 + index*2
		objects = append(objects,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 %d 0 R /F2 %d 0 R >> >> /Contents %d 0 R >>", regularFontObject, boldFontObject, contentObject),
			fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
		)
	}
	objects = append(objects,
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold >>",
	)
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
