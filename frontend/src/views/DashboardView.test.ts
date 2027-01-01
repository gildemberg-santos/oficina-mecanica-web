import { flushPromises, mount, RouterLinkStub } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { CARDS } from '@/features/dashboardCards'
import { dashboardApi } from '@/services/endpoints'
import { useAuthStore } from '@/stores/auth'
import type { Account, Dashboard, DashboardCharts } from '@/types/models'
import DashboardView from './DashboardView.vue'

const summary = {
  ...Object.fromEntries(CARDS.map((c) => [c.key, 0])),
  today: '2026-06-10',
  openWorkOrders: 3,
  receivableCents: 1000,
  overdueCents: 100,
} as unknown as Dashboard

const charts: DashboardCharts = {
  today: '2026-06-10',
  receivablesByDue: {
    overdueCents: 100,
    next7DaysCents: 200,
    days8To30Cents: 300,
    after30DaysCents: 400,
    totalCents: 1000,
  },
}

async function render(role: Account['role']) {
  useAuthStore().user = { role } as Account
  const wrapper = mount(DashboardView, { global: { stubs: { teleport: true, RouterLink: RouterLinkStub } } })
  await flushPromises()
  return wrapper
}
const cardTitles = (w: Awaited<ReturnType<typeof render>>) => w.findAll('a.card').map((a) => a.find('.muted').text())

describe('gráficos do dashboard', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    localStorage.clear()
    vi.spyOn(dashboardApi, 'summary').mockResolvedValue(summary)
  })
  afterEach(() => vi.restoreAllMocks())

  it('mostra os dois ao dono, sem repetir os cartões', async () => {
    vi.spyOn(dashboardApi, 'charts').mockResolvedValue(charts)
    const w = await render('owner')
    expect(w.text()).toContain('Ordens de serviço no pátio')
    expect(w.text()).toContain('Depois de 30 dias')
    for (const title of ['OS abertas', 'Prontas', 'A receber', 'Em atraso']) expect(cardTitles(w)).not.toContain(title)
  })

  it('não chama a rota nova para o operador, que mantém os cartões de dinheiro', async () => {
    const spy = vi.spyOn(dashboardApi, 'charts')
    const w = await render('operator')
    expect(spy).not.toHaveBeenCalled()
    expect(w.text()).not.toContain('A receber por vencimento')
    expect(cardTitles(w)).toEqual(expect.arrayContaining(['A receber', 'Em atraso']))
    expect(cardTitles(w)).not.toContain('OS abertas')
  })

  it('devolve os cartões de dinheiro quando o gráfico falha', async () => {
    vi.spyOn(dashboardApi, 'charts').mockRejectedValue(new Error('Falhou'))
    const w = await render('owner')
    expect(w.text()).toContain('Não foi possível carregar o gráfico')
    expect(cardTitles(w)).toEqual(expect.arrayContaining(['A receber', 'Em atraso']))
  })

  it('respeita a personalização salva e devolve os cartões do gráfico escondido', async () => {
    localStorage.setItem(
      'om_dashboard_layout',
      JSON.stringify({ order: [], hidden: ['readyWorkOrders', 'chartWorkshop'] }),
    )
    vi.spyOn(dashboardApi, 'charts').mockResolvedValue(charts)
    const w = await render('owner')
    expect(w.text()).not.toContain('Ordens de serviço no pátio')
    expect(cardTitles(w)).toContain('OS abertas')
    expect(cardTitles(w)).not.toContain('Prontas')
  })
})
