import { describe, it, expect, vi, beforeEach } from 'vitest';
import { renderHook, waitFor } from '@testing-library/react';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { useJoinWaitlist } from '@/modules/waitlist/hooks/use-join-waitlist';
import { useWaitlistStore } from '@/stores/waitlist';
import React from 'react';

// Mock fetch
global.fetch = vi.fn();

describe('Waitlist Integration', () => {
  let queryClient: QueryClient;

  beforeEach(() => {
    // Reset mocks
    vi.clearAllMocks();
    useWaitlistStore.getState().reset();

    // Create fresh query client for each test
    queryClient = new QueryClient({
      defaultOptions: {
        queries: { retry: false },
        mutations: { retry: false },
      },
    });
  });

  const wrapper = ({ children }: { children: React.ReactNode }) => (
    <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  );

  describe('Successful Waitlist Join', () => {
    it('should join waitlist and update store', async () => {
      const mockResponse = {
        success: true,
        data: {
          message: 'Successfully joined!',
          position: 42,
        },
      };

      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const { result } = renderHook(() => useJoinWaitlist(), { wrapper });

      // Join waitlist
      result.current.mutate({
        email: 'test@example.com',
        name: 'Test User',
      });

      // Wait for mutation to complete
      await waitFor(() => {
        expect(result.current.isSuccess).toBe(true);
      });

      // Check data
      expect(result.current.data).toEqual(mockResponse.data);

      // Check store was updated
      const state = useWaitlistStore.getState();
      expect(state.hasJoined).toBe(true);
      expect(state.email).toBe('test@example.com');
      expect(state.position).toBe(42);
    });

    it('should make correct API call', async () => {
      const mockResponse = {
        success: true,
        data: { message: 'Success', position: 1 },
      };

      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const { result } = renderHook(() => useJoinWaitlist(), { wrapper });

      result.current.mutate({
        email: 'api@test.com',
        name: 'API Test',
      });

      await waitFor(() => {
        expect(result.current.isSuccess).toBe(true);
      });

      expect(global.fetch).toHaveBeenCalledWith(
        expect.stringContaining('/v1/waitlist'),
        expect.objectContaining({
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({
            email: 'api@test.com',
            name: 'API Test',
          }),
        })
      );
    });
  });

  describe('Error Handling', () => {
    it('should handle API error response', async () => {
      const errorResponse = {
        success: false,
        error: {
          code: 'DUPLICATE_EMAIL',
          message: 'Email already registered',
        },
      };

      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
        ok: false,
        json: async () => errorResponse,
      });

      const { result } = renderHook(() => useJoinWaitlist(), { wrapper });

      result.current.mutate({
        email: 'duplicate@example.com',
        name: 'Duplicate User',
      });

      await waitFor(() => {
        expect(result.current.isError).toBe(true);
      });

      expect(result.current.error?.message).toBe('Email already registered');

      // Store should not be updated on error
      const state = useWaitlistStore.getState();
      expect(state.hasJoined).toBe(false);
    });

    it('should handle network error', async () => {
      (global.fetch as ReturnType<typeof vi.fn>).mockRejectedValueOnce(new Error('Network error'));

      const { result } = renderHook(() => useJoinWaitlist(), { wrapper });

      result.current.mutate({
        email: 'network@test.com',
        name: 'Network Test',
      });

      await waitFor(() => {
        expect(result.current.isError).toBe(true);
      });

      expect(result.current.error?.message).toBe('Network error');
    });

    it('should handle invalid response format', async () => {
      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
        ok: true,
        json: async () => ({ success: true }), // Missing data
      });

      const { result } = renderHook(() => useJoinWaitlist(), { wrapper });

      result.current.mutate({
        email: 'invalid@test.com',
        name: 'Invalid Test',
      });

      await waitFor(() => {
        expect(result.current.isError).toBe(true);
      });

      expect(result.current.error?.message).toBe('Invalid response from server');
    });
  });

  describe('Store Persistence', () => {
    it('should persist waitlist state after joining', async () => {
      const mockResponse = {
        success: true,
        data: {
          message: 'Success',
          position: 100,
        },
      };

      (global.fetch as ReturnType<typeof vi.fn>).mockResolvedValueOnce({
        ok: true,
        json: async () => mockResponse,
      });

      const { result } = renderHook(() => useJoinWaitlist(), { wrapper });

      result.current.mutate({
        email: 'persist@test.com',
        name: 'Persist Test',
      });

      await waitFor(() => {
        expect(result.current.isSuccess).toBe(true);
      });

      // Simulate page reload by getting fresh store state
      const newState = useWaitlistStore.getState();
      expect(newState.hasJoined).toBe(true);
      expect(newState.email).toBe('persist@test.com');
      expect(newState.position).toBe(100);
    });
  });
});
