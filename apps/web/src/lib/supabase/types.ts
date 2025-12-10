export const ALLOWED_IMAGE_TYPES = ['image/jpeg', 'image/png', 'image/webp'] as const;

export type AllowedImageType = (typeof ALLOWED_IMAGE_TYPES)[number];

export const MAX_FILE_SIZE = 2 * 1024 * 1024; // 2MB

export interface AvatarUploadResponse {
  success: boolean;
  error?: string;
  avatarUrl?: string;
}
