import { expect, it, vi } from 'vitest'
import { firstPage, pagedList } from './pagedList'

const result = (items: number[], total: number) => ({ items, meta: { total } })

it('mantém o filtro ao mudar de página', async () => {
  const api = vi.fn().mockResolvedValue(result([1], 45))
  const list = pagedList(api)
  await list.fetch(firstPage({ q: 'ana' }))
  await list.goTo(3)
  expect(api).toHaveBeenLastCalledWith({ q: 'ana', page: 3, pageSize: 20 })
  expect([list.page.value, list.meta.value.total]).toEqual([3, 45])
})

it('volta para a última página quando a atual deixa de existir', async () => {
  const api = vi
    .fn()
    .mockResolvedValueOnce(result([], 40))
    .mockResolvedValueOnce(result([7], 40))
  const list = pagedList(api)
  await list.fetch({ page: 3, pageSize: 20 })
  expect(api).toHaveBeenLastCalledWith({ page: 2, pageSize: 20 })
  expect([list.page.value, list.items.value]).toEqual([2, [7]])
})

it('ignora a resposta de uma busca antiga', async () => {
  let resolveOld!: (value: ReturnType<typeof result>) => void
  const api = vi
    .fn()
    .mockReturnValueOnce(new Promise((resolve) => (resolveOld = resolve)))
    .mockResolvedValueOnce(result([2], 1))
  const list = pagedList(api)
  const old = list.fetch({ q: 'a' })
  await list.fetch({ q: 'ab' })
  resolveOld(result([1], 1))
  await old
  expect(list.items.value).toEqual([2])
  expect(list.loading.value).toBe(false)
})
