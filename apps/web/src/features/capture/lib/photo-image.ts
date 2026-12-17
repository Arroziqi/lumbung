// Photo entry (SRS-PHO-005, ADR-0035): the photo is shrunk in the browser to at most
// 1600 px on the longest side and sent as JPEG, so it fits the API's 1 MiB limit and
// reads quickly. The server checks the type again (SRS-PHO-001).

export const PHOTO_MAX_SIDE = 1600;
/** Largest photo the browser will try to shrink. */
export const PHOTO_MAX_INPUT_BYTES = 25 * 1024 * 1024;
/** The API's limit (SRS-PHO-001). */
export const PHOTO_MAX_UPLOAD_BYTES = 1024 * 1024;
const ACCEPTED = ['image/jpeg', 'image/png', 'image/webp'] as const;
export const PHOTO_ACCEPT = ACCEPTED.join(',');

/** Message keys under `capture.photo.errors`. */
export type PhotoProblem = 'format' | 'size' | 'unreadable';

export class PhotoImageError extends Error {
  constructor(readonly problem: PhotoProblem) {
    super(problem);
  }
}

/** Checks type and size before decoding. Phones may leave `type` empty for HEIC: refused. */
export function checkPhotoFile(file: { type: string; size: number }): PhotoProblem | null {
  if (!(ACCEPTED as readonly string[]).includes(file.type)) return 'format';
  if (file.size > PHOTO_MAX_INPUT_BYTES) return 'size';
  return null;
}

/** The size that fits `max` on the longest side, keeping the aspect ratio; never enlarged. */
export function fitSize(width: number, height: number, max = PHOTO_MAX_SIDE): { width: number; height: number } {
  const longest = Math.max(width, height);
  if (longest <= max) return { width, height };
  const scale = max / longest;
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) };
}

/** Turns a picked photo into the JPEG sent to parseEntryPhoto. */
export async function preparePhoto(file: File): Promise<Blob> {
  const problem = checkPhotoFile(file);
  if (problem) throw new PhotoImageError(problem);
  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file);
  } catch {
    throw new PhotoImageError('unreadable');
  }
  const { width, height } = fitSize(bitmap.width, bitmap.height);
  const canvas = document.createElement('canvas');
  canvas.width = width;
  canvas.height = height;
  const ctx = canvas.getContext('2d');
  if (!ctx) throw new PhotoImageError('unreadable');
  ctx.fillStyle = '#fff'; // transparent screenshots read better on white
  ctx.fillRect(0, 0, width, height);
  ctx.imageSmoothingQuality = 'high';
  ctx.drawImage(bitmap, 0, 0, width, height);
  bitmap.close();
  for (const quality of [0.85, 0.7, 0.5]) {
    const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/jpeg', quality));
    if (!blob) break;
    if (blob.size <= PHOTO_MAX_UPLOAD_BYTES) return blob;
  }
  throw new PhotoImageError('size');
}

/** The text-mode fallback when nothing could be read: the caption, then the OCR text. */
export function fallbackText(caption: string, ocrText: string): string {
  return [caption.trim(), ocrText.trim()].filter(Boolean).join('\n');
}
