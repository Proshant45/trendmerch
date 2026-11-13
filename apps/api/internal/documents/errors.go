package documents

import "errors"

var (
	ErrBusinessProfileIncomplete   = errors.New("business profile is incomplete")
	ErrDocumentNotFound            = errors.New("financial document not found")
	ErrDocumentConflict            = errors.New("financial document command conflicts with an existing command")
	ErrInvoiceNotFound             = errors.New("invoice not found for order")
	ErrInvalidDocumentAmount       = errors.New("invalid financial document amount")
	ErrInvalidPaymentConfiguration = errors.New("invalid manual payment configuration")
)
