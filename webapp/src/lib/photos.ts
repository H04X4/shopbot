import type { Product } from '../api/types'

/** Main photo of a product, if any. */
export function mainImage(p: Pick<Product, 'images' | 'image_url'>): string | undefined {
  return p.images?.[0] || p.image_url || undefined
}

const MAX_SIDE = 1600

/**
 * Shrinks a photo on the device before upload: max 1600 px, JPEG 85 %.
 * EXIF rotation is applied by the browser, so portraits stay upright.
 */
export async function compressPhoto(file: File): Promise<Blob> {
  try {
    const bitmap = await createImageBitmap(file, { imageOrientation: 'from-image' })
    const scale = Math.min(1, MAX_SIDE / Math.max(bitmap.width, bitmap.height))
    const canvas = document.createElement('canvas')
    canvas.width = Math.round(bitmap.width * scale)
    canvas.height = Math.round(bitmap.height * scale)
    const ctx = canvas.getContext('2d')
    if (!ctx) throw new Error('no canvas')
    ctx.fillStyle = '#fff' // transparent PNGs get a white background
    ctx.fillRect(0, 0, canvas.width, canvas.height)
    ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
    bitmap.close()
    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', 0.85))
    if (blob) return blob
  } catch {
    /* fall back to the original file */
  }
  return file
}
