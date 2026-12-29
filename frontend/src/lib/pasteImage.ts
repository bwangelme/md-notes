/** Base64 has to stay below the 64 MB that Wails accepts in one call. */
const MAX_IMAGE_SIZE = 40 * 1024 * 1024

/**
 * What a paste holds besides text: an image, a reason to refuse it, or null to
 * leave it to the editor. Text wins, as Excel and Word add a picture of it.
 */
export function pastedImage(data: DataTransfer): File | string | null {
  const [file] = data.files
  if (!file || data.getData('text/plain')) return null
  // Webviews call image data "image.png"; a copied file keeps its own name.
  if (data.files.length > 1 || !/^image\.(png|gif|jpe?g)$/i.test(file.name)) return '只支持粘贴文本和图片'
  if (file.size > MAX_IMAGE_SIZE) return '图片超过 40 MB，无法粘贴'
  return file
}

export function toBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => resolve((reader.result as string).split(',')[1] ?? '')
    reader.onerror = () => reject(new Error('读取剪贴板图片失败'))
    reader.readAsDataURL(file)
  })
}
