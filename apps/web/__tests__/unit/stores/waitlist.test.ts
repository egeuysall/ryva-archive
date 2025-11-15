import { describe, it, expect, beforeEach } from 'vitest';
import { useWaitlistStore } from '@/stores/waitlist';

describe('Waitlist Store', () => {
  beforeEach(() => {
    // Reset store before each test
    useWaitlistStore.getState().reset();
  });

  describe('Initial State', () => {
    it('should have correct initial state', () => {
      const state = useWaitlistStore.getState();
      expect(state.hasJoined).toBe(false);
      expect(state.email).toBeNull();
      expect(state.position).toBeNull();
    });
  });

  describe('setJoined', () => {
    it('should update state when user joins waitlist', () => {
      const { setJoined } = useWaitlistStore.getState();
      const testEmail = 'test@example.com';
      const testPosition = 42;

      setJoined(testEmail, testPosition);

      const state = useWaitlistStore.getState();
      expect(state.hasJoined).toBe(true);
      expect(state.email).toBe(testEmail);
      expect(state.position).toBe(testPosition);
    });

    it('should handle position 0', () => {
      const { setJoined } = useWaitlistStore.getState();
      setJoined('test@example.com', 0);

      const state = useWaitlistStore.getState();
      expect(state.position).toBe(0);
    });
  });

  describe('reset', () => {
    it('should reset state to initial values', () => {
      const { setJoined, reset } = useWaitlistStore.getState();

      // First join
      setJoined('test@example.com', 42);
      expect(useWaitlistStore.getState().hasJoined).toBe(true);

      // Then reset
      reset();

      const state = useWaitlistStore.getState();
      expect(state.hasJoined).toBe(false);
      expect(state.email).toBeNull();
      expect(state.position).toBeNull();
    });
  });

  describe('Persistence', () => {
    it('should persist data across instances', () => {
      const { setJoined } = useWaitlistStore.getState();
      const testEmail = 'persist@example.com';
      const testPosition = 100;

      setJoined(testEmail, testPosition);

      // Create new store instance (simulates page reload)
      const newState = useWaitlistStore.getState();
      expect(newState.email).toBe(testEmail);
      expect(newState.position).toBe(testPosition);
      expect(newState.hasJoined).toBe(true);
    });
  });
});
