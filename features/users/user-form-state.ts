export type UserFormState = {
  message: string | null
  ok?: boolean
  fieldErrors?: {
    name?: string[]
    email?: string[]
    password?: string[]
    confirmPassword?: string[]
    role?: string[]
    status?: string[]
  }
}

export const initialUserFormState: UserFormState = {
  message: null,
}
