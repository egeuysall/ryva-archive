import { describe, it, expect, vi, beforeEach } from 'vitest';
import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useJoinWaitlist } from '@/modules/waitlist/hooks/use-join-waitlist';
import { useWaitlistStore } from '@/stores/waitlist';
import type { ReactNode } from 'react';

const createWrapper = () => {
  const queryClient = new QueryClient({
    defaultOptions: {
      queries: { retry: false },
      mutations: { retry: false },
    },
  });

  const Wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );
  Wrapper.displayName = 'TestWrapper';

  return Wrapper;
};

describe('useJoinWaitlist', () => {
  beforeEach(() => {
    useWaitlistStore.getState().reset();
    vi.clearAllMocks();
    global.fetch = vi.fn();
  });

  it('should successfully join waitlist', async () => {
    const mockResponse = {
      success: true,
      data: {
        message: 'Successfully joined the waitlist!',
        position: 42,
      },
    };

    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: true,
      json: async () => mockResponse,
    });

    const { result } = renderHook(() => useJoinWaitlist(), {
      wrapper: createWrapper(),
    });

    result.current.mutate({ email: 'test@example.com', name: 'Test User' });

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    expect(result.current.data).toEqual(mockResponse.data);
  });

  it('should update store on success', async () => {
    const mockResponse = {
      success: true,
      data: {
        message: 'Successfully joined the waitlist!',
        position: 100,
      },
    };

    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: true,
      json: async () => mockResponse,
    });

    const { result } = renderHook(() => useJoinWaitlist(), {
      wrapper: createWrapper(),
    });

    result.current.mutate({ email: 'user@example.com', name: 'User' });

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    const state = useWaitlistStore.getState();
    expect(state.hasJoined).toBe(true);
    expect(state.email).toBe('user@example.com');
    expect(state.position).toBe(100);
  });

  it('should handle API error', async () => {
    const mockError = {
      success: false,
      error: {
        message: 'Email already registered in waitlist',
        code: 'DUPLICATE_EMAIL',
      },
    };

    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: false,
      json: async () => mockError,
    });

    const { result } = renderHook(() => useJoinWaitlist(), {
      wrapper: createWrapper(),
    });

    result.current.mutate({ email: 'existing@example.com', name: 'Existing' });

    await waitFor(() => {
      expect(result.current.isError).toBe(true);
    });

    expect(result.current.error?.message).toBe('Email already registered in waitlist');
  });

  it('should handle network error', async () => {
    (global.fetch as ReturnType<typeof vi.fn>).mockRejectedValueOnce(new Error('Network error'));

    const { result } = renderHook(() => useJoinWaitlist(), {
      wrapper: createWrapper(),
    });

    result.current.mutate({ email: 'test@example.com', name: 'Test' });

    await waitFor(() => {
      expect(result.current.isError).toBe(true);
    });

    expect(result.current.error).toBeTruthy();
  });

  it('should handle invalid response', async () => {
    (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
      ok: true,
      json: async () => ({ success: false }),
    });

    const { result } = renderHook(() => useJoinWaitlist(), {
      wrapper: createWrapper(),
    });

    result.current.mutate({ email: 'test@example.com', name: 'Test' });

    await waitFor(() => {
      expect(result.current.isError).toBe(true);
    });
  });

  it('should send correct request payload', async () => {
    const mockFetch = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({
        success: true,
        data: { message: 'Success', position: 1 },
      }),
    });

    global.fetch = mockFetch;

    const { result } = renderHook(() => useJoinWaitlist(), {
      wrapper: createWrapper(),
    });

    const payload = { email: 'test@example.com', name: 'Test User' };
    result.current.mutate(payload);

    await waitFor(() => {
      expect(result.current.isSuccess).toBe(true);
    });

    expect(mockFetch).toHaveBeenCalledWith(
      expect.stringContaining('/v1/waitlist'),
      expect.objectContaining({
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(payload),
      })
    );
  });
});
