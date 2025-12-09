'use client';

import { useState } from 'react';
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
  const [avatarUrl, setAvatarUrl] = useState('');
  const [uploading, setUploading] = useState(false);

  useState(() => {
    if (user) {
      setFullName(user.full_name || '');
      setAvatarUrl(user.avatar_url || '');
    }
  });

  async function handleFullNameBlur() {
    if (!user || fullName === (user.full_name || '')) return;

    try {
      await updateProfile.mutateAsync({
        full_name: fullName || undefined,
      });

      toast.success('Profile updated');
    } catch (error) {
      toast.error(error instanceof Error ? error.message : 'Failed to update profile');
    }
  }

  async function handleAvatarUpload(file: File) {
    if (!user?.id) return;

    const validation = validateImageFile(file);
    if (!validation.valid) {
      toast.error(validation.error || 'Invalid file');
      return;
    }

    setUploading(true);
    const result = await uploadAvatar(file, user.id);
    setUploading(false);

    if (result.success && result.avatarUrl) {
      setAvatarUrl(result.avatarUrl);
      toast.success('Avatar uploaded successfully!');
    } else {
      toast.error(result.error || 'Upload failed');
    }
  }

  async function handleAvatarDelete() {
    if (!user?.id) return;

    setUploading(true);
    const result = await deleteAvatar(user.id);
    setUploading(false);

    if (result.success) {
      setAvatarUrl('');
      toast.success('Avatar removed');
    } else {
      toast.error(result.error || 'Failed to remove avatar');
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
                        <Avatar className="h-10 w-10">
                          {avatarUrl ? (
                            <AvatarImage src={avatarUrl} alt="Avatar" />
                          ) : (
                            <AvatarFallback>
                              {(() => {
                                if (fullName) {
                                  const names = fullName.trim().split(/\s+/);
                                  if (names.length >= 2) {
                                    return `${names[0][0]}${names[names.length - 1][0]}`.toUpperCase();
                                  }
                                  return names[0][0].toUpperCase();
                                }
                                return user?.email?.[0]?.toUpperCase() || 'U';
                              })()}
                            </AvatarFallback>
                          )}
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
                        <DropdownMenuItem onClick={handleAvatarDelete} className="text-destructive">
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
                    onBlur={handleFullNameBlur}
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
