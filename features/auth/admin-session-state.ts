export type LoginActionState = {
  message: string | null
  fieldErrors?: {
    email?: string[]
    password?: string[]
  }
}

export const initialLoginActionState: LoginActionState = {
  message: null,
}
