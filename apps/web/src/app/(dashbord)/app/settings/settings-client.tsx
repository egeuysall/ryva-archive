'use client';

import { useState, useEffect, useRef } from 'react';
import { useUser, useUpdateProfile } from '@/modules/auth';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Separator } from '@/components/ui/separator';
import { Avatar, AvatarImage, AvatarFallback } from '@/components/ui/avatar';
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import { toast } from 'sonner';
import { Upload, Trash2 } from 'lucide-react';
import { uploadAvatar, deleteAvatar, validateImageFile } from '@/lib/supabase/avatar-upload';

export function SettingsClient() {
  const { data: user } = useUser();
  const updateProfile = useUpdateProfile();
  const [fullName, setFullName] = useState('');
  const [avatarUrl, setAvatarUrl] = useState<string | null>(null);
  const [uploading, setUploading] = useState(false);
  const saveTimeoutRef = useRef<NodeJS.Timeout | null>(null);
  const isInitialMountRef = useRef(true);

  // Initialize state when user data loads (only on initial mount or when user changes significantly)
  useEffect(() => {
    if (user) {
      // Only update fullName on initial mount or if current value matches saved value
      // This prevents resetting the input while user is typing
      if (isInitialMountRef.current) {
        setFullName(user.full_name || '');
      } else {
        // Only sync if the current state matches what was saved (user finished editing)
        setFullName(prev => {
          const savedValue = user.full_name || '';
          // If current value matches saved value, sync it (handles external updates)
          // Otherwise, keep the current value (user is typing)
          return prev === savedValue ? savedValue : prev;
        });
      }

      // Always sync avatarUrl from user data (it's not user-editable)
      // Parse the avatar URL from user data (null or valid string)
      const newAvatarUrl = user.avatar_url || null;

      // Update local state if the value has changed
      if (avatarUrl !== newAvatarUrl) {
        setAvatarUrl(newAvatarUrl);
      }

      // Mark that initial mount is complete after first user data load
      if (isInitialMountRef.current) {
        isInitialMountRef.current = false;
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [user]);

  // Auto-save full name with debounce
  useEffect(() => {
    // Don't save on initial load or if unchanged
    if (isInitialMountRef.current || !user || fullName === (user.full_name || '')) {
      return;
    }

    // Clear existing timeout
    if (saveTimeoutRef.current) {
      clearTimeout(saveTimeoutRef.current);
    }

    // Set new timeout for debounced save
    saveTimeoutRef.current = setTimeout(async () => {
      try {
        await updateProfile.mutateAsync({
          full_name: fullName || undefined,
        });
        toast.success('Profile updated');
      } catch (error) {
        toast.error(error instanceof Error ? error.message : 'Failed to update profile');
      }
    }, 1000); // 1 second debounce

    // Cleanup timeout on unmount or when dependencies change
    return () => {
      if (saveTimeoutRef.current) {
        clearTimeout(saveTimeoutRef.current);
      }
    };
  }, [fullName, user, updateProfile]);

  async function handleAvatarUpload(file: File) {
    if (!user?.id) return;

    const validation = validateImageFile(file);
    if (!validation.valid) {
      toast.error(validation.error || 'Invalid file');
      return;
    }

    setUploading(true);
    try {
      // Upload to storage
      const result = await uploadAvatar(file, user.id);

      if (!result.success || !result.avatarUrl) {
        toast.error(result.error || 'Upload failed');
        setUploading(false);
        return;
      }

      // Update database via API
      await updateProfile.mutateAsync({
        avatar_url: result.avatarUrl,
      });

      // Update local state immediately for instant UI feedback
      // The mutation will also invalidate and refetch, but this ensures immediate update
      setAvatarUrl(result.avatarUrl);
      toast.success('Avatar uploaded successfully!');
    } catch (error) {
      toast.error(error instanceof Error ? error.message : 'Failed to update profile');
    } finally {
      setUploading(false);
    }
  }

  async function handleAvatarDelete() {
    if (!user?.id) return;

    setUploading(true);
    try {
      // Update database via API first (this is the source of truth)
      // Send empty string to delete avatar - API converts it to nil
      // Always include full_name to pass validation (API requires at least one field)
      // Use fullName state if available, otherwise fall back to user.full_name
      const nameToSend =
        fullName && fullName.trim() !== '' ? fullName.trim() : user.full_name || '';

      if (!nameToSend || nameToSend.trim() === '') {
        toast.error('Cannot remove avatar: Please set your full name first');
        setUploading(false);
        return;
      }

      await updateProfile.mutateAsync({
        full_name: nameToSend,
        avatar_url: '',
      });

      // Then clean up storage (optional - database is already updated)
      const storageResult = await deleteAvatar(user.id);
      if (!storageResult.success) {
        // Don't show error to user since database is already updated
        console.warn('Database updated but storage cleanup failed:', storageResult.error);
      }

      // Update local state immediately
      setAvatarUrl(null);
      toast.success('Avatar removed');
    } catch (error) {
      toast.error(error instanceof Error ? error.message : 'Failed to remove avatar');
    } finally {
      setUploading(false);
    }
  }

  function handleFileSelect(e: React.ChangeEvent<HTMLInputElement>) {
    const file = e.target.files?.[0];
    if (file) {
      handleAvatarUpload(file);
    }
    e.target.value = '';
  }

  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <h1 className="text-3xl font-bold">Profile</h1>
        <p className="text-muted-foreground">Manage your profile</p>
      </div>

      <div className="space-y-6">
        <Card>
          <CardHeader>
            <CardTitle>Profile</CardTitle>
            <CardDescription>Update your personal information</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-6">
              {/* Avatar - Linear style: label left, input right */}
              <div className="flex items-center gap-6">
                <div className="flex-1">
                  <Label className="text-sm font-medium">Profile picture</Label>
                </div>
                <div className="flex-1">
                  <DropdownMenu>
                    <DropdownMenuTrigger asChild disabled={uploading}>
                      <button type="button" className="relative cursor-pointer group outline-none">
                        <Avatar className="h-10 w-10" key={avatarUrl || 'no-avatar'}>
                          <AvatarImage
                            src={`${avatarUrl}${avatarUrl?.includes('?') ? '&' : '?'}t=${Date.now()}`}
                            alt="Avatar"
                          />
                          <AvatarFallback>
                            {(() => {
                              const name = fullName || user?.full_name;
                              if (name && name.trim()) {
                                const names = name.trim().split(/\s+/);
                                if (names.length >= 2) {
                                  return `${names[0][0]}${names[names.length - 1][0]}`.toUpperCase();
                                }
                                return names[0][0].toUpperCase();
                              }
                              return user?.email?.[0]?.toUpperCase() || '?';
                            })()}
                          </AvatarFallback>
                        </Avatar>
                        <div className="absolute inset-0 flex items-center justify-center bg-black/60 opacity-0 group-hover:opacity-100 transition-opacity rounded-full">
                          <Upload className="h-4 w-4 text-white" />
                        </div>
                      </button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="start">
                      <DropdownMenuItem
                        onClick={() => document.getElementById('avatar-input')?.click()}
                      >
                        <Upload className="mr-2 h-4 w-4" />
                        Change avatar
                      </DropdownMenuItem>
                      {avatarUrl && (
                        <DropdownMenuItem
                          onClick={e => {
                            e.preventDefault();
                            e.stopPropagation();
                            console.log('DropdownMenuItem clicked, calling handleAvatarDelete');
                            handleAvatarDelete();
                          }}
                          className="text-destructive"
                        >
                          <Trash2 className="mr-2 h-4 w-4" />
                          Remove avatar
                        </DropdownMenuItem>
                      )}
                    </DropdownMenuContent>
                  </DropdownMenu>
                  <input
                    id="avatar-input"
                    type="file"
                    accept="image/jpeg,image/png,image/webp"
                    onChange={handleFileSelect}
                    className="hidden"
                    disabled={uploading}
                  />
                </div>
              </div>

              <Separator />

              {/* Full Name - Linear style: label left, input right */}
              <div className="flex items-center gap-6">
                <div className="flex-1">
                  <Label htmlFor="full_name" className="text-sm font-medium">
                    Full name
                  </Label>
                </div>
                <div className="flex-1">
                  <Input
                    id="full_name"
                    type="text"
                    value={fullName}
                    onChange={e => setFullName(e.target.value)}
                    placeholder="John Doe"
                  />
                </div>
              </div>

              <Separator />

              {/* Email - Linear style: label left, input right */}
              <div className="flex items-center gap-6">
                <div className="flex-1">
                  <Label htmlFor="email" className="text-sm font-medium">
                    Email
                  </Label>
                </div>
                <div className="flex-1">
                  <Input id="email" type="email" value={user?.email || ''} disabled />
                </div>
              </div>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
