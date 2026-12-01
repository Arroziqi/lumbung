// Client-side photo preparation (SRS-PRF-002, ADR-0016): accept JPEG/PNG/WebP up to
// 5 MB, center-crop to a square, resize to 256×256 and encode as WebP (quality 0.85).
// The server checks and re-encodes again (SRS-PRF-003, ADR-0023).

export const AVATAR_SIDE = 256;
export const AVATAR_MAX_INPUT_BYTES = 5 * 1024 * 1024;
const ACCEPTED = ['image/jpeg', 'image/png', 'image/webp'] as const;
export const AVATAR_ACCEPT = ACCEPTED.join(',');

/** Message keys under `auth.profile.photoErrors`. */
export type AvatarProblem = 'format' | 'size' | 'unreadable';

export class AvatarImageError extends Error {
  constructor(readonly problem: AvatarProblem) {
    super(problem);
  }
}

/** Checks type and size before any decoding (AC-023-3). */
export function checkAvatarFile(file: { type: string; size: number }): AvatarProblem | null {
  if (!(ACCEPTED as readonly string[]).includes(file.type)) return 'format';
  if (file.size > AVATAR_MAX_INPUT_BYTES) return 'size';
  return null;
}

/** The largest centered square of a width × height image. */
export function centerSquare(width: number, height: number): { sx: number; sy: number; side: number } {
  const side = Math.min(width, height);
  return { sx: Math.floor((width - side) / 2), sy: Math.floor((height - side) / 2), side };
}

/** Turns a picked file into the 256×256 WebP the API accepts. */
export async function prepareAvatar(file: File): Promise<Blob> {
  const problem = checkAvatarFile(file);
  if (problem) throw new AvatarImageError(problem);
  let bitmap: ImageBitmap;
  try {
    bitmap = await createImageBitmap(file);
  } catch {
    throw new AvatarImageError('unreadable');
  }
  const { sx, sy, side } = centerSquare(bitmap.width, bitmap.height);
  const canvas = document.createElement('canvas');
  canvas.width = AVATAR_SIDE;
  canvas.height = AVATAR_SIDE;
  const ctx = canvas.getContext('2d');
  if (!ctx) throw new AvatarImageError('unreadable');
  ctx.fillStyle = '#fff'; // transparent areas become white, as on the server
  ctx.fillRect(0, 0, AVATAR_SIDE, AVATAR_SIDE);
  ctx.imageSmoothingQuality = 'high';
  ctx.drawImage(bitmap, sx, sy, side, side, 0, 0, AVATAR_SIDE, AVATAR_SIDE);
  bitmap.close();
  const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/webp', 0.85));
  // Browsers without a WebP encoder fall back to PNG; the API accepts WebP only.
  if (!blob || blob.type !== 'image/webp') throw new AvatarImageError('unreadable');
  return blob;
}
