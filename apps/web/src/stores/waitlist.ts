import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface WaitlistState {
  hasJoined: boolean;
  email: string | null;
  position: number | null;
  setJoined: (email: string, position: number) => void;
  reset: () => void;
}

export const useWaitlistStore = create<WaitlistState>()(
  persist(
    set => ({
      hasJoined: false,
      email: null,
      position: null,
      setJoined: (email, position) => set({ hasJoined: true, email, position }),
      reset: () => set({ hasJoined: false, email: null, position: null }),
    }),
    {
      name: 'ryva-waitlist',
    }
  )
);
