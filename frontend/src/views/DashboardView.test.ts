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
  revenueMonthCents: 1100,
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
  months: ['01', '02', '03', '04', '05', '06'].map((m) => ({
    month: `2026-${m}`,
    revenueCents: m === '06' ? 1100 : 0,
    expensesCents: 0,
  })),
  previousPeriod: { from: '2026-05-01', to: '2026-05-10', revenueCents: 1000 },
  deliveredMix: { partsCents: 300, servicesCents: 100 },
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

  it('compara o faturamento e mostra os gráficos financeiros só ao dono', async () => {
    const spy = vi.spyOn(dashboardApi, 'charts').mockResolvedValue(charts)
    const owner = await render('owner')
    expect(owner.text()).toContain('↑ 10% sobre 1 a 10 de maio')
    expect(owner.text()).toContain('Peças')
    expect(owner.text()).toContain('75%')
    expect(cardTitles(owner)).toContain('Resultado no mês')
    owner.unmount()

    spy.mockClear()
    const operator = await render('operator')
    expect(operator.text()).not.toContain('Faturamento e despesas por mês')
    expect(operator.text()).not.toContain('10% sobre')
    expect(cardTitles(operator)).not.toContain('Resultado no mês')
  })

  it('não mostra percentual sem base de comparação', async () => {
    const previousPeriod = { ...charts.previousPeriod, revenueCents: 0 }
    vi.spyOn(dashboardApi, 'charts').mockResolvedValue({ ...charts, previousPeriod })
    const w = await render('owner')
    expect(w.text()).not.toContain('% sobre')
  })

  it('esconde por padrão as canceladas e os totais, só para quem não personalizou', async () => {
    vi.spyOn(dashboardApi, 'charts').mockResolvedValue(charts)
    const fresh = await render('owner')
    expect(cardTitles(fresh)).not.toContain('Total clientes')
    expect(cardTitles(fresh)).not.toContain('Canceladas no mês')
    fresh.unmount()

    localStorage.setItem('om_dashboard_layout', JSON.stringify({ order: [], hidden: [] }))
    const saved = await render('owner')
    expect(cardTitles(saved)).toEqual(expect.arrayContaining(['Total clientes', 'Canceladas no mês']))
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
