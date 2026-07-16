import type {
  ManualPaymentMethodCode,
  PublicManualPaymentMethod,
} from "@/lib/api/payment-methods"

type Props = {
  methods: PublicManualPaymentMethod[] | null
  selectedMethod: ManualPaymentMethodCode
  onMethodChange: (method: ManualPaymentMethodCode) => void
  amountDue: number
  remainingAmount?: number
}

export function ManualPaymentInstructions({
  methods,
  selectedMethod,
  onMethodChange,
  amountDue,
  remainingAmount = 0,
}: Props) {
  if (methods === null) {
    return (
      <div className="rounded-xl border border-border bg-muted p-4 text-xs text-muted-foreground">
        Loading payment instructions…
      </div>
    )
  }

  const selected = methods.find((method) => method.method === selectedMethod)
  if (!selected) {
    return (
      <div role="alert" className="rounded-xl border border-destructive/30 bg-destructive/5 p-4 text-xs text-destructive">
        Manual payment is temporarily unavailable. Please try again later or contact support.
      </div>
    )
  }

  return (
    <div className="space-y-4">
      <select
        aria-label="Manual payment method"
        value={selectedMethod}
        onChange={(event) => onMethodChange(event.target.value as ManualPaymentMethodCode)}
        className="w-full rounded border border-border bg-muted px-3 py-2.5 text-xs font-bold uppercase tracking-wider text-foreground"
      >
        {methods.map((method) => (
          <option key={method.method} value={method.method}>
            {method.display_label} manual payment
          </option>
        ))}
      </select>
      <div className="space-y-2 rounded-xl border border-border bg-muted p-4">
        <span className="block text-xs font-mono font-black uppercase tracking-wider text-brand-accent-ink">
          ● {selected.display_label} payment instructions
        </span>
        <p className="text-xs font-medium leading-normal text-muted-foreground">
          Send <strong className="font-mono font-black text-foreground">{amountDue.toLocaleString()} BDT</strong>{" "}
          to <strong className="font-mono font-black text-brand-accent-ink">{selected.destination}</strong>.
        </p>
        {selected.instructions ? (
          <p className="text-xs font-medium leading-normal text-muted-foreground">{selected.instructions}</p>
        ) : null}
        {remainingAmount > 0 ? (
          <p className="text-xs font-medium leading-normal text-muted-foreground">
            The remaining {remainingAmount.toLocaleString()} BDT is due according to this drop&apos;s payment terms.
          </p>
        ) : null}
      </div>
    </div>
  )
}
