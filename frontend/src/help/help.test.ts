import { describe, expect, it } from 'vitest'
import router from '@/router'
import { PUBLIC_TOPICS } from './public'
import { SCREEN_BY_ROUTE, SCREENS } from './screens'
import { TOPICS } from './topics'
import { type HelpContext, type Profile, visibleLines } from './types'

const sources = import.meta.glob(['../**/*.{vue,ts}', '!../**/*.test.ts', '!./**'], {
  query: '?raw',
  import: 'default',
  eager: true,
}) as Record<string, string>
const code = Object.values(sources).join('\n')

const context = (profile: Profile, off: string[] = []): HelpContext => ({
  profile,
  impersonating: false,
  has: (feature) => !off.includes(feature),
})
const read = (profile: Profile, off: string[] = []) =>
  Object.values({ ...TOPICS, ...SCREENS })
    .flatMap((t) => visibleLines(t.lines, context(profile, off)))
    .join('\n')

describe('textos de ajuda', () => {
  it('têm o passo a passo de todas as telas do roteador', () => {
    // A casca do painel e o redirecionamento da raiz não são telas.
    const screens = router
      .getRoutes()
      .filter((r) => !r.redirect && !r.children.length)
      .map((r) => r.path)
    expect(Object.keys(SCREEN_BY_ROUTE).sort()).toEqual(screens.sort())
  })

  it('são todos usados em alguma tela', () => {
    // Os grupos do dashboard montam o nome a partir da seção.
    const unused = Object.keys(TOPICS).filter((k) => !/^dash\.(action|main|other)$/.test(k) && !code.includes(`'${k}'`))
    const inTemplate = unused.filter((k) => !code.includes(`topic="${k}"`) && !code.includes(`help="${k}"`))
    expect(inTemplate).toEqual([])
  })

  it('não deixam nenhum assunto sem texto para quem o abre na tela pública', () => {
    for (const topic of Object.values(PUBLIC_TOPICS))
      expect(visibleLines(topic.lines, context('public')).length).toBeGreaterThan(0)
  })

  it('não ensinam ao operador o que só o dono faz', () => {
    const operator = read('operator')
    for (const text of ['apaga o caixa e todos', '"Excluir" tira a OS', 'Crie o acesso da equipe', 'Resultado no mês'])
      expect(operator).not.toContain(text)
    expect(read('owner')).toContain('apaga o caixa e todos')
  })

  it('não falam do que o administrador desligou', () => {
    const off = read('owner', ['whatsapp', 'receivables', 'inspection', 'approval_link'])
    for (const text of ['Enviar por WhatsApp', 'resto vira parcelas', 'Preencher/Editar vistoria', 'link já enviado'])
      expect(off).not.toContain(text)
    expect(off).toContain('O saldo todo precisa ser recebido agora.')
  })
})
