export type DropsFormState = {
  message: string | null
  ok?: boolean
  fieldErrors?: Record<string, string[]>
}

export const initialDropsFormState: DropsFormState = {
  message: null,
}
