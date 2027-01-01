import type { HelpContext } from '@/help/types'
import { useAuthStore } from '@/stores/auth'

/** Quem está lendo a ajuda. Nas páginas públicas, mesmo quem entrou lê o texto do cliente. */
export function useHelpContext(isPublic: () => boolean = () => false): () => HelpContext {
  return () => {
    const auth = useAuthStore()
    const user = isPublic() ? null : auth.user
    return {
      profile: !user ? 'public' : user.role === 'platform_admin' ? 'admin' : user.role,
      impersonating: !!user?.impersonating,
      has: auth.hasFeature,
    }
  }
}
