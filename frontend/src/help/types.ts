import type { FeatureKey } from '@/types/models'

/** Quem está lendo. `public` é quem não entrou no sistema. */
export type Profile = 'public' | 'owner' | 'operator' | 'admin'

export interface Line {
  text: string
  /** Só para estes perfis; sem a lista, vale para todos. */
  roles?: Profile[]
  /** Só com a funcionalidade ligada. */
  feature?: FeatureKey
  /** Só com a funcionalidade desligada. */
  without?: FeatureKey
  /** `false`: some quando o administrador está dentro de uma empresa. */
  impersonating?: false
}

export type Text = string | Line

export interface Topic {
  title: string
  lines: Text[]
}

export interface HelpContext {
  profile: Profile
  impersonating: boolean
  has: (feature: FeatureKey) => boolean
}

/** As frases que valem para quem está lendo. */
export function visibleLines(lines: Text[], context: HelpContext): string[] {
  return lines.flatMap((line) => {
    if (typeof line === 'string') return [line]
    if (line.roles && !line.roles.includes(context.profile)) return []
    if (line.feature && !context.has(line.feature)) return []
    if (line.without && context.has(line.without)) return []
    if (line.impersonating === false && context.impersonating) return []
    return [line.text]
  })
}
