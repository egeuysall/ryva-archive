import { describe, it, expect, beforeEach } from 'vitest';
import { useWaitlistStore } from '@/stores/waitlist';

describe('Waitlist Store', () => {
  beforeEach(() => {
    // Reset store before each test
    useWaitlistStore.getState().reset();
    localStorage.clear();
  });

  describe('Initial state', () => {
    it('should have correct initial values', () => {
      const state = useWaitlistStore.getState();

      expect(state.hasJoined).toBe(false);
      expect(state.email).toBe(null);
      expect(state.position).toBe(null);
    });
  });

  describe('setJoined', () => {
    it('should update state when user joins waitlist', () => {
      const { setJoined } = useWaitlistStore.getState();

      setJoined('test@example.com', 42);

      const state = useWaitlistStore.getState();
      expect(state.hasJoined).toBe(true);
      expect(state.email).toBe('test@example.com');
      expect(state.position).toBe(42);
    });

    it('should handle position zero', () => {
      const { setJoined } = useWaitlistStore.getState();

      setJoined('test@example.com', 0);

      const state = useWaitlistStore.getState();
      expect(state.position).toBe(0);
    });

    it('should overwrite previous values', () => {
      const { setJoined } = useWaitlistStore.getState();

      setJoined('first@example.com', 1);
      setJoined('second@example.com', 2);

      const state = useWaitlistStore.getState();
      expect(state.email).toBe('second@example.com');
      expect(state.position).toBe(2);
    });
  });

  describe('reset', () => {
    it('should reset state to initial values', () => {
      const { setJoined, reset } = useWaitlistStore.getState();

      setJoined('test@example.com', 42);
      reset();

      const state = useWaitlistStore.getState();
      expect(state.hasJoined).toBe(false);
      expect(state.email).toBe(null);
      expect(state.position).toBe(null);
    });
  });

  describe('Persistence', () => {
    it('should persist state to localStorage', () => {
      const { setJoined } = useWaitlistStore.getState();

      setJoined('test@example.com', 42);

      const stored = localStorage.getItem('ryva-waitlist');
      expect(stored).toBeTruthy();

      if (stored) {
        const parsed = JSON.parse(stored);
        expect(parsed.state.hasJoined).toBe(true);
        expect(parsed.state.email).toBe('test@example.com');
        expect(parsed.state.position).toBe(42);
      }
    });
  });
});
