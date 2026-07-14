# Invoice and Receipt Feature Specification

## Outcome

TrendMerch provides trustworthy, immutable financial documents for Ready Stock and Preorder Orders. An Invoice communicates what is owed; a Receipt proves a verified customer payment. Credit Notes and Refund Receipts preserve a complete correction trail.

## Issuance

- Issue one Preorder Invoice when the customer submits the Preorder.
- Issue one Ready Stock Invoice when an admin confirms the Order.
- A Preorder Invoice shows the full Order total plus its advance and remaining-payment schedule.
- Issue one Receipt per verified manual payment or customer COD collection.
- Do not issue a customer Receipt for courier payout.
- Issue a Refund Receipt for each verified refund.
- Voiding an unpaid, unconfirmed Preorder voids its Invoice.
- Cancelling or financially reducing a confirmed or paid Order creates a Credit Note linked to the original Invoice.
- A refund ensures the Invoice is credited and records the outgoing payment with a Refund Receipt.

## Integrity

- The database snapshot is authoritative; HTML and PDF are renderings of that snapshot.
- Issue documents inside the same transaction as the triggering Order or Payment command.
- Make issuance idempotent and enforce one Invoice per Order and one Receipt/Refund Receipt per Payment.
- Never edit or delete issued financial history. Append lifecycle events and corrective documents.
- Publish outbox events transactionally for later delivery channels.
- No historical backfill is required.

## Identity and Format

- Require one Business Profile with trading name, address, and phone before issuance.
- Optional profile fields are legal name, email, logo URL, and tax identifier.
- Use English, BDT integer poisha, Asia/Dhaka business time, and VAT-inclusive pricing.
- Tax-invoice mode remains disabled.
- Number documents independently by type and Dhaka calendar year: `TM-INV-YYYY-NNNNNN`, `TM-RCP-YYYY-NNNNNN`, `TM-CRN-YYYY-NNNNNN`, and `TM-RFR-YYYY-NNNNNN`.

## Access and Interface

- Customers can view their own Order documents and open HTML or download PDF.
- Admin Order detail shows all related documents and provides the same formats.
- Admin settings provide Business Profile maintenance.
- Checkout success is server-backed by the created Order, not browser storage.
- Ready Stock operations distinguish customer COD collection from courier payout.
- Email delivery is out of scope, but outbox events keep it additive.
