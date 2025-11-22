import { describe, it, expect } from 'vitest';
import { cn } from '@/lib/utils';

describe('cn utility function', () => {
  it('should merge class names', () => {
    expect(cn('text-red-500', 'bg-blue-500')).toBe('text-red-500 bg-blue-500');
  });

  it('should handle empty values', () => {
    expect(cn('', 'text-red-500')).toBe('text-red-500');
    expect(cn(undefined, 'text-red-500')).toBe('text-red-500');
    expect(cn(null, 'text-red-500')).toBe('text-red-500');
  });

  it('should merge conflicting Tailwind classes', () => {
    expect(cn('text-red-500', 'text-blue-500')).toBe('text-blue-500');
    expect(cn('p-4', 'p-8')).toBe('p-8');
  });

  it('should handle conditional classes', () => {
    expect(cn('base', true && 'active')).toBe('base active');
    expect(cn('base', false && 'active')).toBe('base');
  });

  it('should return empty string for no arguments', () => {
    expect(cn()).toBe('');
  });
});
