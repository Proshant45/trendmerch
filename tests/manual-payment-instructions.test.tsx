import { fireEvent, render, screen } from "@testing-library/react"
import { useState } from "react"
import { describe, expect, it, vi } from "vitest"

import { ManualPaymentInstructions } from "@/components/storefront/manual-payment-instructions"
import type { PublicManualPaymentMethod } from "@/lib/api/payment-methods"

const methods: PublicManualPaymentMethod[] = [
  { method: "bkash_manual", display_label: "bKash", destination: "01711111111", instructions: "Use Send Money." },
  { method: "nagad_manual", display_label: "Nagad", destination: "01822222222", instructions: "Use Nagad Send Money." },
]

describe("manual payment instructions", () => {
  it("shows only the selected method's authoritative instructions", () => {
    render(<ManualPaymentInstructions methods={methods} selectedMethod="bkash_manual" onMethodChange={() => {}} amountDue={500} />)
    expect(screen.getByText("01711111111")).toBeDefined()
    expect(screen.queryByText("01822222222")).toBeNull()
  })

  it("switches to the selected method without retaining the old destination", () => {
    const onChange = vi.fn()
    function Harness() {
      const [selected, setSelected] = useState<"bkash_manual" | "nagad_manual">("bkash_manual")
      return (
        <ManualPaymentInstructions
          methods={methods}
          selectedMethod={selected}
          onMethodChange={(method) => {
            onChange(method)
            setSelected(method)
          }}
          amountDue={500}
        />
      )
    }
    render(<Harness />)
    fireEvent.change(screen.getByLabelText("Manual payment method"), { target: { value: "nagad_manual" } })
    expect(onChange).toHaveBeenCalledWith("nagad_manual")
    expect(screen.getByText("01822222222")).toBeDefined()
    expect(screen.queryByText("01711111111")).toBeNull()
  })

  it("blocks manual payment when no method is configured", () => {
    render(<ManualPaymentInstructions methods={[]} selectedMethod="bkash_manual" onMethodChange={() => {}} amountDue={500} />)
    expect(screen.getByRole("alert").textContent).toContain("temporarily unavailable")
  })
})
