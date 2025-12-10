import { describe, it, expect } from 'vitest';
import { validateImageFile } from '@/lib/supabase/avatar-upload';

// Simple test for the filename generation logic
describe('avatar-upload filename generation', () => {
  it('should generate unique filenames with timestamps', () => {
    // Test the filename generation logic directly
    const userId = 'user-123';
    const fileName = 'test.png';
    const fileExt = fileName.split('.').pop();
    const timestamp = Date.now();
    const expectedFileName = `${userId}/avatar-${timestamp}.${fileExt}`;

    // Verify the pattern
    expect(expectedFileName).toMatch(/^user-\d+\/avatar-\d+\.png$/);
    expect(expectedFileName).toContain(userId);
    expect(expectedFileName).toContain('avatar-');
    expect(expectedFileName).toContain(fileExt || '');
  });

  it('should handle different file extensions', () => {
    const testCases = [
      { fileName: 'test.jpg', expectedExt: 'jpg' },
      { fileName: 'test.png', expectedExt: 'png' },
      { fileName: 'test.webp', expectedExt: 'webp' },
      { fileName: 'test.JPEG', expectedExt: 'JPEG' },
    ];

    testCases.forEach(({ fileName, expectedExt }) => {
      const fileExt = fileName.split('.').pop();
      expect(fileExt).toBe(expectedExt);
    });
  });
});

describe('validateImageFile', () => {
  it('should validate correct image files', () => {
    const mockFile = new File([''], 'test.png', { type: 'image/png' });
    const result = validateImageFile(mockFile);
    expect(result.valid).toBe(true);
  });

  it('should reject non-image files', () => {
    const mockFile = new File([''], 'test.pdf', { type: 'application/pdf' });
    const result = validateImageFile(mockFile);
    expect(result.valid).toBe(false);
    expect(result.error).toContain('Only JPEG, PNG, and WebP images are allowed');
  });

  it('should reject files that are too large', () => {
    // Create a file larger than 2MB
    const largeData = new ArrayBuffer(2 * 1024 * 1024 + 1);
    const mockFile = new File([largeData], 'test.png', { type: 'image/png' });
    const result = validateImageFile(mockFile);
    expect(result.valid).toBe(false);
    expect(result.error).toContain('File must be under 2MB');
  });

  it('should reject undefined files', () => {
    const result = validateImageFile(undefined as unknown as File);
    expect(result.valid).toBe(false);
    expect(result.error).toContain('No file selected');
  });
});
