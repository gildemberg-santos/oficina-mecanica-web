export interface Field {
  key: string
  label: string
  type?: 'text' | 'email' | 'password' | 'tel' | 'date' | 'select' | 'textarea' | 'checkbox'
  inputmode?: 'numeric' | 'decimal'
  autocomplete?: string
  options?: { value: string; label: string }[]
  required?: boolean
  wide?: boolean
  /** Exibido só ao adicionar. */
  createOnly?: boolean
}
