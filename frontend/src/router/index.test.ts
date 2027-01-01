import { createPinia, setActivePinia } from 'pinia'
import { afterEach, describe, expect, it, vi } from 'vitest'

async function visit(role: string | null, path: string) {
  vi.resetModules()
  const body = role ? { data: { role, company: null } } : { error: {} }
  vi.stubGlobal('fetch', vi.fn().mockResolvedValue(new Response(JSON.stringify(body), { status: role ? 200 : 401 })))
  setActivePinia(createPinia())
  const router = (await import('./index')).default
  await router.push(path)
  return router.currentRoute.value.path
}

afterEach(() => vi.unstubAllGlobals())

describe('acesso por perfil', () => {
  it('a página do cliente abre sem consultar a sessão', async () => {
    expect(await visit(null, '/orcamento#abc')).toBe('/orcamento')
    expect(fetch).not.toHaveBeenCalled()
  })

  it.each([
    [null, '/clients', '/login'],
    ['platform_admin', '/', '/companies'],
    ['platform_admin', '/clients', '/companies'],
    ['platform_admin', '/settings', '/settings'],
    ['owner', '/', '/dashboard'],
    ['owner', '/companies', '/dashboard'],
    ['operator', '/cash', '/cash'],
    ['operator', '/receivables', '/receivables'],
  ])('%s em %s vai para %s', async (role, from, to) => {
    expect(await visit(role, from)).toBe(to)
  })
})

it.each([
  // Sem manifesto, o atalho guarda o próprio link do orçamento, e não o início do painel, que pede login.
  ['/orcamento#abc', null],
  ['/login', '/manifest.webmanifest'],
])('em %s o manifesto é %s', async (path, href) => {
  document.head.innerHTML = '<link rel="manifest" href="/manifest.webmanifest" />'
  await visit(null, path)
  expect(document.querySelector('link[rel="manifest"]')?.getAttribute('href')).toBe(href)
})
