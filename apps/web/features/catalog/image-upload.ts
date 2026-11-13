import type { ProductImage } from "@/lib/domain/catalog"

export const PRODUCT_IMAGE_MAX_UPLOAD_BYTES = 5 * 1024 * 1024
export const PRODUCT_IMAGE_WEBP_QUALITY = 0.88
export const PRODUCT_IMAGE_MAX_LONG_EDGE = 2000

const SUPPORTED_PRODUCT_IMAGE_TYPES = [
  "image/jpeg",
  "image/png",
  "image/webp",
  "image/gif",
] as const

export type SupportedProductImageMimeType =
  (typeof SUPPORTED_PRODUCT_IMAGE_TYPES)[number]

export type PreparedProductImageUpload = {
  blob: Blob
  filename: string
  contentType: SupportedProductImageMimeType
  contentLength: number
  wasConverted: boolean
}

export function isSupportedProductImageMimeType(
  type: string
): type is SupportedProductImageMimeType {
  return SUPPORTED_PRODUCT_IMAGE_TYPES.includes(
    type as SupportedProductImageMimeType
  )
}

export function sortProductImages(images: ProductImage[]) {
  return [...images].sort((a, b) => {
    if (a.sort_order !== b.sort_order) {
      return a.sort_order - b.sort_order
    }

    return new Date(a.created_at).getTime() - new Date(b.created_at).getTime()
  })
}

export function nextProductImageSortOrder(images: ProductImage[]) {
  if (images.length === 0) {
    return 0
  }

  return Math.max(...images.map((image) => image.sort_order)) + 1
}

export async function prepareProductImageUpload(
  file: File
): Promise<PreparedProductImageUpload> {
  if (file.size <= 0) {
    throw new Error("Image file is empty.")
  }

  if (!isSupportedProductImageMimeType(file.type)) {
    throw new Error("Use a JPEG, PNG, WebP, or GIF image.")
  }

  if (file.size > PRODUCT_IMAGE_MAX_UPLOAD_BYTES) {
    throw new Error("Image must be 5 MB or smaller.")
  }

  if (file.type === "image/gif") {
    return {
      blob: file,
      filename: file.name,
      contentType: file.type,
      contentLength: file.size,
      wasConverted: false,
    }
  }

  const webpBlob = await convertImageFileToWebP(file)

  if (webpBlob.size > PRODUCT_IMAGE_MAX_UPLOAD_BYTES) {
    throw new Error("Optimized image is larger than 5 MB.")
  }

  return {
    blob: webpBlob,
    filename: replaceFileExtension(file.name, ".webp"),
    contentType: "image/webp",
    contentLength: webpBlob.size,
    wasConverted: true,
  }
}

async function convertImageFileToWebP(file: File) {
  let bitmap: ImageBitmap

  try {
    bitmap = await createImageBitmap(file)
  } catch {
    throw new Error("Could not optimize image.")
  }

  try {
    const { width, height } = scaledDimensions(
      bitmap.width,
      bitmap.height,
      PRODUCT_IMAGE_MAX_LONG_EDGE
    )

    const canvas = document.createElement("canvas")
    canvas.width = width
    canvas.height = height

    const context = canvas.getContext("2d")
    if (!context) {
      throw new Error("Could not optimize image.")
    }

    context.drawImage(bitmap, 0, 0, width, height)

    return await canvasToBlob(
      canvas,
      "image/webp",
      PRODUCT_IMAGE_WEBP_QUALITY
    )
  } finally {
    bitmap.close()
  }
}

function scaledDimensions(width: number, height: number, maxLongEdge: number) {
  const longEdge = Math.max(width, height)

  if (longEdge <= maxLongEdge) {
    return { width, height }
  }

  const scale = maxLongEdge / longEdge

  return {
    width: Math.round(width * scale),
    height: Math.round(height * scale),
  }
}

function canvasToBlob(
  canvas: HTMLCanvasElement,
  type: SupportedProductImageMimeType,
  quality: number
) {
  return new Promise<Blob>((resolve, reject) => {
    canvas.toBlob(
      (blob) => {
        if (!blob) {
          reject(new Error("Could not optimize image."))
          return
        }

        resolve(blob)
      },
      type,
      quality
    )
  })
}

function replaceFileExtension(filename: string, extension: string) {
  const baseName = filename.replace(/\.[^/.]+$/, "") || "product-image"
  return `${baseName}${extension}`
}
