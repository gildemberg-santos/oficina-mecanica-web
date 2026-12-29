import { afterEach, expect, it, vi } from 'vitest'
import { fit, toLogo, toPhoto } from './image'

afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

it('reduz mantendo a proporção e não amplia', () => {
  expect(fit(1200, 300)).toEqual({ width: 600, height: 150 })
  expect(fit(1000, 1000)).toEqual({ width: 300, height: 300 })
  expect(fit(80, 40)).toEqual({ width: 80, height: 40 })
  expect(fit(5000, 1)).toEqual({ width: 600, height: 1 })
  expect(fit(4000, 3000, 1280, 1280)).toEqual({ width: 1280, height: 960 })
})

it('explica quando o arquivo não é uma imagem', async () => {
  vi.stubGlobal('createImageBitmap', vi.fn().mockRejectedValue(new DOMException('x')))
  await expect(toLogo(new Blob(['x']))).rejects.toThrow('PNG, JPG ou WebP')
})

it('comprime a foto até caber no limite do servidor', async () => {
  vi.stubGlobal('createImageBitmap', vi.fn().mockResolvedValue({ width: 4000, height: 3000, close: vi.fn() }))
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null)
  const sizes = [900_000, 300_000]
  const toBlob = vi
    .spyOn(HTMLCanvasElement.prototype, 'toBlob')
    .mockImplementation((done, type) => done(new Blob([new Uint8Array(sizes.shift()!)], { type })))
  expect(await toPhoto(new Blob(['x']))).toMatchObject({ size: 300_000, type: 'image/jpeg' })
  expect(toBlob).toHaveBeenCalledTimes(2)

  toBlob.mockImplementation((done) => done(new Blob([new Uint8Array(900_000)])))
  await expect(toPhoto(new Blob(['x']))).rejects.toThrow('preparar')
})
