export type CustomerAuthField =
  | "name"
  | "email"
  | "phone"
  | "password"
  | "confirmPassword"
  | "otp"

export type CustomerAuthActionState = {
  message?: string
  fieldErrors?: Partial<Record<CustomerAuthField, string[]>>
  values?: Partial<Record<"name" | "email" | "phone", string>>
}

export const initialCustomerAuthState: CustomerAuthActionState = {}
