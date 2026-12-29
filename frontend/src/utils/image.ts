/** Bastam para imprimir a logo com nitidez; o PNG resultante cabe no limite de 1 MB. */
const LOGO_WIDTH = 600
const LOGO_HEIGHT = 300
/** Mostra uma avaria de perto sem pesar no banco nem no 4G; o servidor aceita até 500 KB. */
const PHOTO_SIDE = 1280
const PHOTO_MAX_BYTES = 500 * 1024
const PHOTO_QUALITIES = [0.75, 0.6, 0.4]

/** Reduz para caber no limite, mantendo a proporção; nunca amplia. */
export function fit(width: number, height: number, maxWidth = LOGO_WIDTH, maxHeight = LOGO_HEIGHT) {
  const scale = Math.min(1, maxWidth / width, maxHeight / height)
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) }
}

async function draw(file: Blob, maxWidth: number, maxHeight: number, background?: string) {
  let image: ImageBitmap
  try {
    image = await createImageBitmap(file)
  } catch {
    throw new Error('Não foi possível ler a imagem. Use um arquivo PNG, JPG ou WebP.')
  }
  const canvas = document.createElement('canvas')
  Object.assign(canvas, fit(image.width, image.height, maxWidth, maxHeight))
  const context = canvas.getContext('2d')
  if (context) {
    if (background) {
      context.fillStyle = background
      context.fillRect(0, 0, canvas.width, canvas.height)
    }
    context.imageSmoothingQuality = 'high'
    context.drawImage(image, 0, 0, canvas.width, canvas.height)
  }
  image.close()
  return canvas
}

const encode = (canvas: HTMLCanvasElement, type: string, quality?: number) =>
  new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, type, quality))

/** Converte a imagem escolhida em um PNG do tamanho da logo, preservando a transparência. */
export async function toLogo(file: Blob): Promise<Blob> {
  const png = await encode(await draw(file, LOGO_WIDTH, LOGO_HEIGHT), 'image/png')
  if (!png) throw new Error('Não foi possível preparar a imagem.')
  return png
}

/** Converte a foto em um JPEG menor. Os metadados do original, como a localização, não vão junto. */
export async function toPhoto(file: Blob): Promise<Blob> {
  const canvas = await draw(file, PHOTO_SIDE, PHOTO_SIDE, '#fff')
  for (const quality of PHOTO_QUALITIES) {
    const jpeg = await encode(canvas, 'image/jpeg', quality)
    if (jpeg && jpeg.size <= PHOTO_MAX_BYTES) return jpeg
  }
  throw new Error('Não foi possível preparar a imagem.')
}
