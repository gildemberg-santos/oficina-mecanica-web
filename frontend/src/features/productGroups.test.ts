import { expect, it } from 'vitest'
import { groupOptions, groupPath } from './productGroups'

it('mostra o caminho do grupo', () => {
  const groups = [
    { id: 'a', name: 'Filtros', parentId: '', prefix: 'FIL', code: 'FIL' },
    { id: 'b', name: 'Óleo', parentId: 'a', prefix: 'OLE', code: 'FIL-OLE' },
  ]
  expect(groupOptions(groups).map((o) => o.label)).toEqual(['Filtros (FIL)', 'Filtros › Óleo (FIL-OLE)'])
  expect(groupPath(groups, 'x')).toBe('-')
})
