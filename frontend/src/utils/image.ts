/** Bastam para imprimir a logo com nitidez; o PNG resultante cabe no limite de 1 MB. */
const MAX_WIDTH = 600
const MAX_HEIGHT = 300

/** Reduz para caber no limite, mantendo a proporção; nunca amplia. */
export function fit(width: number, height: number) {
  const scale = Math.min(1, MAX_WIDTH / width, MAX_HEIGHT / height)
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) }
}

/** Converte a imagem escolhida em um PNG do tamanho da logo, preservando a transparência. */
export async function toLogo(file: Blob): Promise<Blob> {
  let image: ImageBitmap
  try {
    image = await createImageBitmap(file)
  } catch {
    throw new Error('Não foi possível ler a imagem. Use um arquivo PNG, JPG ou WebP.')
  }
  const canvas = document.createElement('canvas')
  Object.assign(canvas, fit(image.width, image.height))
  const context = canvas.getContext('2d')
  if (context) {
    context.imageSmoothingQuality = 'high'
    context.drawImage(image, 0, 0, canvas.width, canvas.height)
  }
  image.close()
  const png = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'))
  if (!png) throw new Error('Não foi possível preparar a imagem.')
  return png
}
