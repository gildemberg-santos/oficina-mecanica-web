import type { TopicKey } from '@/help/topics'

export interface Field {
  key: string
  label: string
  type?: 'text' | 'email' | 'password' | 'tel' | 'date' | 'select' | 'textarea' | 'checkbox'
  inputmode?: 'numeric' | 'decimal'
  autocomplete?: string
  options?: { value: string; label: string }[]
  required?: boolean
  /** Ajuda exibida abaixo do campo. */
  hint?: string
  wide?: boolean
  /** Exibido só ao adicionar. */
  createOnly?: boolean
  /** Assunto do "?" ao lado do campo. */
  help?: TopicKey
}
