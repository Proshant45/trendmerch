export type CatalogFormState = {
  message: string | null
  ok?: boolean
  fieldErrors?: Record<string, string[]>
}

export const initialCatalogFormState: CatalogFormState = {
  message: null,
}
