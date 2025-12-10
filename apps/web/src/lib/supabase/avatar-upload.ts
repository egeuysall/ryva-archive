import { createClient } from './client';
import {
  ALLOWED_IMAGE_TYPES,
  MAX_FILE_SIZE,
  type AllowedImageType,
  type AvatarUploadResponse,
} from './types';
export function validateImageFile(file: File): { valid: boolean; error?: string } {
  if (!file) return { valid: false, error: 'No file selected' };

  if (!ALLOWED_IMAGE_TYPES.includes(file.type as AllowedImageType)) {
    return { valid: false, error: 'Only JPEG, PNG, and WebP images are allowed' };
  }

  if (file.size > MAX_FILE_SIZE) {
    return { valid: false, error: 'File must be under 2MB' };
  }

  return { valid: true };
}

export async function uploadAvatar(file: File, userId: string): Promise<AvatarUploadResponse> {
  try {
    const validation = validateImageFile(file);
    if (!validation.valid) {
      return { success: false, error: validation.error };
    }

    const supabase = createClient();
    const fileExt = file.name.split('.').pop();

    // Generate a unique filename with timestamp to prevent collisions
    const timestamp = Date.now();
    const fileName = `${userId}/avatar-${timestamp}.${fileExt}`;

    console.log(`[AvatarUpload] Generated filename: ${fileName} for user: ${userId}`);

    const { data: existingFiles } = await supabase.storage.from('avatars').list(userId);

    if (existingFiles && existingFiles.length > 0) {
      const filesToDelete = existingFiles.map(f => `${userId}/${f.name}`);
      await supabase.storage.from('avatars').remove(filesToDelete);
    }

    const { error: uploadError } = await supabase.storage.from('avatars').upload(fileName, file, {
      cacheControl: '3600',
      upsert: false, // Changed to false to prevent accidental overwrites
    });

    if (uploadError) {
      console.error(`[AvatarUpload] Upload failed for ${fileName}:`, uploadError);
      return { success: false, error: uploadError.message };
    }

    console.log(`[AvatarUpload] Successfully uploaded ${fileName}`);

    const {
      data: { publicUrl },
    } = supabase.storage.from('avatars').getPublicUrl(fileName);

    // Return the URL - the calling code will update the profile via API
    return { success: true, avatarUrl: publicUrl };
  } catch (error) {
    return {
      success: false,
      error: error instanceof Error ? error.message : 'Upload failed',
    };
  }
}

export async function deleteAvatar(userId: string): Promise<AvatarUploadResponse> {
  try {
    const supabase = createClient();
    const { data: files, error: listError } = await supabase.storage.from('avatars').list(userId);

    if (listError) return { success: false, error: listError.message };

    if (files && files.length > 0) {
      const filesToDelete = files.map(f => `${userId}/${f.name}`);
      const { error: deleteError } = await supabase.storage.from('avatars').remove(filesToDelete);
      if (deleteError) return { success: false, error: deleteError.message };
    }

    // Return success - the calling code will update the profile via API
    return { success: true };
  } catch (error) {
    return {
      success: false,
      error: error instanceof Error ? error.message : 'Deletion failed',
    };
  }
}
