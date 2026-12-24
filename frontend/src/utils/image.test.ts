import { afterEach, expect, it, vi } from 'vitest'
import { fit, toLogo } from './image'

afterEach(() => vi.unstubAllGlobals())

it('reduz mantendo a proporção e não amplia', () => {
  expect(fit(1200, 300)).toEqual({ width: 600, height: 150 })
  expect(fit(1000, 1000)).toEqual({ width: 300, height: 300 })
  expect(fit(80, 40)).toEqual({ width: 80, height: 40 })
  expect(fit(5000, 1)).toEqual({ width: 600, height: 1 })
})

it('explica quando o arquivo não é uma imagem', async () => {
  vi.stubGlobal('createImageBitmap', vi.fn().mockRejectedValue(new DOMException('x')))
  await expect(toLogo(new Blob(['x']))).rejects.toThrow('PNG, JPG ou WebP')
})
